# infra

Production on Render, in Virginia: the Postgres 17 database `recipebox-db`, the web service `recipebox` running `ghcr.io/grodier/recipe-box`, and the cron job `recipebox-backup`, which dumps the database to the Cloudflare R2 bucket `recipebox-backups` every night.
State lives in the R2 bucket `recipebox-tfstate`.
It follows Paper Round's `infra/` (grodier/rss). There's no custom domain yet: the app is at its `onrender.com` URL.

Terraform ignores two things that change outside it:

- **The images** of the web service and the backup job. Deploys set them by digest; `apply` never rolls a deploy back.
- **`RECIPEBOX_SIGNUP_EMAILS`**, set in Render's dashboard, so the household's emails stay out of this public repository (see "Signing up").

## First-time setup

Done once, in this order. Keep every value in your password manager.

1. **R2 buckets.** In Cloudflare's dashboard, **R2 Object Storage**, create `recipebox-tfstate` and `recipebox-backups`.
2. **R2 tokens.** Under **R2 → Manage API tokens**, create two account tokens with **Object Read & Write**: `recipebox-tfstate`, for that bucket only, and `recipebox-backups`, for that bucket only. Keep each one's Access Key ID and Secret Access Key.
3. **Cloudflare API token.** Under **Manage Account → API Tokens**, create an account-owned token `recipebox-terraform` with **Workers R2 Storage: Edit** (Terraform sets the backup bucket's lifecycle rules).
4. **Render.** Create an API key under **Account Settings → API Keys**, and copy the owner ID (`tea-…` or `usr-…`) from the workspace settings URL.
5. **GitHub environments.** Under **Settings → Environments**, create `infrastructure` with yourself as a required reviewer, and `production` with no rules.
6. **Repository secrets** (**Settings → Secrets and variables → Actions**): `TF_STATE_ACCESS_KEY_ID`, `TF_STATE_SECRET_ACCESS_KEY`, `BACKUP_R2_ACCESS_KEY_ID`, `BACKUP_R2_SECRET_ACCESS_KEY`, `CLOUDFLARE_ACCOUNT_ID`, `CLOUDFLARE_API_TOKEN`, `RENDER_API_KEY` and `RENDER_OWNER_ID`.
   The pull request that adds `infra/` then gets a plan; rerun its `plan` job once the secrets are in.

After merging that pull request:

7. **The images.** Once CI's `image` job has pushed them, make the packages `recipe-box` and `recipe-box-backup` public (**GitHub → Packages → the package → Package settings → Change visibility**), or Render can't pull them.
   The `deploy` job fails this first time with "No image ghcr.io/grodier/recipe-box:sha-…": the packages were still private and the service doesn't exist yet.
8. **Approve the apply** (**Actions → Infrastructure → the run → Review deployments → Approve**). It creates the database, the service and the backup job.
9. **Service secrets.** Add `RENDER_SERVICE_ID` and `RENDER_BACKUP_JOB_ID` as repository secrets: the `srv-…` and `crn-…` IDs in each one's dashboard URL, or `terraform output -raw service_id` and `backup_job_id`. Then rerun the failed `deploy` job.
10. **Sign-up emails.** Set `RECIPEBOX_SIGNUP_EMAILS` (see "Signing up").
11. **Check** the client IP ("Checking the client IP"), and run a backup by hand (**recipebox-backup → Trigger Run**); a `recipebox-….dump` should appear in the bucket.

## Running Terraform locally

Applies run only from GitHub Actions (see "Approving infrastructure applies").
Locally, run `plan` and `output`, never `apply`:

```sh
export AWS_ACCESS_KEY_ID=...        # the recipebox-tfstate R2 token's Access Key ID
export AWS_SECRET_ACCESS_KEY=...    # the recipebox-tfstate R2 token's Secret Access Key
export AWS_ENDPOINT_URL_S3=https://<account ID>.r2.cloudflarestorage.com
export RENDER_API_KEY=...
export RENDER_OWNER_ID=...          # starts with tea- or usr-
export CLOUDFLARE_API_TOKEN=...     # the recipebox-terraform token
export TF_VAR_cloudflare_account_id=...
export TF_VAR_backup_r2_access_key_id=...      # the recipebox-backups R2 token's Access Key ID
export TF_VAR_backup_r2_secret_access_key=...  # the recipebox-backups R2 token's Secret Access Key
terraform -chdir=infra init
terraform -chdir=infra plan
```

In a plan, nothing should be destroyed or replaced unless you meant it, and no secret should appear in plain text.
The database has `prevent_destroy`.
`terraform -chdir=infra output -raw url` prints the service's URL.

## Deploys

Every push to `main` that passes CI deploys; merging the PR is the approval.
CI's `image` job pushes `ghcr.io/grodier/recipe-box:sha-<sha>` and `ghcr.io/grodier/recipe-box-backup:sha-<sha>`, then its `deploy` job calls `deploy.yml` (environment `production`, one deploy at a time), which:

1. resolves the tag to its digest, and fails if CI pushed no image for that commit;
2. asks Render to deploy `ghcr.io/grodier/recipe-box@<digest>`. Render never builds; it runs the image CI tested;
3. follows the deploy until it's live. Render runs `/www migrate` first; if it fails, the deploy fails within seconds and the old version keeps serving;
4. checks that `/healthcheck` reports the commit's SHA as its `version`;
5. deploys the backup image to `recipebox-backup` the same way.

If another deploy is already running (from the dashboard, or one an apply started), Render queues ours behind it and returns no deploy ID, so the job fails; the queued deploy still goes ahead.
A failed deploy shows up as a failed `deploy` job, and Render emails you.

### Rolling back

Run **Actions → Deploy → Run workflow** with an earlier commit's full SHA; its image is still in GHCR.
Rolling back doesn't undo migrations: the older image runs against the newer schema.
So roll back past a migration only if the older version runs on the new schema.

### Approving infrastructure applies

`infra.yml` runs when a pull request or a push to `main` touches `infra/**` other than Markdown:

- **Pull requests** from branches in this repository run `terraform plan` and write it to the job summary. Review it there like the code. Fork and Dependabot pull requests get no plan, since they can't read the secrets.
- **Pushes to `main`** run `terraform apply -auto-approve` in the `infrastructure` environment, which waits for your approval.

GitHub keeps only the newest apply waiting for approval; an older one shows as cancelled. Re-run it if you still want it.

### A stale state lock

A plan or apply that fails with `Error acquiring the state lock` while nothing else runs is blocked by a lock a killed run left behind.
Check nothing is running or waiting, copy the lock's `ID` from the failed run's "Lock Info", run **Actions → Unlock Terraform state** with it, approve it, then re-run the failed job.
With the state's credentials locally, `terraform -chdir=infra force-unlock <ID>` does the same.

### Changing the web service or the backup job

With provider 1.9, an apply that changes `render_web_service` or `render_cron_job` can fail with *"unable to fetch image with provided input"*, because deploys pin them to a digest ([render-oss/terraform-provider-render#106](https://github.com/render-oss/terraform-provider-render/issues/106)).
If it does: on the service's (or job's) **Settings → Image**, set the image to `ghcr.io/grodier/recipe-box:main` (or `recipe-box-backup:main`), save, wait until it's live, then re-run the apply.
The next deploy pins the digest again.

## Signing up

Only emails in `RECIPEBOX_SIGNUP_EMAILS` can sign up; unset, nobody can.
Set it on the `recipebox` service's **Environment** page, separated by commas (saving redeploys).

## Backups and restore

Two layers, both for the database only:

- **Point-in-time recovery** by Render, for the last 3 days on the Hobby workspace. The free database plan has none, so don't downgrade to it.
- **A nightly dump** to the R2 bucket `recipebox-backups`, at another provider, kept 35 days.
  `recipebox-backup` runs `deploy/backup/backup.sh` at 08:00 UTC: `pg_dump --format=custom --no-owner`, streamed to `recipebox-<UTC date and time>.dump`.
  A failed run deletes what it uploaded, exits non-zero, and Render emails you.

The backup image's Postgres major version must stay the database's.

### Restoring into the local database

Check out the commit production ran when the dump was taken, so the migrations match the dump's schema, then restore with PostgreSQL 17's `pg_restore`:

```sh
pg_restore --clean --if-exists --no-owner --no-privileges -d "$RECIPEBOX_DB_DSN" recipebox-….dump
```

### Restoring into production

- **Within 3 days:** the database's **Recovery** page in Render's dashboard → **Restore Database**. Render creates a *new* database, so point the service at it and bring Terraform in line afterwards; only for a real emergency.
- **Older:** the database has no external access, so restore with a one-off job on `recipebox-backup`, which has `pg_restore`, the AWS CLI and the same environment. `--clean` replaces every table: anything written since the dump is lost.

  ```sh
  curl -sS -X POST "https://api.render.com/v1/services/<recipebox-backup's ID, crn-…>/jobs" \
    -H "Authorization: Bearer $RENDER_API_KEY" -H 'Content-Type: application/json' \
    -d '{"startCommand": "sh -c '"'"'set -euo pipefail; aws s3 cp s3://$R2_BUCKET/recipebox-2027-01-14T0800Z.dump - --endpoint-url $R2_ENDPOINT | pg_restore --clean --if-exists --no-owner -d $DATABASE_URL'"'"'"}'
  ```

## Checking the client IP

The service sets `RECIPEBOX_PROXY_HOPS=2`: requests come through Cloudflare, then Render's proxy, and each appends one `X-Forwarded-For` entry (see [ADR 0002](../docs/knowledge/adr/0002-in-memory-rate-limits-client-ip-by-proxy-hops.md)).
The app has no request log to read the client IP from, so check with the log-in limit: 20 attempts per IP in 10 minutes.
Each attempt below forges a different address, with a different email so the per-email limit doesn't trip first:

```sh
url=https://<the service's onrender.com host>/login
for i in $(seq 21); do
  curl -s -o /dev/null -w '%{http_code}\n' -H "X-Forwarded-For: 203.0.113.$i" -d "email=nobody$i@example.com&password=wrong" "$url"
done
```

The last line must be `429`: the app ignored the forged addresses and counted every attempt as yours.
That also locks your own IP out of logging in for 10 minutes.
If all 21 are `422`, the hop count is one too many and anyone can dodge the limit: set `RECIPEBOX_PROXY_HOPS` to `1` on the **Environment** page, repeat, then put the value that works in `main.tf`.
One hop too few has no clear sign here; the warning `client IP from X-Forwarded-For is not a public address` in Render's logs catches it when the extra hop is inside Render.
