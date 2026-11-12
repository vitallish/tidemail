# TideMail

**Mail for people who live in a terminal.**

[![TideMail on The Terminal Index](https://cli.masoko.net/badge/tidemail.svg)](https://cli.masoko.net/tools/tidemail/)
[![Latest release](https://img.shields.io/github/v/release/allisonhere/tidemail?style=flat-square)](https://github.com/allisonhere/tidemail/releases/latest)
[![License: MIT](https://img.shields.io/github/license/allisonhere/tidemail?style=flat-square)](LICENSE)
[![Stars](https://img.shields.io/github/stars/allisonhere/tidemail?style=flat-square)](https://github.com/allisonhere/tidemail/stargazers)
[![Sponsor on GitHub](https://img.shields.io/badge/GitHub%20Sponsors-support%20TideMail-EA4AAA?style=flat-square&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/allisonhere)

TideMail keeps your accounts, message list, and reading pane on one screen. It
speaks IMAP and SMTP, stores its cache on your machine, and gives the keyboard
the good seat.

![TideMail: accounts and folders, the unified inbox, and the reading pane, with the theme picker open](images/tidemail.png)

[Watch the 40-second intro video](https://mylivelab.com/assets/videos/tidemail-intro-web.mp4)

> “A terrific TUI makes this easy to configure and use” — Joey Sneddon, [OMG! Ubuntu!](https://www.omgubuntu.co.uk/2026/12/tidemail-terminal-email-client)<br>
> “You want terminal email that looks great and works out of the box: TideMail.” — [portalZINE](https://portalzine.de/tidemail-terminal-email-is-back-and-the-eudora-pegasus-and-pine-crowd-will-feel-right-at-home/)<br>
> “TideMail combines traditional terminal email management with conveniences more commonly associated with graphical clients…” — Steve Emms, [LinuxLinks](https://www.linuxlinks.com/tidemail-keyboard-first-terminal-email-client/)

<a href="https://upstar.dev/r/allisonhere/tidemail"><picture><source media="(prefers-color-scheme: dark)" srcset="https://upstar.dev/badge/allisonhere/tidemail/day/cli-tools-dark.svg"><img alt="Upstar: #3 of the day in CLI tools" src="https://upstar.dev/badge/allisonhere/tidemail/day/cli-tools.svg" width="250" height="55"></picture></a>

## Highlights

- **Scriptable, and safe to hand to an AI agent.** The `tidemail` command
  lists, searches, and reads your mail, drafts and sends, and runs the outbox,
  with JSON output. [More below](#scripting-and-ai-agents).
- **No config file editing.** Accounts, settings, filters, and plugins are all
  set up inside the app.
- **One view for every account.** A unified inbox, plus every account, folder,
  and label, on the same three-pane screen.
- **Mail state stays in sync.** Read state, stars, archive, move, and delete go
  through IMAP, and push (IMAP IDLE) brings new mail in as it arrives.
- **A few seconds to change your mind.** `Ctrl+Z` stops a queued send or undoes
  a delete, archive, or move. The [Outbox](docs/guide.md#writing-mail) (`O`)
  keeps failed sends across restarts.
- **Compose your way.** Selection, clipboard, undo, Find/Replace, optional Vim
  mode, offline spell check, [templates](docs/guide.md#templates), and
  [sending identities](docs/guide.md#sending-identities) with their own
  signatures.
- **See the pictures.** On Ghostty, Kitty, and Rio, images in HTML mail render
  inline. Remote images wait until you press `i`.
- **Safe links.** Every link shows its real destination, and a label that names
  a different site is flagged. `Ctrl+B` opens the message in your browser with
  tracking blocked.
- **Search everything.** Search the local cache with `from:`, `to:`,
  `subject:`, and `#tags`, or press `Ctrl+G` to search your mail servers.
- **[Thunderbird-compatible tags](docs/guide.md#thunderbird--imap-mail-tags)**
  you add with `#` and a few letters,
  [filters and retention rules](docs/guide.md#filters), and
  [expandable conversations](docs/guide.md#expandable-conversations).
- **54 themes, all readable.** Catppuccin, Tokyo Night, Rosé Pine, Gruvbox,
  Nord, and [more](docs/themes.md), each checked against contrast minimums.
  The `match-omarchy` and `match-system` themes follow your desktop.
- **Your password manager.** Keep passwords in the system keychain, or read them
  from `pass`, `rbw`, `op`, or any command
  ([how](docs/guide.md#passwords-and-api-keys)).
- **Optional extras.** AI summaries and proofreading (off until you add a
  provider), [PGP](docs/guide.md#pgp-encryption-and-signing) and other
  [plugins](docs/guide.md#plugins-experimental), mouse support, and desktop
  notifications that open the message.

## A closer look

Every row carries its tags: who is waiting on a reply, what is urgent, and what
kind of mail it is. (Rosé Pine theme.)

![The unified inbox in the Rosé Pine theme, with reply, important, urgent, and category tags on each row and a message open in the reading pane](images/inbox-tags.png)

**Needs You** gathers the mail that wants an answer. Here TideMail flags a
phishing link: its label names the bank, but it goes to another site.
(Tokyo Night theme.)

![The Needs You view in the Tokyo Night theme, with a suspicious bank email open and its link flagged because the real destination differs from the label](images/needs-you-safe-links.png)
- **NO config file editing, all in the GUI.**
- **One view for every account.** Read a unified inbox or open any account,
  folder, or label from the same three-pane screen.
- **Send from the right address.** Pick an account or an additional From address
  from the compose From row. Additional addresses share their account's SMTP
  settings, Drafts folder, and signature.
- **Open mail from a notification.** On Linux, use **Read** or click a new-mail notification to
  open its message in the reader (the first unread one for a batch). On Hyprland,
  TideMail also brings its terminal window forward. An open composer or dialog
  stays intact; the message opens after you close it. Dismiss the notification
  to ignore it. It also closes by itself once its mail is read, deleted,
  archived, or moved.
- **Mail state stays in sync.** Read state, stars, archive, move, and delete use
  IMAP. Changes made in Gmail or another client return to TideMail on sync.
- **A few seconds to change your mind.** Press `Ctrl+Z` to stop a queued send or
  undo a pending delete, archive, or move.
- **An outbox you can trust.** Press `O` to inspect queued, sending, failed, and
  sent mail. Failed deliveries survive restarts and can be retried or edited.
- **Unsubscribe without hunting for a footer.** Press `Ctrl+U` while reading to
  use the message's unsubscribe header or labeled unsubscribe link.
- **Compose your way.** A ![NEW](https://img.shields.io/badge/NEW-DC143C?style=flat-square)
 larger, responsive composer (up to 110×48 cells) uses
  key-only pill hints, with Send highlighted in the theme's success color. The standard editor supports text selection, the system
  clipboard, undo and redo, word movement, and Find/Replace (`Ctrl+F`, then
  `Ctrl+R` for replacement controls). An advanced regex toggle is available via
  **Settings → Editor → Advanced regex search**, off by default. You can switch on Vim motions
  and commands instead. Optional AI tools can summarize mail, proofread a
  draft, and build local filters from plain English. An optional offline spell
  check (**Settings → Editor**, off by default, in English, Español or Français) underlines
  misspelled words and steps through fixes with `F7`, with no AI provider needed.
  `F6` opens canned replies (six built-ins, plus any `.md` or `.txt` files in
  `~/.config/tidemail/templates`) with the recipient's name filled in; see
  [Templates](docs/guide.md#templates).
  `F4` previews the draft's HTML in your browser before you send
  (see [Previewing a draft](docs/guide.md#previewing-a-draft-in-the-browser)).
- **See the pictures, not just the alt text.**   On Ghostty, Kitty, and Rio, images in HTML mail render inline in the reading
  pane, sized to fit and loaded in the background so browsing stays quick.
  Remote images wait until
  you press `i`. Receipts keep their columns and newsletter cards stay
  together.
- **Readable by design, in every theme.** Text, selection highlights, and the
  focused-pane border are all checked against WCAG-style contrast minimums
  (4.5:1 for text, 3:1+ for large text and UI elements like borders) across
  every built-in theme, enforced by automated tests.
- **Match your desktop.** On [Omarchy](https://omarchy.org), the `match-omarchy`
  theme follows your current desktop theme — contrast-corrected to the same
  bar as the built-ins — and repaints live when you switch it. Elsewhere,
  `match-system` switches between your chosen light and dark themes when you
  flip GNOME's (or any portal-backed desktop's) dark style.
- **Omarchy Mono.** Three gray-only themes — `omarchy-noir`, `omarchy-graphite`
  and `omarchy-paper` — with one inverse selection bar, glyph-and-weight alerts
  instead of green/yellow/red, and a tonal default for every tag. A tag color you set is
  kept, and drawn as the gray of the same lightness. See [Omarchy Mono](docs/themes.md#omarchy-mono).
- **[Experimental plugins](docs/plugins.md).**  Install trusted plugins such as TideMail Smart (JEV) to classify mail with
  local annotations, Needs You signals, and optional TypeSafe/Jev analysis.
- **PGP, through a plugin.**  Install the `pgp` plugin from **Settings → Plugins → `b`** (it uses your own GnuPG) to read encrypted
  and signed mail (`D`) and to sign (`Alt+S`) and encrypt (`Alt+E`) what you send.
  Nothing is sent if encryption fails, and every recipient needs a public key in
  your keyring (`gpg --locate-keys ADDRESS`). See
  [PGP encryption and signing](docs/guide.md#pgp-encryption-and-signing).
- **Script it, or hand it to an agent.** ![NEW](https://img.shields.io/badge/NEW-DC143C?style=flat-square)
  The `tidemail` CLI shares the client's accounts and queue: list, search, and
  read cached mail, and draft or send with JSON output for scripts, or run
  `tidemail cli` for a guided compose wizard with attachment browsing, review,
  and undo. Portable skills for Codex, Claude, Pi, and Hermes let an agent send
  mail within capabilities and approval you configure. See the
  [CLI reference](docs/cli.md). Export a chosen message's attachments with
  `tidemail messages attachments cache:ID --out DIR --agent --json`; the separate
  `attachments.read` capability is denied by default.
- **Prefer the mouse?**   Turn on **Settings → General → Mouse support** (off by default, so your
  terminal's native text selection keeps working). Then click rows and panes,
  double-click a message to open it, use the scroll wheel over any pane, and
  right-click a folder, account, or message for a menu of just its actions.
  In the reading pane, drag to select text and press **Ctrl+C** to copy it with
  displayed line breaks. This works with Focus Line enabled or disabled. Drag
  above or below the reader to autoscroll; release retains the highlight and
  another click clears it. In dialogs, including Compose, click footer hints to run their keys,
  click list rows to select them (click again to choose), scroll lists with the
  wheel, and click fields in Settings, Accounts, Contacts, and Compose. Action
  hints on the bottom status bar are clickable too.
- **Optional support, kept out of your way.** Open **Settings → Support** to
  visit or copy Tidemail's GitHub Sponsors link, or give the repository a free
  star if you are not able to sponsor; **About** and **Support** are small
  animated scenes. No donation prompts appear during normal email use.

## Install

Linux and macOS builds are available for Intel and ARM.

| Platform | Command |
|---|---|
| Arch Linux (AUR) | `yay -S tidemail-bin` |
| openSUSE Tumbleweed | `sudo zypper install tidemail` |
| Homebrew (Linux and macOS) | `brew install tidemail` |
| Nix | `nix run github:allisonhere/tidemail` |
| FreeBSD | `pkg install tidemail` |
| Everywhere else | Run the install command below |

On Linux or macOS (amd64 or arm64), run:

```sh
curl -fsSL https://github.com/allisonhere/tidemail/releases/download/v1.16.0/install.sh | sh
```

The `v1.16.0` in the link is the version of the installer: it always installs the
latest TideMail release. It writes to `~/.local/bin` and adds a launcher entry
and a man page. Running it this way trusts GitHub; the
[installation guide](docs/guide.md#install-a-release) shows how to check the
script first. Windows builds are experimental: download them from the
[latest release](https://github.com/allisonhere/tidemail/releases/latest).
Updating, the Nix flake, Windows notes, and building from source are in the
[installation guide](docs/guide.md#installation).

## Get started

Run `tidemail`, press `M`, and add an account. Gmail, Outlook, Yahoo, and
iCloud have their server settings built in. For any other server, choose
**Custom**: TideMail looks up the settings from your address.

- **Gmail, Yahoo, iCloud:** use an app password.
- **Outlook.com and Microsoft 365:** sign in with OAuth, no setup needed
  ([how](docs/guide.md#outlook-oauth-sign-in)).
- **On-premises Exchange:** use **Custom**
  ([details](docs/guide.md#on-premises-exchange-server)). Shared mailboxes
  and separate SMTP logins are covered under
  [Configuration files](docs/guide.md#configuration-files).

Then: `j`/`k` to move, `Tab` to cross panes, `c` to compose, `r` to reply, and
`?` for searchable shortcuts. Press `g` in Help to read and search the
[guides](https://mylivelab.com/tide/tidemail/help/) offline. See also
[Keyboard shortcuts](docs/guide.md#keyboard-shortcuts).

## Scripting and AI agents

The `tidemail` command uses the same accounts, cache, and outbox as the app,
so scripts never need your IMAP or SMTP passwords. Add `--json` for
machine-readable output with [stable exit codes](docs/cli.md#json-and-exit-codes):

```bash
tidemail messages list --unread --json          # cached mail, no network needed
tidemail messages search 'from:billing' --json
tidemail messages thread cache:123 --json
tidemail messages attachments cache:123 --out ~/invoices --json
tidemail draft create --to me@example.com --subject "Draft" --body-file note.md
tidemail send --to me@example.com --subject "Hello" --body "Hello" --yes
tidemail outbox process --json                  # deliver queued mail, e.g. from cron
Maintainers and source-build developers: see [Google OAuth registration and
release setup](docs/google-oauth.md) for the approval and release checklist.

### Outlook

Provider **Outlook** covers **Outlook.com, Hotmail, and Microsoft 365 / Exchange
Online**. Microsoft dropped basic auth for these, so the account signs in with
OAuth — but it needs no setup: TideMail uses Thunderbird's shared public client.
Add the account, keep the **Auth** row on *OAuth*, press `Ctrl+O`, open the
copied URL, approve, and paste the `https://localhost/?code=…` URL the browser
lands on into the **Code** field. Set `TIDEMAIL_MS_CLIENT_ID` to your own Azure
app to get the device-code flow instead. M365 work/school mailboxes need IMAP
enabled by an admin (`Set-CASMailbox -ImapEnabled $true`).

### On-premises Exchange Server

A self-hosted Exchange server (2016/2019/SE) is **not** the Outlook provider — it
does not use Microsoft's cloud sign-in. Use the **Custom** provider with your
server's IMAP/SMTP hostname and your normal username and password; on-prem
Exchange still accepts basic auth over TLS. TideMail cannot connect to an on-prem
server that has disabled basic auth and requires NTLM or Kerberos (GSSAPI).

### Shared mailboxes (delegated access)

A Microsoft 365 shared mailbox you access by delegation (no login of its own)
can accept its own address for IMAP while requiring your own account's login
for SMTP. Set **SMTP User** in the account form (or `smtp_user` in
`config.toml`) to your login; it overrides `user` for SMTP only, so IMAP keeps
using the shared address. Leave it blank for ordinary accounts — it falls back
to `user`.

A provider that issues a separate password for sending (for example one app
password per protocol) works the same way: set **SMTP Password** under
Advanced (or `smtp_password`) and it is used for SMTP only. Blank reuses the
account password. It is kept in the system keychain like the account password.

```toml
theme = "lavender-fields-forever"
# With theme = "match-system", follow the desktop light/dark setting using:
# theme_light = "catppuccin-latte"
# theme_dark = "catppuccin-mocha"
# The account new messages are sent from, and the one focused at startup.
# Holds an account id, so renaming or reordering never moves it. Omit it and
# TideMail uses the first account below. Set it with Space in Accounts.
default_account = "8f43c9e644384bd5a25a27ff0d9c2701"

[display]
send_delay_seconds = 5
send_max_attempts = 3  # total attempts; 1 disables automatic retries
compose_vim = true
compose_word_wrap = true  # wrap compose text between words (default); false wraps at the edge
reply_focus_body = false  # true: Reply and Reply All start in the message body instead of the header
sync_drafts = true  # upload drafts to the account's Drafts folder (default); false keeps them on this computer
compose_preview_server = false  # F4 preview: true serves a live page from a local port (127.0.0.1) instead of a static file
images = "auto"  # "auto" (inline + blocked remote), or "off" (text placeholders)
conversation_newest_parent = false  # true: a grouped conversation's parent is its newest message (children newest to oldest) instead of its oldest

[[account]]
id = "8f43c9e644384bd5a25a27ff0d9c2701" # generated by TideMail; do not copy or edit
name = "Personal"
imap_host = "imap.example.com"
imap_port = 993
imap_tls = true
smtp_host = "smtp.example.com"
smtp_port = 587
smtp_tls = true
user = "mira@example.com"
from = "Mira Chen <mira@example.com>"  # optional, but a name alone is not an address
aliases = "Work <mira@work.example>, mira@another.example" # additional From addresses
signature = """
Mira
Sent with TideMail"""
sync_minutes = 0  # push via IMAP IDLE; N polls every N min, -1 is manual only

[[account.identity]]  # optional: another From with its own signatures
from = "Mira Chen <mira@studio.example>"
signature = """
Mira
Studio"""             # blank uses the account's signature
```

`send` saves a draft unless you pass `--yes`, which queues the message with
your usual send delay. Markdown bodies and attachments work too.

**For AI agents**, `tidemail install-skill` installs a skill for Codex, Claude,
Pi, or Hermes. Reading, drafting, sending, and exporting attachments are
[separate permissions](docs/cli.md#agent-permissions-and-approval) that you
grant, and sending needs your approval. Set `TIDEMAIL_AGENT=1` in an agent's
session to enforce those checks on every command.

**By hand**, `tidemail cli` opens a menu of commands, and `tidemail send` walks
you through a message with an attachment browser, a review step, and undo
([how](docs/cli.md#interactive-command-menu-and-composer)).

The full reference is in [docs/cli.md](docs/cli.md).

## Documentation

- [User guide](docs/guide.md): setup, every feature, settings, and `config.toml`
- [CLI reference](docs/cli.md): scripting and AI agents
- [Themes](docs/themes.md): the built-in themes and how to make your own
- [Plugins](docs/plugins.md): installing and writing plugins
- [Changelog](CHANGELOG.md)

Found a bug? [Report it](https://github.com/allisonhere/tidemail/issues/new/choose).
Feature ideas go to
[Discussions → Ideas](https://github.com/allisonhere/tidemail/discussions/categories/ideas).

An Android app is in beta:
[apply to join](https://mylivelab.com/tide/tidemail-android/beta/login.php#apply).

## Build it

```bash
git clone https://github.com/allisonhere/tidemail
cd tidemail
go build -o tidemail .
go test ./...
```

TideMail is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea)
and [Lipgloss](https://github.com/charmbracelet/lipgloss). Two of its parts are
standalone Go libraries: [ripple](https://github.com/allisonhere/ripple), the
compose editor, and [tideui](https://github.com/allisonhere/tideui), the
multi-pane TUI toolkit.

## Support TideMail

TideMail is free and MIT licensed, built and maintained by one person. If it
saves you time:

- **[Sponsor on GitHub](https://github.com/sponsors/allisonhere)**, one time or
  monthly.
- **Star the repo** and tell a friend who still lives in a terminal.
- **Report bugs and share ideas** in
  [issues](https://github.com/allisonhere/tidemail/issues) or
  [discussions](https://github.com/allisonhere/tidemail/discussions).
