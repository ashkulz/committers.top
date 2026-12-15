## Frequently asked questions

### Why am I not on this list?

This could be due to a number of things.

1. GitHub's API doesn't allow sorting by contributions, so each location first takes its 1,000 most-followed users and then ranks those by contributions. This means you need a minimum number of followers to be on this list, and each page shows that minimum. Each tab then lists only the top 256.
2. Your activity is above the yearly limits:

   * **Public commits**: 7,500 (~20/day)
   * **Public contributions**: 10,000 (~27/day)
   * **All contributions**: 20,000 (~55/day)

   Human attention rarely scales to that level of effort over a whole year, so going over a limit leaves you out of its tab and [every later tab](#what-do-the-tabs-on-a-locations-page-mean).

   The limits can only measure volume, not how the activity is produced (by hand or with AI agents), so some very prolific people are over them too. Like the counts, they cover the last year, so you're back on a later refresh once your counts drop.

   If automation or an agent is what pushes you over, make those commits as a bot account (for example `github-actions[bot]` in a workflow, or a separate machine account for an agent), so they don't count towards your profile.

   The limits apply one rule to everyone with no exceptions, rather than judging profiles one by one. Please only [open an issue](https://github.com/ashkulz/committers.top/issues) about them if you have a proposal that's backed by data and applies one rule to everyone too.
3. Your GitHub location doesn't match any of the location's search terms. Locations are free text rather than places on a map, so rural areas may be missed, but adding your country's name to your GitHub location usually helps.
4. You have mostly private contributions. These only count on the **All contributions** tab of each location's page. This arrangement is done to favor open source contributions over private contributions.
5. Your location matches more than four of the site's locations, for example because it lists many countries. Rather than show such a profile on every one of their pages, it's left out of all of them. Some place names match more than one location, so list just the places you want to be ranked in.

### What do the tabs on a location's page mean?

Each tab ranks the 1,000 most-followed users by a different count over the last year, leaves out those above its yearly limit or an earlier tab's, and lists the top 256:

* **Public commits** (the default): commits to public repositories.
* **Public contributions**: all public contributions, such as commits, pull requests, issues and reviews.
* **All contributions**: public and private contributions, for users who show private contributions on their profile.

Depending on your settings, your GitHub profile shows either only your public contributions or both your public and private ones, so its count can differ from every tab. To see what the API returns for you, run this with the [GitHub CLI](https://cli.github.com/):

```
gh api graphql -f query='
query {
  viewer {
    login
    contributionsCollection {
      totalCommitContributions
      restrictedContributionsCount
      contributionCalendar {
        totalContributions
      }
    }
  }
}'
```

### What data does committers.top keep?

Only what GitHub's public API returns for ranked users: their login, name, avatar and contribution counts. Each update saves it as a workflow artifact, not in git, and each saved copy expires after 14 days, like the workflows' logs.

### How do I opt out?

Send an email to the maintainer. You're left out of each location from its next refresh, within 5 days, and older saved copies of the rankings expire within 14 days. The code lists opted-out users only by a hash of their login, so it doesn't name them.
