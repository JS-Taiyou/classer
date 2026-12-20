# Classer

**Teacher scheduling for an institution with several campuses.**
A desktop app that keeps a teacher from being in two places at once: as you
enter a group's schedule, it checks it live against the classes the teacher
already has, against occupied classrooms and against their hourly cap.

[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Wails](https://img.shields.io/badge/Wails-v3-DF0000?logo=wails&logoColor=white)](https://v3.wails.io)
[![React](https://img.shields.io/badge/React-19-61DAFB?logo=react&logoColor=black)](https://react.dev)
[![TypeScript](https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&logoColor=white)](https://www.typescriptlang.org)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-4169E1?logo=postgresql&logoColor=white)](https://www.postgresql.org)
[![License](https://img.shields.io/badge/license-MIT-blue)](LICENSE)

[Español](README.md) · **English**

![Classer's weekly calendar, with the classes of a term colored by subject](docs/img/calendario.png)

> The interface is in Spanish. The domain uses Spanish names, one to one with
> the spec (`sede` is a campus, `ciclo` a term, `grupo` a group); the code keeps
> Spanish for the domain and English for technical identifiers.

## The problem

Opening the groups of a term means matching subjects, teachers, classrooms and
terms across several campuses. With dozens of groups, one misplaced class
leaves a teacher with two groups at the same hour, and the mistake usually
shows up after the schedule has been handed out.

Classer brings that catalog together in one place and warns about the clash
**as it happens**, naming the exact rule behind it. It also keeps the history:
groups belong to terms, and past terms are preserved.

## What it does

- **Catalog.** Campuses with their classrooms, teachers, subjects and terms,
  with create, edit, search and delete. A delete that would leave dangling
  references is blocked, and the app explains what is in the way.
- **Groups and schedules.** A group has a subject, a teacher, a term and a
  weekly schedule: weekdays, duration, breaks and classroom (or remote
  classes), day by day. Its name is suggested from the subject.
- **Live review.** While you type, Classer marks in red what blocks saving
  —a clash with another class of the teacher, a class outside their
  availability, going over the hourly cap— and in amber what only warns: an
  occupied classroom or two back-to-back classes on different campuses. The
  warning shows up next to the class that causes it.
- **Teacher availability.** Optional: which campuses, weekdays and hours a
  teacher can work, entered per campus on their profile. The same hours may be
  repeated on several campuses, but only the combinations the availability
  allows on that weekday and that campus are valid. Without it, the teacher can
  work on any campus at any hour.
- **Unresolved clashes.** Changing a term's dates is blocked if it makes
  classes overlap. If you know you will fix it later, you accept it and Classer
  keeps reminding you until you do.
- **Weekly calendar.** Monday to Sunday, colored by subject, teacher or campus,
  with filters by term, campus, subject and teacher. Clashing classes are
  painted in red, each next to the one it competes with.
- **Teacher profile.** Their hours per week, their campuses, their
  availability, their groups by term and their calendar.
- **Advanced search.** Combines campus, subject, teacher, term, weekday,
  classroom, modality, start time and weekly hours, and sends the results to
  the calendar.
- **Export to Excel.** A whole term —one sheet for teachers plus one per
  campus— or a teacher's schedule, choosing the terms.
- **Light or dark.** The theme is chosen in the header and Classer remembers
  it. By default it follows the system, and in the desktop app the window's
  title bar matches.
- **Local API.** Run in server mode, Classer offers a JSON API, open only to
  the machine itself, with which a script or an agent can do everything the
  interface does.

## Screenshots

| Teacher profile | Advanced search |
|---|---|
| ![A teacher's profile: hours per week, campuses, groups by term and calendar](docs/img/profesor.png) | ![Advanced search, with its combinable filters and the results table](docs/img/busqueda.png) |

The schedule editor, with the week preview and the live review:

![A group's schedule editor, with the week preview and the schedule review](docs/img/horario.png)

And the same calendar as at the top, in dark mode:

![Classer's weekly calendar in dark mode, with the classes colored by subject](docs/img/calendario-oscuro.png)

## How it's built

| Layer | Technology |
|---|---|
| Desktop | [Wails](https://v3.wails.io) v3.1: Go and the system's native WebView |
| UI | React 19, TypeScript, Vite 8, Tailwind CSS 4 |
| Components | shadcn/ui on `ui-sdk` |
| Backend | Go 1.27, GORM, migrations with gormigrate |
| Database | PostgreSQL (code portable to SQLite) |
| Reports | [excelize](https://github.com/qax-os/excelize) |

```mermaid
flowchart LR
    UI["UI<br/>React + TypeScript"] -- generated bindings --> S["Services<br/>*_service.go"]
    S --> SCH["scheduling<br/>pure scheduling logic"]
    S --> DOM["domain<br/>models and rules"]
    S --> ST["store<br/>GORM + migrations"]
    S --> REP["reports<br/>Excel"]
    ST --> PG[(PostgreSQL)]
```

The backend decides and the UI only lays things out: the colors, the clashes
and the hours in a calendar's legend arrive already computed from Go; in
TypeScript there is only geometry and text, in pure functions.

### Engineering notes

- **A pure scheduling core.** `internal/scheduling` touches neither the
  database nor the UI: overlaps with breaks, conflicts between overlapping
  terms, the hourly cap, saved collisions and per-campus availability are
  covered with table tests.
- **Two reviews, and the server's is the one that counts.** The live review
  waits 250 ms between changes and discards what arrives late; on save, the
  backend **repeats the review inside the transaction**, so the UI never
  assumes that what it saw still holds.
- **Errors with detail.** A typed error travels with its field errors, with
  what prevents a delete or with the review that caused it, and the UI
  explains it in place.
- **Race-proof deletes.** A new row can appear between counting an element's
  dependents and deleting it: the foreign key stops it, and the error explains
  again what uses the element.
- **A portable data layer.** No single-dialect SQL, so SQLite can be added
  later, and lists sorted with Spanish collation rules.
- **One calendar.** The teacher profile, the campus and subject profiles, the
  group list and the search all reuse the same component.
- **One logic for the UI and for the API.** The local API calls the same
  services as the interface: a schedule is reviewed the same way wherever it
  comes from. And it comes from one table of operations, which also yields
  its own index.
- **Automated quality.** Integration tests against a throwaway test database,
  plus `go vet`, `staticcheck`, `modernize`, `go fix` and `tsc`, all clean
  before every delivery.

## Getting started

### Requirements

- Go 1.27 or later
- Node.js 20.18 or later and npm
- PostgreSQL: a database of its own and a user with permissions on it
- On macOS, Xcode's Command Line Tools
- The Wails v3 CLI: `go install github.com/wailsapp/wails/v3/cmd/wails3@latest`

### First run

1. Install the frontend dependencies:

   ```sh
   cd frontend && npm install
   ```

2. Run in development mode:

   ```sh
   wails3 task dev
   ```

   The first time, Classer has no database configured and shows the connection
   screen. Paste the PostgreSQL connection string there:

   ```text
   postgres://user:password@server:5432/database?sslmode=require
   ```

   You can test it before saving. On save, the app creates the schema by itself
   and remembers the connection in a local file outside the repository
   (`%APPDATA%\classer\config.json` on Windows or
   `~/Library/Application Support/classer/config.json` on macOS). The
   `CLASSER_DB_DSN` environment variable works too and takes precedence over
   the file.

3. To see it with data, load the demo institution:

   ```sh
   go run ./cmd/seed
   ```

   It is made-up data —three campuses, twenty groups and their schedules— with
   dates relative to today: there is always an active term, an upcoming one and
   a finished one. It does not overwrite a database that has data; to replace
   it, add `-reemplazar`.

   To keep the database empty and enter real data:

   ```sh
   go run ./cmd/vaciar
   ```

   It deletes every row of the configured database —campuses, classrooms,
   teachers, subjects, terms, groups and schedules— and keeps the schema and
   the global settings. It asks you to type `borrar` to confirm; with `-si` it
   does not ask.

### Common commands

| What | Command |
|---|---|
| Development with reload | `wails3 task dev` |
| Build | `wails3 task build` |
| Demo data | `go run ./cmd/seed` |
| Empty the database | `go run ./cmd/vaciar` |
| Go tests | `go test . ./cmd/... ./internal/...` |
| Go static analysis | `go vet . ./cmd/... ./internal/...` |
| Frontend types | `cd frontend && npx tsc --noEmit` |
| Build the frontend | `cd frontend && npm run build` |
| Try it without the native window | `wails3 task run:server` and open <http://localhost:8080>; the API lives there too, at <http://localhost:8080/api/v1> |

Integration tests use the database given in `CLASSER_TEST_DSN` or in
`database.dsnPruebas` in the local configuration file. It must be a throwaway
database whose name ends in `test`, because the tests wipe its contents.
Without it, those tests are skipped.

### Installers

On Windows, with [NSIS](https://nsis.sourceforge.io) on the PATH:

```sh
wails3 task package
```

The result is `bin/classer-amd64-installer.exe`: it installs Classer among the
installed programs, with shortcuts and an uninstaller. With
`INSTALL_SCOPE=user` it builds one that needs no administrator rights. On
macOS and Linux each installer is built on its own system; the commands are in
"Despliegue" (deployment) of [`docs/SPEC.md`](docs/SPEC.md).

### Local API

To operate Classer from a script or an agent —loading data, reviewing
schedules, exporting— run it in server mode and use its API:

```sh
wails3 task run:server
curl http://localhost:8080/api/v1/estado
```

It accepts what the interface does: creating, editing and deleting each
entity, groups with their schedule, the calendar, the search, Excel and the
settings. It only answers the machine itself, and it uses the same database
as the desktop app. The reference, with `curl` recipes, is in
[`docs/API.md`](docs/API.md) (Spanish).

## Status

The spec's plan is complete: the foundations; teachers, subjects and terms;
groups with their schedule editor; calendars; and advanced search. Unresolved
clashes, the export of each teacher's schedule, the light or dark theme and
the local API were added on top.

It is **developed and tested on Windows 11**. The macOS and Linux installers
are prepared, but unverified.

What comes next is in the [roadmap](docs/SPEC.md#13-roadmap-posterior) (in
Spanish): cloning a term's groups into the next one, schedule templates per
subject, several teachers per group, holidays and automatic schedule
suggestions.

## Structure

```
.
├── main.go, *_service.go    Services the UI calls through the bindings
├── api*.go                  The server mode's local API, in JSON
├── internal/
│   ├── domain/              Domain models and types
│   ├── scheduling/          Pure scheduling logic: overlaps, terms, conflicts
│   ├── store/               Data access and migrations
│   ├── reports/             Excel files
│   ├── seed/                Demo data (the command lives in cmd/seed)
│   └── config/              Local configuration
├── frontend/
│   ├── src/features/        One folder per functional area
│   ├── src/components/      Calendar, schedule editor and shared controls
│   ├── src/lib/             UI logic, in pure functions
│   └── bindings/            Generated by Wails; never edited by hand
└── docs/                    Spec, API reference and screenshots
```

## Documentation

- [`docs/SPEC.md`](docs/SPEC.md) (Spanish): the complete functional spec, with
  the scheduling rules and the plan by milestones.
- [`docs/API.md`](docs/API.md) (Spanish): the local API, operation by
  operation, with `curl` recipes.
- [`AGENTS.md`](AGENTS.md) (Spanish): how it is built, the commands and the
  rules for changing it.

## License

MIT. The full text is in [`LICENSE`](LICENSE).
