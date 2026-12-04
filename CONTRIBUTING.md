# Contributing

Pull requests go against `master`, for both the code and the website in `site/`. CI checks the formatting and runs `go vet`, `go build` and `go test`, so run `go fmt` and `go vet` before sending one.

## The website

The website is a Jekyll site in `site/`, which the deploy workflow builds after adding each location's data and pages. That data isn't in git, so a local preview (`bundle exec jekyll serve` in `site/`) shows the pages without any rankings.

## Changing presets

A preset in `presets.go` is a list of `location:` search terms: users whose location matches any `include` term are counted, unless it also matches an `exclude` term. Terms match whole words in the free-text location, ignoring case (`wien` doesn't match "Wiener Neustadt"), but accented letters aren't treated as plain ones (`pölten` doesn't match "Polten").

When adding or changing a preset:

* **Add one location per pull request**, as the site isn't deployed while more than one location is waiting for its first rankings.
* **Choose places by a rule you can state**, such as the N largest cities on Wikipedia's list for the country plus any state capitals, and give the rule in the PR. Include the country's name in its own languages and scripts, as the Mongolia (`монгол`) and Iraq (`العراق`) presets do.
* **Check what each term matches** before adding it, for example with the [GitHub CLI](https://cli.github.com/):

  ```
  gh api graphql -f query='query { search(type: USER, query: "type:user location:vizcaya", first: 20) { userCount nodes { ... on User { location } } } }'
  ```

  Drop terms that match nobody. For a name shared with another place, use a more specific term or an `exclude`: `vizcaya` also matched Nueva Vizcaya in the Philippines, so the Basque Country preset excludes `nueva+vizcaya`, and Mongolia excludes `inner+mongolia`.
* **Join multi-word names with `+`** to require all their words, in any order: `baden+bei+wien` matches only that town, while `baden` alone matches over a thousand users, mostly in Germany and Switzerland. Add the spellings people use without accents, such as `pölten`, `poelten` and `polten`.
* **Run the preset locally** with a token in `GITHUB_TOKEN` (see the [README](README.md#running-the-cli)):

  ```
  go run . --preset <name> --output yaml
  ```

  Quote names with spaces, like `--preset "basque country"`; `--list-presets` lists them all. In the PR, give the `total_user_count` and `min_followers_required` it prints, next to the current figures on the location's page.

Since locations are free text, a profile that names several places shows up in all of them, unless it matches more than four presets (see the [FAQ](https://committers.top/faq#why-am-i-not-on-this-list)); a preset change can't fix that.
