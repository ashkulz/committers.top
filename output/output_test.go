package output

import (
	"bytes"
	"encoding/csv"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"most-active-github-users-counter/github"
	"most-active-github-users-counter/top"
)

func TestCsvOutput_SortsByContributionsAndRespectsAmount(t *testing.T) {
	results := github.GithubSearchResults{
		Users: []github.User{
			{Login: "a", ContributionCount: 10, FollowerCount: 999},
			{Login: "b", ContributionCount: 20, FollowerCount: 1},
			{Login: "c", ContributionCount: 20, FollowerCount: 5},
			// over the All limit
			{Login: "d", ContributionCount: allLimit + 1, FollowerCount: 9999},
			// over only the Commits limit, so also left out of All
			{Login: "e", CommitsCount: commitsLimit + 1, ContributionCount: commitsLimit + 1, FollowerCount: 9999},
		},
	}

	var buf bytes.Buffer
	if err := CsvOutput(results, &buf, top.Options{Amount: 2}); err != nil {
		t.Fatalf("CsvOutput error: %v", err)
	}

	r := csv.NewReader(bytes.NewReader(buf.Bytes()))
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("failed to parse csv: %v", err)
	}

	// header + 2 rows (because Amount=2)
	if got, want := len(rows), 3; got != want {
		t.Fatalf("unexpected number of rows: got %d want %d", got, want)
	}

	if got, want := rows[1][2], "c"; got != want {
		t.Fatalf("rank 1 login mismatch: got %q want %q", got, want)
	}
	if got, want := rows[2][2], "b"; got != want {
		t.Fatalf("rank 2 login mismatch: got %q want %q", got, want)
	}
}

func TestPlainOutputLeavesOutUsersOverLimits(t *testing.T) {
	results := github.GithubSearchResults{Users: []github.User{
		{Login: "a", ContributionCount: 10},
		{Login: "d", ContributionCount: allLimit + 1},
		{Login: "e", CommitsCount: commitsLimit + 1, ContributionCount: commitsLimit + 1},
	}}
	var buf bytes.Buffer
	if err := PlainOutput(results, &buf, top.Options{Amount: 1}); err != nil {
		t.Fatal(err)
	}
	if out := buf.String(); !strings.Contains(out, "(a)") || strings.Contains(out, "(d)") || strings.Contains(out, "(e)") {
		t.Fatalf("want a listed and d and e left out, got:\n%s", out)
	}
}

var loginLine = regexp.MustCompile(`^    login: "(.*)"$`)

// yamlTabs runs YamlOutput and returns the logins listed in each tab.
func yamlTabs(t *testing.T, users []github.User, amount int) map[string]string {
	t.Helper()
	var buf bytes.Buffer
	if err := YamlOutput(github.GithubSearchResults{Users: users}, &buf, top.Options{Amount: amount}); err != nil {
		t.Fatal(err)
	}
	tabs, section := map[string][]string{}, ""
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.HasSuffix(line, ":") && !strings.HasPrefix(line, " ") {
			section = strings.TrimSuffix(line, ":")
		} else if m := loginLine.FindStringSubmatch(line); m != nil {
			tabs[section] = append(tabs[section], m[1])
		}
	}
	joined := map[string]string{}
	for _, tab := range []string{"users_public_commits", "users_public_contributions", "users_all_contributions", "users_unfiltered_commits"} {
		joined[tab] = strings.Join(tabs[tab], ",")
	}
	return joined
}

var overLimitUsers = []github.User{
	{Login: "normal", CommitsCount: 1000, PublicContributionCount: 1500, ContributionCount: 2000},
	{Login: "scripted", CommitsCount: 8000, PublicContributionCount: 9000, ContributionCount: 9500},
	{Login: "busy", CommitsCount: 5000, PublicContributionCount: 11000, ContributionCount: 12000},
	{Login: "private", CommitsCount: 100, PublicContributionCount: 200, ContributionCount: 25000},
}

// Over the Commits limit leaves all three limited tabs, over Contributions
// leaves Contributions and All, and over All leaves only All. Unfiltered
// keeps everyone.
func TestLimitsCascadeUpwards(t *testing.T) {
	tabs := yamlTabs(t, overLimitUsers, 10)
	want := map[string]string{
		"users_public_commits":       "busy,normal,private",
		"users_public_contributions": "normal,private",
		"users_all_contributions":    "normal",
		"users_unfiltered_commits":   "scripted,busy,normal,private",
	}
	if !reflect.DeepEqual(tabs, want) {
		t.Fatalf("got %v, want %v", tabs, want)
	}
}

// A count exactly at a limit stays; one above it is left out.
func TestLimitsKeepCountsAtTheLimit(t *testing.T) {
	tabs := yamlTabs(t, []github.User{
		{Login: "atCommits", CommitsCount: commitsLimit, PublicContributionCount: commitsLimit, ContributionCount: commitsLimit},
		{Login: "overCommits", CommitsCount: commitsLimit + 1, PublicContributionCount: commitsLimit + 2, ContributionCount: commitsLimit + 3},
		{Login: "atContributions", CommitsCount: 10, PublicContributionCount: contributionsLimit, ContributionCount: contributionsLimit},
		{Login: "overContributions", CommitsCount: 20, PublicContributionCount: contributionsLimit + 1, ContributionCount: contributionsLimit + 2},
		{Login: "atAll", CommitsCount: 30, PublicContributionCount: 40, ContributionCount: allLimit},
		{Login: "overAll", CommitsCount: 50, PublicContributionCount: 60, ContributionCount: allLimit + 1},
	}, 10)
	want := map[string]string{
		"users_public_commits":       "atCommits,overAll,atAll,overContributions,atContributions",
		"users_public_contributions": "atContributions,atCommits,overAll,atAll",
		"users_all_contributions":    "atAll,atContributions,atCommits",
		"users_unfiltered_commits":   "overCommits,atCommits,overAll,atAll,overContributions,atContributions",
	}
	if !reflect.DeepEqual(tabs, want) {
		t.Fatalf("got %v, want %v", tabs, want)
	}
}

// Users over a limit are left out before the top N are taken, so the tab
// still fills up from the users below them.
func TestLimitsLeaveTabsFull(t *testing.T) {
	over := commitsLimit + 1
	tabs := yamlTabs(t, []github.User{
		{Login: "over", CommitsCount: over, PublicContributionCount: over, ContributionCount: over},
		{Login: "a", CommitsCount: 3, PublicContributionCount: 3, ContributionCount: 3},
		{Login: "b", CommitsCount: 2, PublicContributionCount: 2, ContributionCount: 2},
		{Login: "c", CommitsCount: 1, PublicContributionCount: 1, ContributionCount: 1},
	}, 2)
	want := map[string]string{
		"users_public_commits":       "a,b",
		"users_public_contributions": "a,b",
		"users_all_contributions":    "a,b",
		"users_unfiltered_commits":   "over,a",
	}
	if !reflect.DeepEqual(tabs, want) {
		t.Fatalf("got %v, want %v", tabs, want)
	}
}

// The site reads these sections by name, in tab order.
func TestYamlSectionNames(t *testing.T) {
	var buf bytes.Buffer
	if err := YamlOutput(github.GithubSearchResults{Users: overLimitUsers}, &buf, top.Options{Amount: 10}); err != nil {
		t.Fatal(err)
	}
	var sections []string
	for _, line := range strings.Split(buf.String(), "\n") {
		if strings.HasSuffix(line, ":") && !strings.HasPrefix(line, " ") {
			sections = append(sections, strings.TrimSuffix(line, ":"))
		}
	}
	want := []string{
		"users_public_commits", "users_public_contributions", "users_all_contributions", "users_unfiltered_commits",
		"organizations_public_commits", "organizations_public_contributions", "organizations_all_contributions", "organizations_unfiltered_commits",
	}
	if !reflect.DeepEqual(sections, want) {
		t.Fatalf("got %v, want %v", sections, want)
	}
}
