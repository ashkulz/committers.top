package output

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"most-active-github-users-counter/github"
	"most-active-github-users-counter/top"
)

// Yearly counts above these usually come from automation. Each tab also applies
// the limits of the narrower tabs whose counts it includes.
// See https://github.com/ashkulz/committers.top/issues/22
const (
	commitsLimit       = 7500  // Public commits tab, ~20/day
	contributionsLimit = 10000 // Public contributions tab, ~27/day
	allLimit           = 20000 // All contributions tab, ~55/day
)

type Format func(results github.GithubSearchResults, writer io.Writer, options top.Options) error

func PlainOutput(results github.GithubSearchResults, writer io.Writer, options top.Options) error {
	users := GithubUserList(results.Users).withinLimits(overAll).TopPrivate(options.Amount)
	fmt.Fprintln(writer, "USERS\n--------")
	for i, user := range users {
		fmt.Fprintf(writer, "#%+v: %+v (%+v):%+v (%+v) %+v\n", i+1, user.Name, user.Login, user.ContributionCount, user.Company, strings.Join(user.Organizations, ","))
	}
	fmt.Fprintln(writer, "\nORGANIZATIONS\n--------")
	for i, org := range users.TopOrgs(10) {
		fmt.Fprintf(writer, "#%+v: %+v (%+v)\n", i+1, org.Name, org.MemberCount)
	}
	return nil
}

func CsvOutput(results github.GithubSearchResults, writer io.Writer, options top.Options) error {
	users := GithubUserList(results.Users).withinLimits(overAll).TopPrivate(options.Amount)
	w := csv.NewWriter(writer)
	if err := w.Write([]string{"rank", "name", "login", "contributions", "company", "organizations"}); err != nil {
		return err
	}
	for i, user := range users {
		rank := strconv.Itoa(i + 1)
		name := user.Name
		login := user.Login
		contribs := strconv.Itoa(user.ContributionCount)
		orgs := strings.Join(user.Organizations, ",")
		company := user.Company
		if err := w.Write([]string{rank, name, login, contribs, company, orgs}); err != nil {
			return err
		}
	}
	w.Flush()
	return nil
}

type ContributionsSelector func(github.User) int

func selectCommits(user github.User) int {
	return user.CommitsCount
}

func selectPublicContributions(user github.User) int {
	return user.PublicContributionCount
}

func selectContributions(user github.User) int {
	return user.ContributionCount
}

func YamlOutput(results github.GithubSearchResults, writer io.Writer, options top.Options) error {
	users := GithubUserList(results.Users)
	outputUsers := func(user []github.User, cs ContributionsSelector) {
		for i, u := range user {
			contributionCount := cs(u)
			fmt.Fprintf(
				writer,
				`
  - rank: %+v
    name: %+v
    login: %+v
    avatarUrl: %+v
    contributions: %+v
`,
				i+1,
				strconv.QuoteToASCII(u.Name),
				strconv.QuoteToASCII(u.Login),
				u.AvatarURL,
				contributionCount)
		}
	}

	topPublicCommits := users.withinLimits(overCommits).TopCommits(options.Amount)
	fmt.Fprintln(writer, "users_public_commits:")
	outputUsers(topPublicCommits, selectCommits)

	topPublicContributions := users.withinLimits(overContributions).TopPublic(options.Amount)
	fmt.Fprintln(writer, "users_public_contributions:")
	outputUsers(topPublicContributions, selectPublicContributions)

	topAllContributions := users.withinLimits(overAll).TopPrivate(options.Amount)
	fmt.Fprintln(writer, "\nusers_all_contributions:")
	outputUsers(topAllContributions, selectContributions)

	topUnfilteredCommits := users.TopCommits(options.Amount)
	fmt.Fprintln(writer, "\nusers_unfiltered_commits:")
	outputUsers(topUnfilteredCommits, selectCommits)

	outputOrganizations := func(orgs Organizations) {
		for i, org := range orgs {
			fmt.Fprintf(
				writer,
				`
  - rank: %+v
    name: %+v
    membercount: %+v
`,
				i+1,
				strconv.QuoteToASCII(org.Name),
				org.MemberCount)
		}
	}

	fmt.Fprintln(writer, "\norganizations_public_commits:")
	outputOrganizations(topPublicCommits.TopOrgs(10))
	fmt.Fprintln(writer, "\norganizations_public_contributions:")
	outputOrganizations(topPublicContributions.TopOrgs(10))
	fmt.Fprintln(writer, "\norganizations_all_contributions:")
	outputOrganizations(topAllContributions.TopOrgs(10))
	fmt.Fprintln(writer, "\norganizations_unfiltered_commits:")
	outputOrganizations(topUnfilteredCommits.TopOrgs(10))

	fmt.Fprintf(writer, "generated: %+v\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(writer, "min_followers_required: %+v\n", results.MinimumFollowerCount)
	fmt.Fprintf(writer, "total_user_count: %+v\n", results.TotalUserCount)

	if options.PresetTitle != "" && options.PresetChecksum != "" {
		fmt.Fprintf(writer, "title: %+v\n", options.PresetTitle)
		fmt.Fprintf(writer, "definition_checksum: %+v\n", options.PresetChecksum)
	}

	return nil
}

var companyLogin = regexp.MustCompile(`^\@([a-zA-Z0-9]+)$`)

func trim(users GithubUserList, numTop int) GithubUserList {
	if numTop == 0 {
		numTop = 256
	}
	if len(users) < numTop {
		numTop = len(users)
	}
	return users[:numTop]
}

func clone(users GithubUserList) GithubUserList {
	usersCloned := make(GithubUserList, len(users))
	copy(usersCloned, users)
	return usersCloned
}

type GithubUserList []github.User

func overCommits(u github.User) bool {
	return u.CommitsCount > commitsLimit
}

func overContributions(u github.User) bool {
	return overCommits(u) || u.PublicContributionCount > contributionsLimit
}

func overAll(u github.User) bool {
	return overContributions(u) || u.ContributionCount > allLimit
}

// withinLimits returns the users that aren't over a limit.
func (users GithubUserList) withinLimits(over func(github.User) bool) GithubUserList {
	kept := GithubUserList{}
	for _, u := range users {
		if !over(u) {
			kept = append(kept, u)
		}
	}
	return kept
}

func (users GithubUserList) TopCommits(amount int) GithubUserList {
	u := TopCommitsUsers(clone(users))
	sort.Sort(u)
	return trim(GithubUserList(u), amount)
}

func (users GithubUserList) TopPublic(amount int) GithubUserList {
	u := TopPublicUsers(clone(users))
	sort.Sort(u)
	return trim(GithubUserList(u), amount)
}

func (users GithubUserList) TopPrivate(amount int) GithubUserList {
	u := TopPrivateUsers(clone(users))
	sort.Sort(u)
	return trim(GithubUserList(u), amount)
}

func (slice GithubUserList) MinFollowers() int {
	if len(slice) == 0 {
		return 0
	}
	followers := math.MaxInt32
	for _, user := range slice {
		if user.FollowerCount < followers {
			followers = user.FollowerCount
		}
	}
	return followers
}

type TopCommitsUsers GithubUserList

func (slice TopCommitsUsers) Len() int {
	return len(slice)
}

func (slice TopCommitsUsers) Less(i, j int) bool {
	if slice[i].CommitsCount != slice[j].CommitsCount {
		return slice[i].CommitsCount > slice[j].CommitsCount
	}
	if slice[i].FollowerCount != slice[j].FollowerCount {
		return slice[i].FollowerCount > slice[j].FollowerCount
	}
	return strings.ToLower(slice[i].Login) < strings.ToLower(slice[j].Login)
}

func (slice TopCommitsUsers) Swap(i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}

type TopPublicUsers GithubUserList

func (slice TopPublicUsers) Len() int {
	return len(slice)
}

func (slice TopPublicUsers) Less(i, j int) bool {
	if slice[i].PublicContributionCount != slice[j].PublicContributionCount {
		return slice[i].PublicContributionCount > slice[j].PublicContributionCount
	}
	if slice[i].FollowerCount != slice[j].FollowerCount {
		return slice[i].FollowerCount > slice[j].FollowerCount
	}
	return strings.ToLower(slice[i].Login) < strings.ToLower(slice[j].Login)
}

func (slice TopPublicUsers) Swap(i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}

type TopPrivateUsers GithubUserList

func (slice TopPrivateUsers) Len() int {
	return len(slice)
}

func (slice TopPrivateUsers) Less(i, j int) bool {
	if slice[i].ContributionCount != slice[j].ContributionCount {
		return slice[i].ContributionCount > slice[j].ContributionCount
	}
	if slice[i].FollowerCount != slice[j].FollowerCount {
		return slice[i].FollowerCount > slice[j].FollowerCount
	}
	return strings.ToLower(slice[i].Login) < strings.ToLower(slice[j].Login)
}

func (slice TopPrivateUsers) Swap(i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}

type Organization struct {
	Name        string
	MemberCount int
}

type Organizations []Organization

func (slice Organizations) Len() int {
	return len(slice)
}

func (slice Organizations) Less(i, j int) bool {
	if slice[i].MemberCount != slice[j].MemberCount {
		return slice[i].MemberCount > slice[j].MemberCount
	}
	return strings.ToLower(slice[i].Name) < strings.ToLower(slice[j].Name)
}

func (slice Organizations) Swap(i, j int) {
	slice[i], slice[j] = slice[j], slice[i]
}

func (slice GithubUserList) TopOrgs(count int) Organizations {
	orgsMap := make(map[string]int)
	for _, user := range slice {
		userOrgs := user.Organizations
		orgMatches := companyLogin.FindStringSubmatch(strings.Trim(user.Company, " "))
		if len(orgMatches) > 0 {
			orgLogin := companyLogin.FindStringSubmatch(strings.Trim(user.Company, " "))[1]
			if len(orgLogin) > 0 && !contains(userOrgs, orgLogin) {
				userOrgs = append(userOrgs, orgLogin)
			}
		}

		for _, o := range userOrgs {
			org := strings.ToLower(o)
			orgsMap[org] = orgsMap[org] + 1
		}
	}

	orgs := Organizations{}

	for k, v := range orgsMap {
		orgs = append(orgs, Organization{Name: k, MemberCount: v})
	}
	sort.Sort(orgs)
	if len(orgs) > count {
		return orgs[:count]
	}
	return orgs
}

func contains(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}
