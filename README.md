# recipe-box

## Database

```sh
cp .env.example .env
make db/start    # Postgres in Docker (compose.yml)
make db/migrate  # or: go run ./cmd/www migrate
```

Set `RECIPEBOX_TEST_DB_DSN` to run the database tests; without it they're skipped locally. CI always runs them.

## Run the server

The server needs the database: it connects at startup and keeps sessions in it, so it exits if it can't connect. Migrate first, then run:

```sh
make db/migrate
make run         # reads RECIPEBOX_DB_DSN from .env, or pass -db-dsn
```

Sign-up is invite-only. `RECIPEBOX_SIGNUP_EMAILS` (or `-signup-emails`) lists the emails, separated by commas, that can sign up without an invite. Unset, nobody can.
