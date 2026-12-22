# Unpack winmail.dat (TNEF) attachments

Branch: `feat/tnef-attachments`, cut from `main` (d3aba338).

## Why

Outlook and Exchange sometimes send a message in Microsoft's TNEF format: the
real attachments (and sometimes the formatted body) travel inside one
`application/ms-tnef` part named `winmail.dat`. Gmail unpacks it for display;
tidemail lists the raw MIME parts, so the user sees one opaque `winmail.dat`
instead of the files. Reported by the owner on 2026-12-22 for a recent message
from an Outlook sender; the same message looks normal in Gmail. Not a
regression: as of d3aba338 no code, commit, or issue in either repo mentions
TNEF or winmail (searched 2026-12-22).

Not yet confirmed on the reported message (the Gmail connector was not
available): its part should be `Content-Type: application/ms-tnef`. A raw
`.eml` of it is wanted as the real-world test sample.

## Behaviour

- A part whose type is `application/ms-tnef` or `application/vnd.ms-tnef` is
  decoded and replaced in the attachment list
  by the files it contains, with their own names and a content type guessed
  from the extension (`mime.TypeByExtension`, else `application/octet-stream`).
- If decoding fails or the TNEF holds no files, the `winmail.dat` part stays as
  it is today, so nothing is lost; the failure is not an error for the user.
- If some files come back without contents, the unpacked ones are listed and
  `winmail.dat` stays beside them, retyped `application/octet-stream` so a
  later cache pass does not unpack the same files twice.
- Body fallback: when the MIME message has no text or HTML body and the TNEF
  carries an HTML body, that becomes the body. The TNEF plain-text body
  (`MAPIBody`) is not used: its encoding is unknown and no fixture exercises
  it. RTF-only bodies (compressed RTF) are out of scope; they stay unshown, as
  today.
- The unpacked files behave like any other attachment: listed, opened with
  Alt+O (same `attachopen.Assess` checks), exported by
  `tidemail messages attachments`, forwarded, and counted by
  `has:attachment`.

## Where

- `internal/imap/parse.go`, `parseBody`: the single place every fetch path
  (sync, `FetchReadable`, `FetchAttachment`) turns MIME into attachments. The
  TNEF branch goes in its `switch`, before `default:`. Decoding lives in a
  small new package, `internal/tnefmail` (`Unpack(data []byte) ([]File, Body,
  error)`), so it can be tested on its own and called from the CLI.
- `internal/imap/readable.go`, `wantedForReading`: a TNEF part must be fetched
  when reading, because a part left on the server cannot be unpacked. The
  unpacked files then carry their data, and no `Part` path (they have no IMAP
  part of their own). Their `Ordinal` is the TNEF part's.
- Already-cached mail: sync stores a message once and never re-parses it, so
  mail cached before this branch keeps `winmail.dat` (found during
  implementation, 2026-12-22). `tidemail messages unpack-tnef (cache:ID |
  --all) [--json]` rewrites those cached messages through
  `mailapp.UnpackCachedTNEF` (`db.ReplaceAttachments`, one transaction, parts
  kept in their original order). This is also the feature's CLI entry point
  (owner rule, 2026-11-12), replacing the `tnef unpack FILE` command first
  planned: it serves both purposes with one command. It writes the cache, so
  under `--agent` it needs its own capability, `attachments.unpack`, denied by
  default. Explicit, not automatic at startup: working-style says background
  writes are opt-in.

## Decisions and rejected alternatives

| Choice | Rejected | Why |
|---|---|---|
| Use `github.com/teamwork/tnef` | Write our own TNEF parser | Working-style rule: prefer the reference implementation. It is the Go decoder in common use. MIT (checked in the module, 2026-12-22). Untagged, last commit 2020-01-08. Run on its 17 test files (2026-12-22): panics on 2 (`panic`, `garbage-at-end`), returns 8.3 names where the long name is only in MAPI properties (`ALLPRO~1.DAT`, `208225~1.mp3`), and empty data for files stored as MAPI objects. Hence the panic recovery and the keep-on-incomplete rule. If the owner's real Outlook mail shows 8.3 names, the next step is a fork of the library that reads `PR_ATTACH_LONG_FILENAME`. |
| Detect by content type only | Also by the name `winmail.dat` | A container kept after a partial decode is retyped `application/octet-stream`; name detection would unpack it again. Revisit if a real sample arrives labelled octet-stream. |
| Replace `winmail.dat` with its contents | Show both | The container is useless to the user, and Gmail and Thunderbird show only the contents. Keep the container only when decoding fails. |
| Decode in `parseBody` (at fetch time) | Decode when the user opens `winmail.dat` | One place, and search, export, forward and the attachment count all see the real files without extra code. Cost: a TNEF part is always downloaded when reading (it is usually the message's whole payload anyway). |
| Body fallback only when MIME has no body | Always prefer the TNEF body | The MIME body is what the sender's server chose to send; TNEF bodies are usually a duplicate. |

## Safety

TNEF bytes come from the sender, so they are untrusted input to a 2020
library. Add a Go fuzz test (`FuzzUnpack`) that checks `Unpack` never panics,
and recover from a panic inside `Unpack` so a bad part degrades to the
`winmail.dat` fallback instead of crashing sync. Unpacked filenames go through
the same `sanitizeControl` and the export path's filename cleaning as any
other attachment (no path traversal from a name like `../../x`).

## Tests

- `internal/tnefmail`: unpack a sample `winmail.dat` with two attachments
  (fixture under `testdata/`; the library's own test files are a source if
  their licence allows, else one generated with a known tool), a corrupt
  input, an empty TNEF, and the fuzz test.
- `internal/imap`: `parseBody` on a multipart message with a TNEF part lists
  the inner files and not `winmail.dat`; with a corrupt TNEF part keeps
  `winmail.dat`; a TNEF-only message gets its HTML body.
- `wantedForReading` returns true for an `application/ms-tnef` part.
- The owner's real message, once a sample is available, checked by hand in
  `tidemail-dev` and with `tidemail tnef unpack`.

## Docs (upstream AGENTS.md checklist)

`CHANGELOG.md` (Unreleased), `docs/guide.md` (attachments section, one
sentence), `docs/cli.md` (`tnef unpack`), README/STATUS if they list
attachment support. No key binding, so no `keybindings.csv` row.

## Then

Merge into `mine` per the live merge order in the vault's `BRANCH-PLAN.md`
(add this branch there), build, check the real message.
