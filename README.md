# Summer in NYC

A shared housing search for two people. Go 1.25, SQLite, embedded templates and CSS.

## Try the demo

Run `make demo`, then visit http://127.0.0.1:8080. Sign in as Alex or Sam with
password `demo`. This mode always uses a new in-memory database. Never expose
it to the public or enter real housing details in it.

## Run locally

Use Go 1.25.x and Make. In Bash, from the checkout, run the following.
Enter a different password at each prompt. Only the bcrypt hashes are exported.

```bash
mkdir -p bin
CGO_ENABLED=0 go build -o bin/tracker ./cmd/tracker
export USER_ONE=alex USER_TWO=sam
read -rs -p 'First password: ' password && echo
HASH_ONE=$(printf '%s\n' "$password" | bin/tracker -hash)
read -rs -p 'Second password: ' password && echo
HASH_TWO=$(printf '%s\n' "$password" | bin/tracker -hash)
unset password
export HASH_ONE HASH_TWO
make run
```

Open http://127.0.0.1:8080. Replace the example names as needed.
The process reads environment variables directly. Keep hashes and the SQLite
database private. Sessions expire after 12 hours and are revoked on sign-out.

For a different path or port, run `bin/tracker -db housing.db -listen 127.0.0.1:8081`.
Migrations run on startup. Back up the database before upgrading.
Keep the service local during development. Remote use needs HTTPS, `-secure-cookie`
and login rate limiting at the reverse proxy.

## Changing your password

Select your username in the top bar to open `/password`. Enter your current
password and a new password twice. Saving signs you out on every device.
Your housemate stays signed in.

USER_ONE and USER_TWO define the allowed usernames. HASH_ONE and HASH_TWO
seed bcrypt hashes on first use. The database keeps subsequent password
changes across deployments. Changing a seed does not reset an existing
account. Do not reuse usernames when inviting a different person.

## Comparing listings

- Edit search updates both users’ preferences. Defaults live in `internal/listing.Summer`. May 21 to August 21, 2027 is a
  three-month stay with exclusive checkout. Dates are New York calendar dates.
- Rent and utilities are monthly. Fees and cleaning are one-time costs divided
  across the three months. The combined budget is $5,400 per month.
  This estimate excludes replacement lodging for uncovered nights.
- Quick add uses the listing host and normalized path plus query as the source ID.
  It ignores common tracking parameters and uses room IDs for Airbnb.
- Pass and Gone keep the listing visible for undo. Undo reverses the latest
  outstanding decision across both users. Refresh before acting on stale data.

## Using the workspace

- Filter by budget, bedrooms, coverage, stage or keyword. Use Compare on multiple
  cards for total, monthly and per-person costs. Edit & history tracks price changes.
- Use Inbox for up to 50 direct links or one saved .eml (2 MiB max). Supported
  URL patterns are listed in [the parser](internal/alerts/mail.go). The parser
  ignores attachments and tracking redirects. Confirm each candidate manually.
  Email delivery and mailbox monitoring are separate from this importer.
- The overview uses approximate [NYC Planning NTA boundaries](https://data.cityofnewyork.us/d/9nt8-h7nd).
  Regenerate with Python 3 and Shapely 2 via `python scripts/districts.py`.
  Neighborhood names may be ambiguous. Use Find with NYC GeoSearch to send
  an address to NYC Planning and choose a specific match.
- Street map loads MapLibre from jsDelivr and tiles from OpenStreetMap.
  These services see the browser IP and tile requests reveal the viewed area.
  The embedded overview works without them.

## Vercel

Use the Go preset at the repository root. [cmd/server](cmd/server/main.go)
reads the platform PORT, uses secure cookies and requires DATABASE_URL for
a dedicated PostgreSQL database with TLS. The database role must be able to
create tables. Migrations run at startup under an advisory lock. Keep production
and preview databases separate. Set USER_ONE, USER_TWO, HASH_ONE and HASH_TWO
in Vercel environment settings using the bcrypt recipe above, without shell quotes.
Use fresh private credentials. The sample logins are only for local demo mode.
Vercel preview deployments without a database can set TRACKER_SAMPLE=1
for a read-only example. Production always requires a database.
The app limits login attempts by peer IP per process. Configure edge rate
limiting for public traffic. Back up PostgreSQL before updates.

## Checks

`make test lint` runs unit and HTTP integration tests, vet and Staticcheck.
`go test -race ./...` checks for data races with a local C toolchain.
Set TEST_POSTGRES to a disposable database URL to also run the isolated PostgreSQL suite. See [the milestone brief](docs/PLAN.md) for scope.
