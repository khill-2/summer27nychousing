# NYC Summer 2027 Housing Tracker

Reconstructed from the pasted Milestone 1 brief. The original PLAN.md was unavailable.

1. Set up the Go module, Make targets and push CI. Use small linear commits.
2. Model listings, candidates, sources and statuses. Use integer cents and New York civil dates.
   Default to arrival May 21 or 22 and departure August 21 or 22, 2027, two bedrooms and $5,400/month combined.
   Test full coverage, up to 14 uncovered nights, larger gaps and all-in cost.
3. Use embedded numbered migrations and pure Go SQLite. Track listings, unique source IDs,
   prices and attributed actions. Pending the full schema, reserve tables for candidates and settings.
4. Use Go templates, plain CSS and net/http for two bcrypt logins, quick add, list,
   shortlist, contacted, pass, gone and undo. Show monthly costs, fit, age and source.
5. Provide database and listen flags, structured logs and graceful shutdown.

Acceptance requires both accounts to add and see listings and make test to pass.
The users handle alert email, saved searches and Ohana testing. MapLibre, NYC GeoSearch
and filters follow in M2. Further authentication hardening is planned for M6.

## Updated search requirements

Both people need a weekday 9 AM arrival within 25 minutes to Datadog and 20 minutes to Citi door to door.
Focus Ohana on FiDi through Midtown. Require Manhattan housing and check each office independently. Display both
estimates and retain previously saved exclusions for review. Keep destinations
private. The current walking and subway estimates need summer schedule verification.

See the [daily checks and optional agent integration](daily-checks.md).
