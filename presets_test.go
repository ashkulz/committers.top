package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"testing"
	"time"

	"most-active-github-users-counter/github"
	"most-active-github-users-counter/net"
)

func TestPresetChecksumIncludesVersion(t *testing.T) {
	for name := range PRESETS {
		want := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d:%+v", rankingDataVersion, Preset(name)))))
		if got := PresetChecksum(name); got != want {
			t.Errorf("%s: checksum = %s, want %s", name, got, want)
		}
		next := fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("%d:%+v", rankingDataVersion+1, Preset(name)))))
		if PresetChecksum(name) == next {
			t.Errorf("%s: incrementing the version must change the checksum", name)
		}
	}
}

func TestHasAnyTermMatchesLikeGitHubSearch(t *testing.T) {
	for _, c := range []struct {
		term, location string
		want           bool
	}{
		{"wien", "Wien, Austria", true},
		{"wien", "Wiener Neustadt", false},
		{"baden+bei+wien", "Baden bei Wien", true},
		{"new+york", "York, New Brunswick", true}, // every word, in any order
		{"10th+of+ramadan", "11th of Ramadan", false},
		{"pölten", "Polten", false},
		{",+DE", "Rio de Janeiro", true}, // GitHub ignores the comma too
	} {
		if got := hasAnyTerm(searchWords(c.location), []string{c.term}); got != c.want {
			t.Errorf("%q in %q: got %v, want %v", c.term, c.location, got, c.want)
		}
	}
}

func TestWithinPresetLimit(t *testing.T) {
	users := []github.User{
		{Login: "none"},
		{Login: "four", Location: "Finland, Sweden, Norway, Denmark"},
		{Login: "five", Location: "Finland, Sweden, Norway, Denmark, Estonia"},
		// four, since Libya's "tripoli" is excluded by "lebanon"
		{Login: "excluded", Location: "Finland, Sweden, Norway, Tripoli, Lebanon"},
	}
	if got := withinPresetLimit(users, nil); len(got) != len(users) {
		t.Fatalf("Worldwide left out %d users", len(users)-len(got))
	}
	var kept []string
	for _, u := range withinPresetLimit(users, []string{"finland"}) {
		kept = append(kept, u.Login)
	}
	if want := []string{"none", "four", "excluded"}; !slices.Equal(kept, want) {
		t.Fatalf("kept %v, want %v", kept, want)
	}
}

// TestLiveMatchesLikeGitHub checks the matcher against GitHub's own search:
// the users GitHub returns for some terms, leaving out others, must match one
// of those terms and none of the others. It needs the network, so it skips
// unless CI=true and GITHUB_TOKEN are set, and CI runs it in a step that can
// fail without failing the build, since live profiles change.
func TestLiveMatchesLikeGitHub(t *testing.T) {
	token := os.Getenv("GITHUB_TOKEN")
	if os.Getenv("CI") != "true" || token == "" {
		t.Skip("searches GitHub: set CI=true and GITHUB_TOKEN to run")
	}
	cases := [][2][]string{ // {include, exclude}
		{{"wien"}, nil}, {{"wiener"}, {"wien"}}, // whole words only
		{{"pölten"}, nil}, {{"polten"}, {"pölten"}}, // accents aren't folded
		{{",+DE"}, nil},                               // punctuation is dropped
		{{"york+new"}, nil}, {{"york"}, {"york+new"}}, // every word of a term, in any order...
		{{"san+ca"}, nil}, {{"san"}, {"san+ca"}}, // ...and anywhere in the location
	}
	for _, name := range []string{"libya", "mongolia", "basque country"} { // excludes apply to every include
		cases = append(cases, [2][]string{PRESETS[name].include, PRESETS[name].exclude})
	}
	client := github.NewGithubClient(net.TokenAuth(token))
	for _, c := range cases {
		q := "type:user"
		for _, term := range c[0] {
			q += " location:" + term
		}
		for _, term := range c[1] {
			q += " -location:" + term
		}
		time.Sleep(time.Second) // GitHub's search manages about one query a second
		request, _ := json.Marshal(map[string]interface{}{
			"query":     `query($q: String!) { search(type: USER, query: $q, first: 100) { nodes { ... on User { location } } } }`,
			"variables": map[string]string{"q": q + " sort:followers-desc"},
		})
		body, err := client.Request("https://api.github.com/graphql", string(request))
		var response struct {
			Data struct {
				Search struct{ Nodes []struct{ Location string } }
			}
			Errors []interface{}
		}
		if err == nil {
			err = json.Unmarshal(body, &response)
		}
		if err != nil || len(response.Errors) > 0 {
			t.Fatalf("searching %q: %v %.300s", q, err, body)
		}
		// a few may disagree, since search results can trail profile edits
		var wrong []string
		nodes := response.Data.Search.Nodes
		for _, node := range nodes {
			if words := searchWords(node.Location); !hasAnyTerm(words, c[0]) || hasAnyTerm(words, c[1]) {
				wrong = append(wrong, node.Location)
			}
		}
		if len(nodes) == 0 || len(wrong)*20 > len(nodes) {
			t.Errorf("%s: the matcher disagrees on %d of %d users, such as %q", q, len(wrong), len(nodes), wrong[:min(len(wrong), 5)])
		}
	}
}
