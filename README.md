# recipe-box

## Database

```sh
cp .env.example .env
make db/start    # Postgres in Docker (compose.yml)
make db/migrate  # or: go run ./cmd/www migrate
```

Set `RECIPEBOX_TEST_DB_DSN` to run the database tests; without it they're skipped locally. CI always runs them.
