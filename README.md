# Summer in NYC

A shared housing search for two people. Go 1.25, SQLite, embedded templates and CSS.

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
database private. Sessions expire after 12 hours or on restart.

For a different path or port, run `bin/tracker -db housing.db -listen 127.0.0.1:8081`.
Migrations run on startup. Back up the database before upgrading.
Keep the service local during development. Remote use needs HTTPS, `-secure-cookie`
and login rate limiting at the reverse proxy.

## Comparing listings

- Defaults live in `internal/listing.Summer`. May 21 to August 21, 2027 is a
  three-month stay with exclusive checkout. Dates are New York calendar dates.
- Rent and utilities are monthly. Fees and cleaning are one-time costs divided
  across the three months. The combined budget is $5,400 per month.
  This estimate excludes replacement lodging for uncovered nights.
- Quick add uses the listing host and normalized path plus query as the source ID.
  It ignores common tracking parameters and uses room IDs for Airbnb.
- Pass and Gone keep the listing visible for undo. Undo reverses the latest
  outstanding decision across both users. Refresh before acting on stale data.

## Checks

`make test lint` runs unit and HTTP integration tests, vet and Staticcheck.
`go test -race ./...` checks for data races with a local C toolchain.
See [the milestone brief](docs/PLAN.md) for scope.
