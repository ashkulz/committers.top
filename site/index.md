## Most active GitHub users

This is a list of most active GitHub users in different countries/regions. The [FAQ](faq) explains how the rankings work.
<ul class="country-list">
{% assign locations = site.data.locations | sort %}
{% for loc_hash in locations %}
  {% assign location = loc_hash[1] %}
  <li><a href="{{location.page | remove: '.html'}}">{{location.title}}</a></li>
{% endfor %}
</ul>

You can get a combined machine-readable JSON for:
<ul>
<li><a href="rank_only.json">rank-only with categories</a></li>
</ul>
A subset specific to each country/region is available on the individual page linked above.

### Badges

Badges are also available, which you can include on your profile pages. Simply include the following markdown for users:
```markdown
[![committers.top badge](https://user-badge.committers.top/REGION/USERNAME.svg)](https://user-badge.committers.top/REGION/USERNAME)
```
For organizations, you need to use a slightly different markup:
```markdown
[![committers.top badge](https://org-badge.committers.top/REGION/ORGNAME.svg)](https://org-badge.committers.top/REGION/ORGNAME)
```
If you aren't ranked on a badge's tab, it shows your rank on the next of the region's tabs that ranks you and links there. It only says "unranked" when none of them do.
