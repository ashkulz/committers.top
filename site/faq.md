## Frequently asked questions

### Why am I not on this list?

This could be due to a number of things.

1. GitHub's API doesn't allow sorting by contributions, so each location first takes its 1,000 most-followed users and then ranks those by contributions. This means you need a minimum number of followers to be on this list, and each page shows that minimum. Each tab then lists only the top 256.
2. Your activity is above the [yearly limits](#why-are-there-yearly-limits):

   * **Public commits**: 7,500 (~20/day)
   * **Public contributions**: 10,000 (~27/day)
   * **All contributions**: 20,000 (~55/day)

   Going over a limit leaves you out of its tab and every later tab with limits. The **Unfiltered commits** tab has none, so you can still be ranked there. The limits cover the last year just like the counts. You can be ranked again on the other tabs on a later refresh once your counts drop to or below them.
3. Your GitHub location doesn't match any of the location's search terms. Locations are free text rather than places on a map, so rural areas may be missed, but adding your country's name to your GitHub location usually helps.
4. You have mostly private contributions. These only count on the **All contributions** tab of each location's page. This arrangement is done to favor open source contributions over private contributions.
5. Your location matches more than four of the site's locations, for example because it lists many countries. Rather than show such a profile on every one of their pages, it's left out of all of them. Some place names match more than one location, so list just the places you want to be ranked in.

### Why are there yearly limits?

Before the limits, inflated counts held the top of many lists, from automated data updates to bulk-generated commits (see [#22](https://github.com/ashkulz/committers.top/issues/22)). The limits keep those counts from dominating the rankings.

Human attention is why there's a limit at all: the limits are meant to keep the counts the site ranks broadly comparable at the scale of one person's work. The site doesn't measure attention, though.

The limits can't tell how a change was made or how much attention went into it. So some very prolific people are over them too, and an automated account below them can still come first. Where to draw the line is a judgement, and the limits were set higher than first planned after looking at the data.

If you'd like your agents' commits kept apart from your own, you can make them from a separate account, for example `github-actions[bot]` in a workflow or a machine account for an agent. That's an option, not a requirement.

The limits apply one rule to everyone with no exceptions, rather than judging profiles one by one. Please only [open an issue](https://github.com/ashkulz/committers.top/issues) about them if you have a proposal that's backed by data and applies one rule to everyone too.

### Why does my count differ from my GitHub profile?

Depending on your settings, your GitHub profile shows either only your public contributions or both your public and private ones, so its count can differ from every tab. To see what the API returns for you, run this with the [GitHub CLI](https://cli.github.com/):

```
gh api graphql -f query='
query {
  viewer {
    login
    contributionsCollection {
      totalCommitContributions
      contributionCalendar {
        totalContributions
      }
      restrictedContributionsCount
    }
  }
}'
```

### What data does committers.top keep?

Only what GitHub's public API returns for ranked users: their login, name, avatar and contribution counts. Each update saves it as a workflow artifact, not in git, and each saved copy expires after 14 days, like the workflows' logs.

### How do I opt out?

Send an email to the maintainer. You're left out of each location from its next refresh, within 5 days, and older saved copies of the rankings expire within 14 days. The code lists opted-out users only by a hash of their login, so it doesn't name them.
