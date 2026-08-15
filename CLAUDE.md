# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

ptncli — a Go CLI application. Licensed under Apache 2.0.

## Language & Build

- **Language**: Go 1.22+
- **Module**: `github.com/jmlero/ptncli`
- **Build**: `make build` (produces `bin/ptn`)
- **Run tests**: `make test`
- **Run a single test**: `go test ./internal/... -run TestName`
- **Lint**: `make lint` (requires golangci-lint)
- **Format**: `make fmt` (goimports + gofumpt)
- **Full CI gate**: `make ci` (fmt + lint + test)
- **Install dev tools**: `make tools`
- **Commit style**: Conventional Commits (`feat(calendar): ...`, `fix(auth): ...`)

## Git Conventions

Do not add `Co-Authored-By` trailers to commit messages.



 # ptncli — Proton Suite in your terminal

> Unofficial CLI for Proton Mail & Calendar. Designed for automation, scripting, and AI agents.

⚠️ **This project is not endorsed or supported by Proton AG.** It relies on Proton's internal API via community-maintained Go libraries.

---

## Table of Contents

- [Vision](#vision)
- [Architecture Overview](#architecture-overview)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Dependencies & Key Libraries](#dependencies--key-libraries)
- [Authentication](#authentication)
- [Calendar Module (Primary)](#calendar-module-primary)
- [Mail Module (Secondary)](#mail-module-secondary)
- [Encryption Model](#encryption-model)
- [CLI Design](#cli-design)
- [Output Formats](#output-formats)
- [Configuration & Secrets](#configuration--secrets)
- [Agent & Automation Support](#agent--automation-support)
- [Build & Distribution](#build--distribution)
- [Development Workflow](#development-workflow)
- [Phased Roadmap](#phased-roadmap)
- [Known Risks & Mitigations](#known-risks--mitigations)
- [Reference Projects](#reference-projects)
- [API Endpoints Reference](#api-endpoints-reference)

---

## Vision

`ptncli` brings Proton Calendar and Mail to the terminal. It is modeled after [gogcli](https://github.com/steipete/gogcli) (Google Suite CLI) but adapted for Proton's encrypted, privacy-first architecture.

**Primary target:** Calendar (list events, create events, check availability).
**Secondary target:** Mail (search, read, send).

**Design goals:**

- Single static binary (Go), cross-platform (Linux, macOS, Windows)
- JSON-first output for scripting and AI agent consumption
- Human-friendly table output for interactive use
- Secure credential storage (OS keyring with encrypted file fallback)
- Authenticate once, use indefinitely (session/refresh tokens)
- Agent-friendly: `--json`, `--plain`, `--enable-commands` allowlist
- Follows Proton's zero-access encryption model — decryption happens locally

---

## Architecture Overview

```
+----------------+          +---------+       Proton       +---------+
|                |  CLI     |         |   Internal API     |         |
|  User / Agent  <--------->  ptncli  <------------------->  Proton  |
|                |          |         |   (REST + SRP)     |  Servers|
+----------------+          +---------+                    +---------+
                                |
                          +-----+------+
                          |            |
                     go-proton-api  gopenpgp
                     (API client)  (crypto)
```

`ptncli` does NOT run a server (unlike hydroxide/ferroxide). It is a direct CLI that makes API calls, decrypts responses locally, and outputs results to stdout.

---

## Tech Stack

| Component | Choice | Rationale |
|---|---|---|
| Language | **Go 1.22+** | Same as go-proton-api, single binary, cross-platform |
| CLI framework | **cobra** | Industry standard (used by kubectl, gh, docker) |
| API client | **go-proton-api** | Proton's official Go library for their internal API |
| Crypto | **gopenpgp** (via go-proton-api) | Proton's PGP library, handles all encryption/decryption |
| Keyring | **github.com/99designs/keyring** | OS keyring abstraction (macOS Keychain, Linux Secret Service, Windows Credential Manager) + encrypted file fallback |
| Output | **text/tabwriter** + **encoding/json** | Table and JSON output |
| Config | **JSON5** (or plain JSON) | Config file for defaults, aliases |
| Release | **goreleaser** | Cross-platform builds, Homebrew tap, checksums |
| Linting | **golangci-lint** | Code quality |

---

## Project Structure

```
ptncli/
├── cmd/
│   └── ptn/
│       └── main.go                 # Entrypoint
├── internal/
│   ├── cmd/                        # Cobra command definitions
│   │   ├── root.go                 # Root command, global flags
│   │   ├── auth.go                 # auth login, auth logout, auth status, auth list
│   │   ├── calendar.go             # calendar events, calendar get, calendar create, ...
│   │   ├── calendar_create.go      # calendar create (complex, separate file)
│   │   ├── mail.go                 # mail search, mail get, mail send, ...
│   │   ├── config.go               # config get/set/list
│   │   └── version.go              # version command
│   ├── api/                        # Proton API wrapper layer
│   │   ├── client.go               # Session manager, wraps go-proton-api Client
│   │   ├── calendar.go             # Calendar-specific API operations
│   │   ├── calendar_crypto.go      # Calendar encryption/decryption helpers
│   │   ├── mail.go                 # Mail-specific API operations
│   │   └── mail_crypto.go          # Mail encryption/decryption helpers
│   ├── auth/                       # Authentication & session management
│   │   ├── session.go              # SRP login flow, 2FA, session persistence
│   │   ├── keyring.go              # OS keyring / encrypted file backend
│   │   └── keys.go                 # User key unlocking, address keyrings
│   ├── config/                     # Configuration management
│   │   ├── config.go               # Read/write config file
│   │   └── paths.go                # XDG / platform config paths
│   ├── output/                     # Output formatting
│   │   ├── table.go                # Human-readable table output
│   │   ├── json.go                 # JSON output
│   │   └── plain.go                # TSV/plain output for piping
│   └── util/                       # Shared utilities
│       ├── time.go                 # Timezone helpers, date parsing
│       └── errors.go               # Error formatting
├── docs/
│   ├── auth.md                     # Detailed auth documentation
│   ├── calendar-encryption.md      # How calendar encryption works
│   └── mail-encryption.md          # How mail encryption works
├── scripts/
│   └── live-test.sh                # Live API smoke tests
├── AGENTS.md                       # Instructions for AI coding agents
├── CHANGELOG.md
├── LICENSE                         # MIT
├── Makefile
├── go.mod
├── go.sum
├── .goreleaser.yaml
├── .golangci.yml
└── README.md
```

---

## Dependencies & Key Libraries

### Core: go-proton-api

**Repository:** https://github.com/ProtonMail/go-proton-api
**Maintained by:** Proton AG (official)
**License:** MIT

This is the foundation. It provides:

- SRP authentication (`Manager.NewClientWithLogin`)
- Session management and token refresh (`Client.AddAuthHandler`)
- Event streaming (`Client.NewEventStream`)
- Calendar API: `GetCalendars`, `GetCalendarEvents`, `GetCalendarEvent`, `GetAllCalendarEvents`, `CountCalendarEvents`, `GetCalendarKeys`, `GetCalendarPassphrase`, `GetCalendarMembers`
- Calendar crypto: `CalendarEventPart.Decode`, `CalendarKey.Unlock`, `CalendarPassphrase.Decrypt`
- Mail API: `GetMessage`, `GetMessageMetadata`, `CreateDraft`, `SendDraft`, `GetAttachment`, `LabelMessages`, `UnlabelMessages`, `MarkMessagesRead`, `ImportMessages`
- Contact API: `GetContacts`, `GetContact`, `CreateContacts`, `UpdateContact`
- Labels: `GetLabels`, `CreateLabel`, `UpdateLabel`, `DeleteLabel`
- User/Address: `GetUser`, `GetAddresses`, `Unlock` (key derivation)

**Important limitation:** `go-proton-api` v0.4.0 exposes calendar **read** operations but does NOT expose `CreateCalendarEvent` or `UpdateCalendarEvent`. These must be implemented by:

1. Studying the Proton Calendar web client source (https://github.com/ProtonMail/proton-calendar)
2. Studying ferroxide's CalDAV implementation (https://github.com/acheong08/ferroxide/tree/main/caldav)
3. Reverse-engineering the `POST /calendar/v1/{calendarID}/events` endpoint
4. Or, contributing the missing methods upstream to `go-proton-api`

### Crypto: gopenpgp

Comes transitively through `go-proton-api`. Used for:

- PGP key unlocking
- Message/event encryption and decryption
- Signature verification

### Reference implementations

| Project | What it proves | Language |
|---|---|---|
| [ferroxide](https://github.com/acheong08/ferroxide) | CalDAV read+write, CardDAV, IMAP, SMTP all work against Proton API | Go |
| [hydroxide](https://github.com/emersion/hydroxide) | IMAP, SMTP, CardDAV — long-running, stable | Go |
| [protonmail-api-client](https://pypi.org/project/protonmail-api-client/) | Mail read/send from Python | Python |
| [proton-calendar (web)](https://github.com/ProtonMail/proton-calendar) | Full calendar CRUD in React — shows all API payloads | TypeScript |

---

## Authentication

### Flow

Proton uses **SRP (Secure Remote Password)** authentication — not OAuth. The flow is:

```
1. User provides username + password
2. Client requests AuthInfo (salt, modulus, server ephemeral)
3. Client computes SRP proof locally (password never leaves the machine)
4. Server verifies SRP proof, returns session tokens (UID + AccessToken + RefreshToken)
5. If 2FA is enabled: client sends TOTP code via Auth2FA
6. Client stores refresh token securely in keyring
7. Subsequent runs: use RefreshToken to get new AccessToken (no password needed)
```

### Key derivation (required for decryption)

After authentication, to read encrypted data:

```
1. Get user info: client.GetUser(ctx)
2. Get addresses: client.GetAddresses(ctx)
3. Get key salts: client.GetSalts(ctx)
4. Derive salted key passphrase from password + salt
5. Unlock user/address keyrings: proton.Unlock(user, addresses, saltedKeyPass)
   → Returns: userKeyRing, map[addressID]*crypto.KeyRing
```

The address keyrings are needed to decrypt calendar events and mail messages.

### CLI commands

```bash
# Initial login (interactive — prompts for password + optional 2FA)
ptn auth login user@proton.me

# Login with password from stdin (for scripts)
echo "password" | ptn auth login user@proton.me --stdin

# Check authentication status
ptn auth status

# List stored accounts
ptn auth list

# Remove stored account
ptn auth remove user@proton.me

# Show/set keyring backend
ptn auth keyring              # show current
ptn auth keyring file         # use encrypted file
ptn auth keyring auto         # auto-detect best backend
```

### Session storage

**Stored in keyring:**
- Refresh token (per account)
- Salted key passphrase (derived from password + salt, needed for decryption)

**Stored in config file:**
- Account email(s)
- Default account
- Keyring backend preference
- Account aliases

**NOT stored anywhere:**
- Password (only used during login to derive SRP proof and salted key passphrase)

### Keyring backends

| Backend | Platform | Notes |
|---|---|---|
| `auto` (default) | All | Picks best available |
| `keychain` | macOS | macOS Keychain Access |
| `secret-service` | Linux | GNOME Keyring, KWallet |
| `wincred` | Windows | Windows Credential Manager |
| `file` | All | Encrypted on-disk fallback, requires password |

For headless/CI: use `file` backend with `PTN_KEYRING_PASSWORD` env var.

---

## Calendar Module (Primary)

### Encryption model

Proton Calendar uses a layered encryption scheme:

```
User Password
    → SRP auth
    → Salted key passphrase
    → Unlocks address keyring (per email address)
    → Decrypts calendar member passphrase (CalendarPassphrase.Decrypt)
    → Unlocks calendar keyring (CalendarKeys.Unlock)
    → Decrypts individual event parts (CalendarEventPart.Decode)
```

Each calendar event consists of encrypted **parts** (CalendarEventPart):

| Part type | Encrypted with | Contains |
|---|---|---|
| `SharedEncrypted` (type 1) | Calendar keyring | Summary, location, description, DTSTART, DTEND, RRULE |
| `SharedSigned` (type 2) | Address keyring (signature) | Same data, signed but not encrypted |
| `CalendarEncrypted` (type 3) | Calendar keyring | Calendar-specific metadata |
| `PersonalSigned` (type 0) | Address keyring | Notifications, alarms (personal to each attendee) |

The decrypted part data is **iCalendar (RFC 5545)** format — standard VEVENT components.

### Read operations (fully supported by go-proton-api)

```go
// List calendars
calendars, err := client.GetCalendars(ctx)

// Get calendar events (paginated, with time range filter)
filter := url.Values{}
filter.Set("Start", strconv.FormatInt(startUnix, 10))
filter.Set("End", strconv.FormatInt(endUnix, 10))
events, err := client.GetCalendarEvents(ctx, calendarID, page, pageSize, filter)

// Get single event
event, err := client.GetCalendarEvent(ctx, calendarID, eventID)

// Get all events (auto-paginated)
allEvents, err := client.GetAllCalendarEvents(ctx, calendarID, filter)

// Decrypt an event
calKeys, _ := client.GetCalendarKeys(ctx, calendarID)
calPassphrase, _ := client.GetCalendarPassphrase(ctx, calendarID)
members, _ := client.GetCalendarMembers(ctx, calendarID)

// Find our member, decrypt passphrase
kp, _ := calPassphrase.Decrypt(memberID, addrKeyRing)

// Unlock calendar keyring
calKR, _ := calKeys.Unlock(kp)

// Decode each event part
for _, part := range event.SharedEvents {
    err := part.Decode(calKR, addrKeyRing, kp)
    // part.Data now contains decrypted iCalendar text
}
```

### Write operations (must be implemented)

**Creating an event** requires:

1. Build iCalendar VEVENT component
2. Split into shared/personal/calendar parts
3. Encrypt each part with the appropriate keyring
4. Sign with address keyring
5. POST to `/calendar/v1/{calendarID}/events`

**Reference for the write path:**

- **ferroxide** `caldav/` package — implements CalDAV PUT which creates/updates events
- **Proton Calendar web client** — React app, API calls visible in source
- The API endpoint follows the pattern: `POST /calendar/v1/{calendarID}/events` with a JSON body containing encrypted event parts

**Estimated payload structure** (reverse-engineered from web client):

```json
{
  "Type": 0,
  "Permissions": 1,
  "IsOrganizer": 1,
  "SharedEventContent": [
    {
      "Type": 1,
      "Data": "<PGP encrypted iCalendar>",
      "Signature": "<PGP signature>"
    },
    {
      "Type": 2,
      "Data": "<cleartext signed iCalendar>",
      "Signature": "<PGP signature>"
    }
  ],
  "CalendarEventContent": [
    {
      "Type": 3,
      "Data": "<PGP encrypted metadata>",
      "Signature": "<PGP signature>"
    }
  ],
  "PersonalEventContent": {
    "Type": 0,
    "Data": "<signed personal part (notifications)>",
    "Signature": "<PGP signature>"
  },
  "Attendees": []
}
```

### CLI commands

```bash
# ── List & Read ──

# List calendars
ptn calendar list
ptn calendar list --json

# List events (today by default)
ptn calendar events --today
ptn calendar events --tomorrow
ptn calendar events --week
ptn calendar events --days 7
ptn calendar events --from 2025-03-01 --to 2025-03-31

# List events from a specific calendar
ptn calendar events --calendar <calendarID>
ptn calendar events --all                          # all calendars

# Get a single event
ptn calendar get <calendarID> <eventID>
ptn calendar get <calendarID> <eventID> --json

# Search events (local filter on decrypted summary/description)
ptn calendar search "standup" --days 30

# ── Create & Modify (Phase 2) ──

# Create an event
ptn calendar create <calendarID> \
  --summary "Team Standup" \
  --from 2025-03-15T10:00:00+01:00 \
  --to 2025-03-15T10:30:00+01:00 \
  --location "Zoom" \
  --description "Daily sync"

# Create all-day event
ptn calendar create <calendarID> \
  --summary "Day Off" \
  --from 2025-03-20 \
  --to 2025-03-21 \
  --all-day

# Update an event
ptn calendar update <calendarID> <eventID> \
  --summary "Updated Meeting Title" \
  --from 2025-03-15T11:00:00+01:00 \
  --to 2025-03-15T12:00:00+01:00

# Delete an event
ptn calendar delete <calendarID> <eventID>
ptn calendar delete <calendarID> <eventID> --force  # skip confirmation
```

---

## Mail Module (Secondary)

### Encryption model

```
User Password → Salted key passphrase → Unlocks address keyring → Decrypts messages
```

Each message body is PGP-encrypted with the recipient's address key. Metadata (subject, sender, date) is stored server-side in cleartext (or encrypted depending on the field).

### CLI commands

```bash
# Search messages
ptn mail search "newer_than:7d"
ptn mail search "from:alice@example.com" --max 20

# Read a message
ptn mail get <messageID>
ptn mail get <messageID> --json

# List labels/folders
ptn mail labels list

# Send a message
ptn mail send \
  --to alice@example.com \
  --subject "Hello" \
  --body "Plain text body"

ptn mail send \
  --to alice@example.com \
  --subject "Hello" \
  --body-file ./message.txt

# Read from stdin
echo "Hello world" | ptn mail send \
  --to alice@example.com \
  --subject "Hello" \
  --body-file -

# Modify labels
ptn mail label <messageID> --add STARRED --remove INBOX

# Mark read/unread
ptn mail read <messageID>
ptn mail unread <messageID>
```

---

## Encryption Model

### Summary of crypto operations ptncli must perform

| Operation | Keys involved | Library support |
|---|---|---|
| Login (SRP) | Password → SRP proof | `go-proton-api` Manager.NewClientWithLogin ✅ |
| Unlock user keys | Salted passphrase → user keyring | `proton.Unlock()` ✅ |
| Decrypt calendar event | Calendar KR + Address KR | `CalendarEventPart.Decode()` ✅ |
| Encrypt calendar event | Calendar KR + Address KR | Must implement (study ferroxide) ⚠️ |
| Decrypt mail message | Address KR | `go-proton-api` message decryption ✅ |
| Encrypt mail (send) | Recipient public keys | `go-proton-api` CreateDraft + SendDraft ✅ |

### What you DON'T need to implement

- SRP protocol — handled by `go-proton-api`
- PGP key generation — keys already exist on Proton's servers
- PGP encryption/decryption primitives — handled by `gopenpgp`
- Key exchange — Proton's API provides public keys for recipients

### What you DO need to implement

- **Calendar event encryption for writes:** encrypt iCalendar parts with calendar keyring, sign with address keyring
- **Correct part splitting:** separate shared, calendar, and personal parts per Proton's schema
- **Session persistence:** store refresh token + salted key passphrase in keyring

---

## CLI Design

### Command hierarchy

Following gogcli's pattern of `<tool> <service> <action>`:

```
ptn
├── auth
│   ├── login <email>
│   ├── logout <email>
│   ├── status
│   ├── list
│   ├── remove <email>
│   └── keyring [backend]
├── calendar
│   ├── list                         # list calendars
│   ├── events [calendarID]          # list events
│   ├── get <calendarID> <eventID>   # get single event
│   ├── search <query>               # search events
│   ├── create <calendarID>          # create event (Phase 2)
│   ├── update <calendarID> <eventID># update event (Phase 2)
│   └── delete <calendarID> <eventID># delete event (Phase 2)
├── mail
│   ├── search <query>
│   ├── get <messageID>
│   ├── send
│   ├── labels list
│   ├── label <messageID>
│   ├── read <messageID>
│   └── unread <messageID>
├── config
│   ├── path
│   ├── list
│   ├── get <key>
│   └── set <key> <value>
└── version
```

### Global flags

```
--account <email|alias>    Account to use (overrides PTN_ACCOUNT)
--json                     JSON output to stdout
--plain                    TSV output to stdout (for piping)
--force                    Skip confirmations
--no-input                 Never prompt (fail instead)
--verbose                  Enable debug logging
--enable-commands <csv>    Allowlist top-level commands (agent sandboxing)
--help                     Show help
--version                  Show version
```

### Environment variables

```
PTN_ACCOUNT              Default account email or alias
PTN_JSON                 Default JSON output (1/true)
PTN_PLAIN                Default plain output (1/true)
PTN_TIMEZONE             Default timezone for calendar output (IANA, UTC, local)
PTN_ENABLE_COMMANDS      Comma-separated command allowlist
PTN_KEYRING_BACKEND      Keyring backend override (auto|keychain|file|secret-service|wincred)
PTN_KEYRING_PASSWORD     Password for file-based keyring (CI/headless)
PTN_COLOR                Color mode: auto, always, never
```

---

## Output Formats

### Human (default)

```
$ ptn calendar events --today
CALENDAR    START              END                SUMMARY
Personal    2025-03-15 10:00   2025-03-15 10:30   Team Standup
Work        2025-03-15 14:00   2025-03-15 15:00   Sprint Planning
```

### JSON (`--json`)

```json
{
  "events": [
    {
      "id": "abc123",
      "calendarId": "cal_456",
      "summary": "Team Standup",
      "start": "2025-03-15T10:00:00+01:00",
      "end": "2025-03-15T10:30:00+01:00",
      "startDayOfWeek": "Saturday",
      "location": "Zoom",
      "description": "",
      "allDay": false,
      "recurrence": null,
      "attendees": []
    }
  ]
}
```

### Plain (`--plain`)

TSV output, no colors, stable for piping:

```
abc123	cal_456	Personal	2025-03-15T10:00:00+01:00	2025-03-15T10:30:00+01:00	Team Standup
def789	cal_456	Work	2025-03-15T14:00:00+01:00	2025-03-15T15:00:00+01:00	Sprint Planning
```

### Rules

- **stdout** = data only (tables, JSON, TSV)
- **stderr** = hints, progress, errors
- Colors only in human mode on TTY; auto-disabled for `--json` and `--plain`

---

## Configuration & Secrets

### Config file location

| Platform | Path |
|---|---|
| macOS | `~/Library/Application Support/ptncli/config.json` |
| Linux | `~/.config/ptncli/config.json` (or `$XDG_CONFIG_HOME/ptncli/config.json`) |
| Windows | `%AppData%\ptncli\config.json` |

### Config file format

```json5
{
  // Keyring backend: auto, keychain, file, secret-service, wincred
  keyring_backend: "auto",

  // Default timezone for calendar output
  default_timezone: "Europe/Vienna",

  // Default account
  default_account: "user@proton.me",

  // Account aliases
  account_aliases: {
    "me": "user@proton.me",
    "work": "work@protonmail.com"
  }
}
```

### What goes in keyring vs config

| Data | Storage | Why |
|---|---|---|
| Refresh token | Keyring | Sensitive credential |
| Salted key passphrase | Keyring | Needed for decryption, derived from password |
| Account email | Config | Not sensitive |
| Aliases, preferences | Config | Not sensitive |

---

## Agent & Automation Support

### Command allowlisting

```bash
# Only allow calendar commands for an agent
ptn --enable-commands calendar calendar events --today

# Via environment
export PTN_ENABLE_COMMANDS=calendar
ptn calendar events --today
ptn mail search "test"  # → error: command "mail" not allowed
```

### Non-interactive mode

```bash
ptn --no-input --json calendar events --today
# Never prompts, outputs JSON, fails on any required input
```

### Piping and scripting

```bash
# Get today's event IDs
ptn --json calendar events --today | jq -r '.events[].id'

# Search mail and process results
ptn --json mail search "from:alice" --max 5 | jq '.messages[].subject'
```

### AGENTS.md

The repo includes an `AGENTS.md` file for AI coding agents (Claude Code, Copilot, etc.) with:

- Project layout
- Build commands (`make build`, `make test`, `make lint`)
- Coding conventions
- Commit message format (Conventional Commits)

---

## Build & Distribution

### Makefile targets

```makefile
build           # Build bin/ptn
test            # Run tests
lint            # Run golangci-lint
fmt             # Format code (goimports + gofumpt)
ci              # Full local CI gate (fmt + lint + test)
tools           # Install pinned dev tools
install         # Install to $GOPATH/bin
```

### GoReleaser

`.goreleaser.yaml` for cross-platform releases:

- Linux (amd64, arm64)
- macOS (amd64, arm64)
- Windows (amd64)
- Homebrew tap formula
- Checksums + signature

### Installation methods

```bash
# From source
git clone https://github.com/<user>/ptncli.git
cd ptncli
make build
./bin/ptn --help

# Go install
go install github.com/<user>/ptncli/cmd/ptn@latest

# Homebrew (when tap is set up)
brew install <user>/tap/ptncli
```

---

## Development Workflow

### Prerequisites

- Go 1.22+
- A Proton account (free tier works for development)

### First run

```bash
git clone https://github.com/<user>/ptncli.git
cd ptncli
make tools       # install golangci-lint, gofumpt, goimports
make build       # build bin/ptn
./bin/ptn auth login you@proton.me
./bin/ptn calendar list
```

### Testing

```bash
make test                              # unit tests
PTN_LIVE=1 go test ./internal/...      # integration tests (requires auth)
scripts/live-test.sh --fast            # CLI smoke tests
```

### Code conventions

- Format: `goimports` (local prefix `github.com/<user>/ptncli`) + `gofumpt`
- Lint: `golangci-lint` with config in `.golangci.yml`
- Tests: `*_test.go` next to code, stdlib `testing` package
- Commits: Conventional Commits (`feat(calendar): add events list`, `fix(auth): handle 2FA timeout`)
- Output: stdout for data, stderr for everything else
- Errors: wrap with context, never panic

---

## Phased Roadmap

### Phase 1: Auth + Calendar Read (MVP)

**Goal:** `ptn auth login` + `ptn calendar events --today --json`

- [ ] Project scaffolding (Go module, cobra, Makefile, goreleaser)
- [ ] Auth: SRP login via go-proton-api
- [ ] Auth: 2FA (TOTP) support
- [ ] Auth: Keyring storage (refresh token + salted passphrase)
- [ ] Auth: Session refresh on subsequent runs
- [ ] Calendar: List calendars
- [ ] Calendar: List events with time range filter
- [ ] Calendar: Decrypt events (CalendarEventPart.Decode)
- [ ] Calendar: Parse decrypted iCalendar into structured output
- [ ] Calendar: Get single event
- [ ] Calendar: Search (local filter on decrypted text)
- [ ] Output: Human table, JSON, plain TSV
- [ ] Config: Config file, account aliases, timezone
- [ ] Shell completions (bash, zsh, fish)

### Phase 2: Calendar Write + Mail Read

**Goal:** `ptn calendar create` + `ptn mail search`

- [ ] Calendar: Create event (encrypt + POST)
- [ ] Calendar: Update event
- [ ] Calendar: Delete event
- [ ] Mail: Search messages
- [ ] Mail: Get/read single message (decrypt body)
- [ ] Mail: List labels/folders
- [ ] Mail: Modify labels on messages
- [ ] Mail: Mark read/unread

### Phase 3: Mail Send + Polish

**Goal:** Full mail send + agent-ready features

- [ ] Mail: Send (create draft + encrypt for recipients + send)
- [ ] Mail: Reply (with quoted original)
- [ ] Agent: `--enable-commands` allowlist
- [ ] Agent: `--no-input` mode
- [ ] Calendar: Recurring events (RRULE)
- [ ] Calendar: Attendees / invitations
- [ ] Multiple account support
- [ ] Homebrew tap
- [ ] CI/CD (GitHub Actions)
- [ ] README with examples

### Phase 4: Nice to Have

- [ ] Contacts: list, search, get
- [ ] Calendar: Free/busy check
- [ ] Calendar: Conflict detection
- [ ] Mail: Attachments (download/upload)
- [ ] Mail: Drafts management
- [ ] Event streaming (long-poll for changes)

---

## Known Risks & Mitigations

### 1. API breaking changes

**Risk:** Proton changes internal API endpoints or payloads.
**Mitigation:**

- `go-proton-api` is maintained by Proton — they update it when their API changes
- Proton Bridge, hydroxide, and ferroxide have survived years of API evolution
- Pin `go-proton-api` version, test before upgrading
- The internal API is stable because Proton's own web/mobile apps depend on it

### 2. Calendar write path not in go-proton-api

**Risk:** No official Go function for creating calendar events.
**Mitigation:**

- ferroxide implements CalDAV write (event creation) — study its code
- Proton Calendar web client is open source (React) — observe API calls
- The raw HTTP client in go-proton-api can be used to make custom API calls
- Contribute missing methods upstream if successful

### 3. PGP encryption complexity

**Risk:** Incorrect encryption makes events unreadable.
**Mitigation:**

- All crypto primitives are in gopenpgp (Proton's library)
- `CalendarEventPart.Decode` shows the exact decryption flow — encryption is the reverse
- Test by creating events and immediately reading them back
- ferroxide proves the full round-trip works

### 4. Rate limiting / CAPTCHA

**Risk:** Too many requests trigger anti-abuse measures.
**Mitigation:**

- Authenticate once, store session — daily usage won't trigger CAPTCHA
- Use refresh tokens (same pattern as Proton Bridge)
- Respect rate limits, add exponential backoff
- CAPTCHA only triggers during initial login from new IPs

### 5. Account lockout

**Risk:** Proton could flag automated access.
**Mitigation:**

- Same API calls as Proton Bridge and hydroxide — well-established pattern
- Don't impersonate the web client user-agent
- Use reasonable request rates
- Proton's EULA does not explicitly prohibit API access for personal use

---

## Reference Projects

| Project | URL | Relevance |
|---|---|---|
| gogcli | https://github.com/steipete/gogcli | Design model — CLI structure, output formats, auth flow, agent support |
| go-proton-api | https://github.com/ProtonMail/go-proton-api | Core library — API client, crypto, types |
| ferroxide | https://github.com/acheong08/ferroxide | CalDAV implementation — calendar read+write proof |
| hydroxide | https://github.com/emersion/hydroxide | IMAP/SMTP/CardDAV — long-running, stable |
| proton-calendar | https://github.com/ProtonMail/proton-calendar | Web client source — API call reference for calendar CRUD |
| protonmail-api-client | https://pypi.org/project/protonmail-api-client/ | Python mail API — alternative reference |
| protonmail-api docs | https://github.com/secure-mail-documentation-project/protonmail-api | Community API documentation (OpenAPI) |

---

## API Endpoints Reference

Based on `go-proton-api` source and ferroxide/hydroxide reverse-engineering:

### Authentication

```
POST   /auth/v4/info              # Get auth info (SRP params)
POST   /auth/v4                   # SRP login
POST   /auth/v4/2fa               # Submit 2FA TOTP code
POST   /auth/v4/refresh           # Refresh session tokens
DELETE /auth/v4                    # Logout
```

### Calendar

```
GET    /calendar/v1                                    # List calendars
GET    /calendar/v1/{calendarID}                       # Get calendar
GET    /calendar/v1/{calendarID}/events                # List events (paginated, filterable by Start/End)
GET    /calendar/v1/{calendarID}/events/{eventID}      # Get single event
POST   /calendar/v1/{calendarID}/events                # Create event ⚠️ (not in go-proton-api)
PUT    /calendar/v1/{calendarID}/events/{eventID}      # Update event ⚠️ (not in go-proton-api)
DELETE /calendar/v1/{calendarID}/events/{eventID}      # Delete event ⚠️ (not in go-proton-api)
GET    /calendar/v1/{calendarID}/keys                  # Get calendar keys
GET    /calendar/v1/{calendarID}/passphrase            # Get calendar passphrase
GET    /calendar/v1/{calendarID}/members               # Get calendar members
```

### Mail

```
GET    /mail/v4/messages                               # List/search messages
GET    /mail/v4/messages/{messageID}                   # Get message
POST   /mail/v4/messages                               # Create draft
PUT    /mail/v4/messages/{messageID}                   # Update draft
POST   /mail/v4/messages/{messageID}                   # Send draft
DELETE /mail/v4/messages                               # Delete messages
PUT    /mail/v4/messages/label                          # Add label
PUT    /mail/v4/messages/unlabel                        # Remove label
PUT    /mail/v4/messages/read                           # Mark read
PUT    /mail/v4/messages/unread                         # Mark unread
GET    /mail/v4/messages/{messageID}/attachments/{attID}# Get attachment
```

### User / Keys

```
GET    /core/v4/users                                  # Get user info
GET    /core/v4/addresses                              # Get addresses
GET    /core/v4/keys/salts                             # Get key salts
GET    /core/v4/keys                                   # Get public keys
```

### Labels

```
GET    /core/v4/labels?Type=1                          # List message labels
GET    /core/v4/labels?Type=2                          # List contact groups
GET    /core/v4/labels?Type=3                          # List message folders
POST   /core/v4/labels                                 # Create label
PUT    /core/v4/labels/{labelID}                       # Update label
DELETE /core/v4/labels/{labelID}                       # Delete label
```

### Events (streaming)

```
GET    /core/v4/events/latest                          # Get latest event ID
GET    /core/v4/events/{eventID}                       # Get events since ID
```

---

## License

MIT — see LICENSE file.

---

*This document was written on 2026-02-22 and reflects the state of go-proton-api, ferroxide, and the Proton ecosystem at that time. API endpoints may change since they are not an official public API.*
