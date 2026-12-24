![CI](https://github.com/varshitaag/URL-shortener/actions/workflows/ci.yml/badge.svg)

# URL-shortener
Condenses bulky links into compact addresses using a quick redirect (like a 301 or 302).  Counts how many people click and often shows where they came from or what device they used.

Curl examples-
# Option A: Invoke-RestMethod
Invoke-RestMethod -Method Post -Uri http://localhost:8080/shorten `
  -ContentType "application/json" `
  -Body '{"url":"https://example.com/hello"}'

# Option B: put the JSON in body.json and use curl.exe
curl.exe -i -X POST localhost:8080/shorten -H "Content-Type: application/json" --data "@body.json"

# Follow nothing, just see the redirect:
curl.exe -i localhost:8080/<code>

GIT stuff--
Switching to main first and then running git pull origin main updates your local main branch directly - git switch main, then, git pull origin main (before commiting and pushing chnages made in side branch to main branch)