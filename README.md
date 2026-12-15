# committers.top

[![update rankings](https://github.com/ashkulz/committers.top/actions/workflows/update_rankings.yml/badge.svg?branch=master)](https://github.com/ashkulz/committers.top/actions/workflows/update_rankings.yml)

[committers.top](https://committers.top) ranks the most active GitHub users in each location, using GitHub's public API. Its [FAQ](https://committers.top/faq) explains how the rankings work.

## How it works

* The **update rankings** workflow refreshes each location every few days with the Go CLI in this repository. It keeps the data as a workflow artifact that expires after 14 days, so the data is never committed.
* The **deploy** workflow builds the Jekyll site in `site/` with that data, publishes it with GitHub Pages and updates the [badges](badges/README.md).
* GitHub disables the schedule after 60 days without commits. `gh workflow enable update_rankings.yml` restarts it, and the site keeps its last complete version while any lost data is rebuilt.

## Running the CLI

The CLI needs a [GitHub token](https://github.com/settings/tokens) without any scopes, as everything it reads is public. Set it in `GITHUB_TOKEN`, or pass it with `--token` if you don't mind it in your shell history.

```
go run . --preset germany --output csv --file germany.csv
```

`--list-presets` lists the presets, and `--output` takes `plain`, `csv` or `yaml`. The plain and CSV outputs rank by all contributions, so they leave out users above the **All contributions** tab's [yearly limits](https://committers.top/faq#why-am-i-not-on-this-list).

## Contributing

Pull requests go against `master`, for both the code and the website. [CONTRIBUTING.md](CONTRIBUTING.md) covers preset changes and previewing the website.
