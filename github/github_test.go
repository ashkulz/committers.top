package github

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"most-active-github-users-counter/net"
)

var (
	firstArg     = regexp.MustCompile(`first: (\d+)`)
	afterArg     = regexp.MustCompile(`after: "(\d+)"`)
	followersArg = regexp.MustCompile(`followers:<(\d+)`)
	userArg      = regexp.MustCompile(`user\(login: "(\w+)"\)`)
)

var fakeCounts = map[string]interface{}{
	"contributionCalendar":         map[string]interface{}{"totalContributions": 10},
	"totalCommitContributions":     5,
	"restrictedContributionsCount": 1,
}

// fakeSearch serves the GraphQL user search from memory. It honours
// followers:<N, first, after and the 1000-result cap of GitHub search.
type fakeSearch struct {
	followers []int  // one entry per user, sorted descending
	poison    string // login whose full data never loads
	inParts   string // login whose counts load only one per query
	broken    string // login whose page fails unless it asks only for login and followers
	failEvery int    // when > 0, every failEvery-th request returns a non-JSON body
	requests  int
	failures  int // requests that failed on the poison or inParts user
}

func login(i int) string { return fmt.Sprintf("user%d", i) }

func (f *fakeSearch) wrapper() net.Wrapper {
	return func(net.Requester) net.Requester {
		return func(req *http.Request) ([]byte, error) {
			f.requests++
			if f.failEvery > 0 && f.requests%f.failEvery == 0 {
				return []byte("<html>502 Bad Gateway</html>"), nil
			}
			raw, _ := ioutil.ReadAll(req.Body)
			var body struct{ Query string }
			if err := json.Unmarshal(raw, &body); err != nil {
				return nil, err
			}
			return f.respond(body.Query), nil
		}
	}
}

func (f *fakeSearch) respond(q string) []byte {
	if m := userArg.FindStringSubmatch(q); m != nil {
		counts := map[string]interface{}{}
		for name, value := range fakeCounts {
			if strings.Contains(q, name) {
				counts[name] = value
			}
		}
		if m[1] == f.poison || len(counts) > 1 {
			return []byte(`{"data": {"user": null}, "errors": [{"type": "RESOURCE_LIMITS_EXCEEDED"}]}`)
		}
		out, _ := json.Marshal(map[string]interface{}{"data": map[string]interface{}{"user": map[string]interface{}{"contributionsCollection": counts}}})
		return out
	}

	first, _ := strconv.Atoi(firstArg.FindStringSubmatch(q)[1])
	offset := 0
	if m := afterArg.FindStringSubmatch(q); m != nil {
		offset, _ = strconv.Atoi(m[1])
		offset++
	}
	limit := -1
	if m := followersArg.FindStringSubmatch(q); m != nil {
		limit, _ = strconv.Atoi(m[1])
	}
	full := strings.Contains(q, "contributionsCollection")

	matching := []int{}
	for i, followers := range f.followers {
		if limit < 0 || followers < limit {
			matching = append(matching, i)
		}
	}
	if offset+first > maxPerQuery {
		matching = matching[:0] // GitHub returns nothing for a page that ends past result 1000
	}

	edges := []interface{}{}
	for pos := offset; pos < offset+first && pos < len(matching); pos++ {
		i := matching[pos]
		if full && (login(i) == f.poison || login(i) == f.inParts) || login(i) == f.broken && strings.Contains(q, "avatarUrl") {
			f.failures++
			out, _ := json.Marshal(map[string]interface{}{
				"data":   nil,
				"errors": []interface{}{map[string]interface{}{"type": "RESOURCE_LIMITS_EXCEEDED"}},
			})
			return out
		}
		node := map[string]interface{}{
			"__typename": "User",
			"login":      login(i),
			"followers":  map[string]interface{}{"totalCount": f.followers[i]},
		}
		node["avatarUrl"] = "https://example.com/" + login(i)
		node["organizations"] = map[string]interface{}{"nodes": []interface{}{}}
		if strings.Contains(q, "  location\n") {
			node["location"] = "near " + login(i)
		}
		if full {
			node["contributionsCollection"] = fakeCounts
		}
		edges = append(edges, map[string]interface{}{"cursor": strconv.Itoa(pos), "node": node})
	}
	out, _ := json.Marshal(map[string]interface{}{
		"data": map[string]interface{}{
			"search": map[string]interface{}{"userCount": len(f.followers), "edges": edges},
		},
	})
	return out
}

func newFake(users int) *fakeSearch {
	followers := make([]int, users)
	for i := range followers {
		followers[i] = 10 * (users - i)
	}
	return &fakeSearch{followers: followers}
}

func search(t *testing.T, f *fakeSearch, maxUsers int) []string {
	t.Helper()
	retryDelay = 0
	client := NewGithubClient(f.wrapper())
	results, err := client.SearchUsers(UserSearchQuery{Q: "type:user location:test", Sort: "followers", Order: "desc", MaxUsers: maxUsers})
	if err != nil {
		t.Fatal(err)
	}
	logins := []string{}
	for _, user := range results.Users {
		logins = append(logins, user.Login)
	}
	return logins
}

func expected(users int, except string) []string {
	logins := []string{}
	for i := 0; i < users; i++ {
		if login(i) != except {
			logins = append(logins, login(i))
		}
	}
	return logins
}

func assertLogins(t *testing.T, got []string, want []string) {
	t.Helper()
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("got %d users %v\nwant %d users %v", len(got), got, len(want), want)
	}
}

func TestSearchUsersReturnsEveryUser(t *testing.T) {
	assertLogins(t, search(t, newFake(23), 23), expected(23, ""))
}

// A user whose counts GitHub can't return together is loaded one count per
// query instead of being skipped.
func TestSearchUsersLoadsCountsOnePerQuery(t *testing.T) {
	f := newFake(23)
	f.inParts = "user7"
	assertLogins(t, search(t, f, 23), expected(23, ""))
}

// Locations are requested and kept, for the cap on how many presets one
// matches, including for a user whose counts load one per query.
func TestSearchUsersKeepsLocations(t *testing.T) {
	f := newFake(3)
	f.inParts = "user1"
	retryDelay = 0
	results, err := NewGithubClient(f.wrapper()).SearchUsers(UserSearchQuery{Q: "type:user location:test", Sort: "followers", Order: "desc", MaxUsers: 3})
	if err != nil || len(results.Users) != 3 {
		t.Fatalf("got %d users, error %v", len(results.Users), err)
	}
	for i, user := range results.Users {
		if want := "near " + login(i); user.Location != want {
			t.Errorf("%s: got location %q, want %q", user.Login, user.Location, want)
		}
	}
}

// One user whose data GitHub can never return used to fail every retry, and so
// the whole location (issue #145). That user is now skipped.
func TestSearchUsersSkipsUserWhoseDataNeverLoads(t *testing.T) {
	for _, poison := range []string{"user0", "user7", "user12", "user22"} {
		f := newFake(23)
		f.poison = poison
		assertLogins(t, search(t, f, 23), expected(23, poison))
	}
}

// After a failed page the search stays at one user per request until past
// that page, so finding the user costs the failed page and skipAfter tries,
// not another failed page for each user before them.
func TestSearchUsersStaysAtOneUserUntilPastTheFailedPage(t *testing.T) {
	f := newFake(23)
	f.poison = "user7"
	assertLogins(t, search(t, f, 23), expected(23, "user7"))
	if want := 1 + skipAfter; f.failures != want {
		t.Fatalf("got %d failed requests, want %d", f.failures, want)
	}
}

// Past the 1000-result cap the search restarts with followers:<N; a skipped
// user must not end it early or drop anyone after them.
func TestSearchUsersSkipsAcrossTheResultCap(t *testing.T) {
	f := newFake(1100)
	f.poison = "user1003"
	assertLogins(t, search(t, f, 1100), expected(1100, "user1003"))
}

// A skip before result 1000 must not lose the last users before the cap.
func TestSearchUsersSkipsBeforeTheResultCap(t *testing.T) {
	for _, maxUsers := range []int{1000, 1100} {
		f := newFake(1100)
		f.poison = "user10"
		assertLogins(t, search(t, f, maxUsers), expected(maxUsers, "user10"))
	}
}

// An opted-out user is left out as soon as the search sees their login, so the
// log never names them, even when their data loads in parts, partly or not at all.
func TestSearchUsersLeavesOutOptedOutUsers(t *testing.T) {
	saved := optedOut
	t.Cleanup(func() { optedOut = saved })
	sum := sha256.Sum256([]byte("committers.top-user7"))
	optedOut = []string{hex.EncodeToString(sum[:])}
	if !isOptedOut("User7") {
		t.Fatal("logins should match whatever their case")
	}

	var logged bytes.Buffer
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })
	for _, setup := range []func(*fakeSearch){
		func(f *fakeSearch) {},
		func(f *fakeSearch) { f.inParts = "user7" },
		func(f *fakeSearch) { f.poison = "user7" },
		func(f *fakeSearch) { f.broken = "user7" },
	} {
		f := newFake(23)
		setup(f)
		assertLogins(t, search(t, f, 23), expected(23, "user7"))
	}
	if strings.Contains(logged.String(), "user7") {
		t.Fatalf("the log names an opted-out user:\n%s", logged.String())
	}
}

// Errors spread across a long search no longer add up to "Too many errors";
// only consecutive errors do. Nobody is skipped for a passing error.
func TestSearchUsersRecoversFromScatteredErrors(t *testing.T) {
	f := newFake(200)
	f.failEvery = 7
	assertLogins(t, search(t, f, 200), expected(200, ""))
}
