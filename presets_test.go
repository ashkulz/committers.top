package main

import (
	"slices"
	"testing"

	"most-active-github-users-counter/github"
)

func TestHasAnyTermMatchesLikeGitHubSearch(t *testing.T) {
	for _, c := range []struct {
		term, location string
		want           bool
	}{
		{"wien", "Wien, Austria", true},
		{"wien", "Wiener Neustadt", false},
		{"baden+bei+wien", "Baden bei Wien", true},
		{"new+york", "York, New Brunswick", false},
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
