# Daily housing checks · proposed integration

Use the tracker as the shared record. Today both users can queue direct
links or import a saved email. The following automation is planned.

## 1. Collect alerts in code

Use a dedicated alerts mailbox and separate saved searches for Manhattan
two-bedroom summer rentals. Check which sources actually deliver alerts.
Start with a daily Vercel Cron job authenticated with CRON_SECRET. Schedule
12:00 UTC (8 AM EDT, 7 AM EST). The search arrival target stays at 9 AM local.

Read only the dedicated mailbox via read-only Gmail OAuth. Keep the refresh
token server-side. Use a durable cursor with an overlap window, bounded
batches and retry backoff. Parse supported direct links with internal/alerts.
Reuse the tracker’s source IDs and Queue transaction. Record dismissals so
replayed messages cannot reintroduce them. Advance the cursor only after
successful writes. Store counts, errors and last success, never raw mail.

## 2. Screen and summarize

Keep incomplete leads in Inbox. Where permitted structured data is available,
validate a confident address match and run the same Manhattan and two-office
checks used by the app. Flag ambiguous addresses, missing fees, partial dates
and possible flex bedrooms for review. Rank likely matches by date coverage,
all-in cost and slower commute. Show new items since the last digest with
source links, both times and uncertainty. Keep all decisions manual.

## 3. Connect an optional custom Dot

Use Dot for permitted sources without alerts or ambiguous listing text.
First verify its scheduler, authenticated HTTP and secret storage capabilities.
If supported, add a write-only POST /api/leads endpoint with an independent
revocable bearer token, request limits, allowed listing hosts and idempotent
source IDs. Accept up to 50 direct URLs. Never fetch arbitrary submitted links.
Return accepted and duplicate counts. No access to settings, office addresses,
mailbox, decisions or interactive logins. Treat listing content as untrusted.

For chat summaries, expose a separate read-only, redacted digest through an
authenticated tool if the chat supports one. Otherwise copy the daily digest
or paste Dot's direct links into Inbox. A webhook into the tracker alone
cannot start or resume a Codex conversation.

## Acceptance checks

Replay the same batch, including dismissed leads, and expect no new entries.
Simulate a failed mailbox read and retry without losing leads. Reject unauthorized
submissions. A missing pin or one 26-minute trip must never produce a match.
Distinguish zero results from a failed check. Compare unique matches per week
and review time before expanding Dot's role.
