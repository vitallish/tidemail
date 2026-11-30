# Search: operators, dates, server search, related (plan)

Issues: vitallish/tidemail #8 (operators, `has:attachment`), #15 (related
messages), groundwork for #12 (saved searches). Written 2026-11-12, before
implementation. Status: decisions accepted by the owner 2026-11-12; implementation next.

## What exists today (read from the code, 2026-11-12)
- `/` searches the local cache only: `db.SearchAllMessages` ->
  `ParseSearch` (`internal/db/search_tags.go`) splits words from `#tags`;
  words become one FTS5 MATCH, all ANDed, last word as a prefix
  (`ftsQuery`, `internal/db/messages.go`).
- FTS columns: `subject, from_addr, to_addr, cc_addr, body_text`
  (`messages_fts`). So subject, body, from, to (and cc) are searchable today,
  but only as "anywhere in those columns": no way to say "from X".
- Dates: not searchable. `messages.date` is a unix column, unused by search.
- No OR, no negation, no `has:attachment` (the column `has_attachment` exists).
- Server: not used by search at all. The guide says so ("Search only reaches
  mail TideMail has cached", `docs/guide.md`). The IMAP client already runs
  `UIDSearch` for sync (`internal/imap/parse.go`) so the plumbing exists.

## Query language (one parser, two backends)
Implicit AND between terms. `OR` (uppercase) between terms, `-term` to
exclude, `"quoted phrase"`. Parentheses are NOT in the first cut.

| Term | Meaning | Local | Server (IMAP) |
|---|---|---|---|
| `word` | anywhere (subject, from, to, cc, body) | FTS5 | `TEXT word` |
| `subject:x` `from:x` `to:x` `cc:x` `body:x` | one field (`to:` also covers Cc, as upstream) | FTS5 column filter | `SUBJECT` `FROM` `TO` `CC` `BODY` |
| `after:2026-01-01` `before:...` `on:...` | date | `messages.date` | `SINCE` `BEFORE` `ON` (date only, server time zone) |
| `after:7d` `after:3m` | relative date | same | same |
| `has:attachment` | has an attachment | `has_attachment` | post-filter after fetch (Decision 5) |
| `is:unread` `is:starred` | flags | `read` `starred` | `UNSEEN` `FLAGGED` |
| `#tag` | tag on a row | as today | never (tags are local) |
| `related:` | the selected message's conversation | see below | `HEADER` searches |

Bare text with no operators behaves exactly as today (same results), so
nothing changes for people who do not use operators.

## Server search
IMAP SEARCH runs per mailbox, so a search over several folders is one query
per folder. Rules:
- Local results show immediately as you type (unchanged). Server search runs
  only when asked (a key / palette command, shown in the footer), never per
  keystroke: it costs a round trip per folder and some servers are slow.
- The same parsed query is compiled to `imap.SearchCriteria`; terms the
  server cannot express (`#tag`, maybe `has:attachment`) are applied locally
  after fetch, and the status line says so.
- Matching UIDs not yet cached are fetched (existing `fetchNumSet`) and
  stored (`storeFetchedMessages`), so opened results behave like any message.
- Capped per folder (default 100 newest hits) with a "more available" line.

## Related (#15) in the same search
`related:` expands the selected message to the closure of
Message-ID / In-Reply-To / References across all cached mailboxes of the
account (subject never used, case-insensitive IDs, cycles safe), shown as a
search result with the folder on each row. Server step: IMAP
`HEADER Message-ID|In-Reply-To|References <id>` per folder not fully cached
(Gmail All Mail covers everything in one query). Esc restores the previous view.

## Tests (no mail account needed)
- Parser: table tests for every term, quoting, OR, negation, bad dates.
- Local backend: seeded in-memory DB; each operator, OR/NOT, dates, tag
  combination, and "no operators == old results" regression.
- Server backend: `imapmemserver` (already used in `internal/imap`) for
  SEARCH criteria and the fetch-and-store path. GreenMail lacks UID SEARCH
  (known, `CLAUDE.md`) so it cannot test this.
- Live check on Proton Bridge and Gmail by the owner (Bridge's SEARCH
  support for BODY/TEXT is NOT verified; Gmail's is documented).

## Decisions (owner, 2026-11-12: all accepted, 5 revised)
1. Server search runs on an explicit key/command, not automatically.
2. Scope: the current account's folders by default.
3. Cache what the server returns, so results behave like any message.
4. Date semantics: `after:` inclusive, `before:` exclusive, local time.
5. `has:attachment` is a local post-filter (revised from "local-only"):
   IMAP has no attachment criterion, so the server narrows by the other
   terms, the hits are fetched and cached, then `has_attachment` filters
   them. Gmail may use `X-GM-RAW has:attachment` as an optimisation. A bare
   `has:attachment` over uncached mail is refused with a status note
   ("add another term, or sync more history") rather than fetching a whole
   folder. Works on Proton Bridge because it needs nothing from the server.
   Revised 2026-11-12 (owner, after trying it): a server search also gets
   `after:<N>d` unless the query has a date, N = `server_search_window_days`
   (default 365, 0 = off). Reason: long searches on big mailboxes, and it gives
   a bare `has:attachment` a criterion the server can run, so it is no longer
   refused while the window is on. Rejected: a separate "attachments only"
   mode, since the window is simpler and also speeds every other search.
   Cost: mail older than the window is not reached unless the query says so.

## Docs and bookkeeping
Guide section (replaces the "Search covers..." paragraph and the cache note),
help text, palette entry, CHANGELOG, README feature line, `keybindings.csv`
row. Key hard-coded here per the key rule; `[keys]` registration later.

## Rebuilt on upstream v1.10.3 (2026-11-30, sync issue vitallish/tidemail#33)

Upstream added its own pieces since this plan: a search grammar (`parseSearch`,
interactive / CLI / CLI-exact modes, `*` prefixes, `--exact`, scoped reads) and
its own server search (`495d08f`, Ctrl+G, `CacheServerSearchMatches`,
`search_only` rows, 25 newest hits per folder, no way to get the next 25).
Decisions of the owner, 2026-11-30, and the alternative each one rejected:

1. **Layer on upstream's parser (option C).** Plain queries go through
   upstream's code unchanged (their grammar and tests stay as they are). A query
   that uses one of my operators (`OR`, `-term`, `after:`/`before:`/`on:`,
   `body:`, `has:`, `is:`) is parsed by `internal/searchquery` and compiled to
   SQL that reuses upstream's helpers (`ftsIndexable`, `completeAddress`,
   `exactAddressWhere`, `tagPredicate`, `searchFieldColumns`).
   Rejected: replacing their parser (A: rewrites their search code and tests);
   extending `SearchTerms` (B: it is AND-only, so OR does not fit).
   Consequence: `--exact`, `*` and quoted-phrase CLI modes apply to plain
   queries only; with my operators the interactive grammar is used.
2. **Server search builds on upstream's caching.** Ctrl+G keeps upstream's flow
   (`startServerSearch`, cancel, status note, 25 per folder,
   `CacheServerSearchMatches` with its UID-validity check and `search_only`).
   My part: the IMAP criteria come from the compiled query, not one TEXT
   term, with the 365-day window; UIDs already cached are skipped, so pressing
   Ctrl+G again fetches the next 25 matches (upstream always refetches the
   newest 25). Shared per-folder step lives in `internal/mailapp`, so the
   command line (`messages search --server`) and the TUI run the same code.
3. **After a server search the list is the local search over the cache**
   (accumulates across repeats), not only the matches of the last run.
   Rejected: keeping upstream's list of just the last 25 hits plus a new
   "next 25" action. Cost: a server hit that local full-text search tokenises
   differently can be missing from the list.
4. `related-messages` stays stacked on this branch and is rebuilt on the same
   core after this lands.

Test coupling kept: `searchServerFolder`, `serverSearchDone`,
`serverSearchLimit` keep their names and meaning (upstream's
`audit_regressions_test.go` uses them).
