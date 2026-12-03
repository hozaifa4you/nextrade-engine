# Nextrade Engine

An AI agent written in Go.

The agent uses [Eino](https://github.com/cloudwego/eino) with OpenRouter's
OpenAI-compatible API.

## Run

```bash
copy .env.example .env
air
```

For a direct run, export the variables from `.env` first:

```bash
go run ./cmd/agent
```

## Database migrations

Migrations are managed with [Atlas](https://atlasgo.io). The schema comes from
the GORM models in `internal/api/models`, the configuration is in `atlas.hcl`,
and the generated SQL files go to `migrations/`.

### Prerequisites

- [Atlas CLI](https://atlasgo.io/getting-started#installation)
- Docker, running (Atlas starts a temporary PostgreSQL 16 container to compare
  schemas)
- A PostgreSQL database, with its connection string set as `DATABASE_URL` in
  `.env`

### Set `DATABASE_URL`

Atlas does not read `.env`, so export the variable in each new terminal.

PowerShell:

```powershell
$env:DATABASE_URL = (Get-Content .env | Where-Object { $_ -match '^DATABASE_URL=' }) -replace '^DATABASE_URL=', '' -replace '"', ''
```

Bash:

```bash
export DATABASE_URL="$(grep '^DATABASE_URL=' .env | cut -d= -f2- | tr -d '"\r')"
```

### Create and apply a migration

1. Change or add a model in `internal/api/models`.
2. Generate a migration, giving it a descriptive name:

   ```bash
   atlas migrate diff <name> --env gorm
   ```

3. Review the new `.sql` file in `migrations/`.
4. Preview the statements, then apply them:

   ```bash
   atlas migrate apply --env gorm --dry-run
   atlas migrate apply --env gorm
   ```

5. Commit the `.sql` file together with `migrations/atlas.sum`.

### Other commands

| Command | Purpose |
| --- | --- |
| `atlas migrate status --env gorm` | Show applied and pending migrations |
| `atlas migrate validate --env gorm` | Check the integrity of the migration directory |
| `atlas migrate new <name> --env gorm` | Create an empty migration for hand-written SQL |
| `atlas migrate hash --env gorm` | Update `atlas.sum` after editing a migration file |
| `atlas migrate down --env gorm` | Revert the last applied migration (can delete data) |

Do not edit a migration that has already been applied or shared. Create a new
one instead.

## Structure

- `cmd/agent` - application entrypoint
- `internal` - private application packages
