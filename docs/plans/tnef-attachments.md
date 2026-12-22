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

- A part whose type is `application/ms-tnef` or `application/vnd.ms-tnef`, or
  any part named `winmail.dat` (some senders label it
  `application/octet-stream`), is decoded and replaced in the attachment list
  by the files it contains, with their own names and a content type guessed
  from the extension (`mime.TypeByExtension`, else `application/octet-stream`).
- If decoding fails or the TNEF holds no files, the `winmail.dat` part stays as
  it is today, so nothing is lost; the failure is not an error for the user.
- Body fallback: when the MIME message has no text or HTML body and the TNEF
  carries one (an HTML body, or plain text), that becomes the body. RTF-only
  bodies (compressed RTF) are out of scope for this branch; they stay unshown,
  as today.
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
- CLI: no new command is needed for users, since the existing
  `messages attachments` export shows the unpacked files. For testing without
  the UI and without a server, add `tidemail tnef unpack FILE --out DIR
  [--json]` on the same `internal/tnefmail` core (owner rule, 2026-11-12:
  every feature gets a CLI equivalent). It reads a local file and writes local
  files only, so it needs no new agent capability. Entry in `docs/cli.md`.

## Decisions and rejected alternatives

| Choice | Rejected | Why |
|---|---|---|
| Use `github.com/teamwork/tnef` | Write our own TNEF parser | Working-style rule: prefer the reference implementation. It is the Go decoder in common use. Caveats: untagged, last commit 2020-01-08 (`go list -m`, 2026-12-22); licence to be checked in the downloaded module before adding it. |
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
