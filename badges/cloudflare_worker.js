// stub CloudFlare worker script which is used to power the badges
addEventListener("fetch", event => {
  event.respondWith(handleRequest(event.request))
})

// in tab order: a badge falls back to the next tab that ranks the login
const TABS = [
  { type: "", mode: "public_commits", descriptor: "public commits" },
  { type: "public", mode: "public_contributions", descriptor: "public contributions" },
  { type: "private", mode: "all_contributions", descriptor: "all contributions" },
  { type: "unfiltered", mode: "unfiltered_commits", descriptor: "unfiltered commits" },
]

function rankedTab(collection, type, login) {
  var tabs = TABS.slice(TABS.findIndex(tab => tab.type == type))
  for (var tab of tabs) {
    var key = collection + (tab.type ? "_" + tab.type : "")
    var names = DATA[key] || []
    var index = names.findIndex(name => name.toLowerCase() == login.toLowerCase())
    if (index >= 0) {
      return { tab: tab, key: key, rank: index + 1, login: names[index] }
    }
  }
  return { tab: tabs[0], key: collection + (type ? "_" + type : ""), rank: 0, login: login }
}

async function handleRequest(request) {
  var path  = new URL(request.url.toString()).pathname
  var route = path.match(/^\/(?<collection>[a-z_]+?)(?:_(?<type>public|private|unfiltered))?\/(?<login>[^\/\.]+)(\.(?<extension>(svg)))?$/)
  
  if (route == null) {
    if (path == "/") {
      return Response.redirect(BASE_URL+"/#badges")
    } else {
      return new Response("Invalid URL requested: "+path, { status: 400 })
    }
  }
  
  var collectionRaw = route.groups["collection"];
  var type = route.groups["type"] || ""
  var collectionKey = collectionRaw + (type ? "_" + type : "")

  if (collectionKey in DATA) {
    var shown = rankedTab(collectionRaw, type, route.groups["login"])
    if (typeof route.groups["extension"] === "undefined") {
      var badge = shown.key == collectionKey ? "" : "?badge=" + TABS.find(tab => tab.type == type).mode
      return Response.redirect(BASE_URL + "/" + shown.key + badge + "#" + shown.login)
    } else {
      var rank = shown.rank
      var displayName = TITLES[collectionRaw] || ""
      
      const COLORS = {
        0: "FF0000",   // red
        1: "FFD700",   // gold
        2: "C0C0C0",   // silver
        3: "CD7F32"    // bronze
      };

      const color = COLORS[rank] || "blue";

      var descriptor = shown.tab.descriptor

      // right-hand message: "#N <DisplayName> (<descriptor>)" or "unranked <DisplayName> (<descriptor>)"
      var message = displayName + (rank == 0 ? " unranked" : " #" + rank) + " (" + descriptor + ")"

      var label = "committers.top rank"

      var shieldsUrl = "https://img.shields.io/badge/" + encodeURIComponent(label) + "-" + encodeURIComponent(message) + "-" + encodeURIComponent(color) + "?logo=github"
     
      var response = await fetch(new Request(shieldsUrl))
      var result = new Response(response.body, response)
      result.headers.set('Cache-Control', 'private, max-age=600, must-revalidate')
     
      return result
    }
  } else {
    return new Response("Country/Region not found: " + collectionRaw, { status: 404 })
  }
}

// BASE_URL and DATA will be defined during deployment process
