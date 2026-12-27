# recipe-box

## Database

```sh
cp .env.example .env
make db/start    # Postgres, and an S3 server for a test, in Docker (compose.yml)
make db/migrate  # or: go run ./cmd/www migrate
```

Set `RECIPEBOX_TEST_DB_DSN` to run the database tests; without it they're skipped locally. `RECIPEBOX_TEST_S3_URL` does the same for the S3 storage test, against that S3 server. CI always runs both.

## Run the server

The server needs the database: it connects at startup and keeps sessions in it, so it exits if it can't connect. Migrate first, then run:

```sh
make db/migrate
make run         # reads RECIPEBOX_DB_DSN from .env, or pass -db-dsn
```

Sign-up is invite-only. `RECIPEBOX_SIGNUP_EMAILS` (or `-signup-emails`) lists the emails, separated by commas, that can sign up without an invite. Unset, nobody can.

Log-in and sign-up are rate-limited per client IP. Behind reverse proxies, set `RECIPEBOX_PROXY_HOPS` (or `-proxy-hops`, 0–3) to how many of them append to `X-Forwarded-For`; the app takes the client from that many entries from the right. On Render, requests pass through Cloudflare and then Render's proxy, so set 2. The default, 0, ignores the header: right when nothing is in front of the app, but behind a proxy every visitor then shares one limit. A wrong count fails without an error, so check it: ["Checking the client IP"](infra/README.md#checking-the-client-ip) says how, and what each wrong count looks like. [ADR 0002](docs/knowledge/adr/0002-in-memory-rate-limits-client-ip-by-proxy-hops.md) says why it works this way.

## Production

Render, set up with Terraform in `infra/`; every push to `main` that passes CI deploys. Setup, deploys, rollbacks and backups: [`infra/README.md`](infra/README.md).
