# infra

Production on Render, in Virginia: the Postgres 17 database `recipebox-db`, the web service `recipebox` running `ghcr.io/grodier/recipe-box`, and the cron job `recipebox-backup`, which dumps the database to the Cloudflare R2 bucket `recipebox-backups` every night.
State lives in the R2 bucket `recipebox-tfstate`.
It follows Paper Round's `infra/` (grodier/rss). There's no custom domain yet: the app is at its `onrender.com` URL.

Production runs the `:main` images; the deploy workflow moves `:main` and calls each service's deploy hook (see "Deploys").
Terraform ignores `RECIPEBOX_SIGNUP_EMAILS`, set in Render's dashboard so the household's emails stay out of this public repository (see "Signing up").

## First-time setup

Done once, in this order. Keep every value in your password manager.

1. **R2 buckets.** In Cloudflare's dashboard, **R2 Object Storage**, create `recipebox-tfstate` and `recipebox-backups`.
2. **R2 tokens.** Under **R2 → Manage API tokens**, create two account tokens with **Object Read & Write**: `recipebox-tfstate`, for that bucket only, and `recipebox-backups`, for that bucket only. Keep each one's Access Key ID and Secret Access Key.
3. **Cloudflare API token.** Under **Manage Account → API Tokens**, create an account-owned token `recipebox-terraform` with **Workers R2 Storage: Edit** (Terraform sets the backup bucket's lifecycle rules).
4. **Render.** Create an API key under **Account Settings → API Keys**, and copy the owner ID (`tea-…` or `usr-…`) from the workspace settings URL.
5. **GitHub environment.** Under **Settings → Environments**, create `infrastructure` with yourself as a required reviewer. Without it, applies run unapproved.
6. **Repository secrets** (**Settings → Secrets and variables → Actions**): `TF_STATE_ACCESS_KEY_ID`, `TF_STATE_SECRET_ACCESS_KEY`, `BACKUP_R2_ACCESS_KEY_ID`, `BACKUP_R2_SECRET_ACCESS_KEY`, `CLOUDFLARE_ACCOUNT_ID`, `CLOUDFLARE_API_TOKEN`, `RENDER_API_KEY` and `RENDER_OWNER_ID`.
   The pull request that adds `infra/` then gets a plan; rerun its `plan` job once the secrets are in.

After merging that pull request:

7. **Make the images public.** Wait for the merge's CI run to finish: its `deploy` job tags the images `:main`, then warns that nothing was deployed, since the services don't exist yet. Then make the packages `recipe-box` and `recipe-box-backup` public (**GitHub → Packages → the package → Package settings → Change visibility**), or Render can't pull them.
8. **Approve the apply** (**Actions → Infrastructure → the run → Review deployments → Approve**). It creates the database, the service and the backup job, and Render deploys `:main` to the service.
9. **Deploy hook.** Add the `recipebox` service's hook (**Settings → Deploy Hook** in Render's dashboard) as the repository secret `DEPLOY_HOOK_URL`. Add the variable `APP_URL` (**Variables** tab): the service's `https://….onrender.com` URL, shown at the top of its page in Render's dashboard. Then run **Actions → Deploy → Run workflow** with `main`'s newest commit SHA, which now deploys.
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
CI's `image` job pushes `ghcr.io/grodier/recipe-box:sha-<sha>` and `ghcr.io/grodier/recipe-box-backup:sha-<sha>`, then its `deploy` job calls `deploy.yml` (one deploy at a time), which:

1. points both images' `:main` tags at the commit's images (see below for which commit), and fails if CI pushed none for it;
2. calls the web service's deploy hook. Render pulls `:main` and runs `/www migrate` before switching traffic; if that fails, the old version keeps serving;
3. waits up to 10 minutes for `$APP_URL/healthcheck` to report the commit's SHA as its `version`.

Only step 2 is Render's. Moving to another host means replacing the hook call with that host's deploy command; the rest of `deploy.yml` stays.
A failed deploy shows up as a failed `deploy` job after 10 minutes, and Render emails you the reason.
A deploy queued behind a long one (from the dashboard, or one an apply started) can also time out the job, though it still goes ahead.
Merges build in parallel, so CI's deploys can arrive out of order. Each deploys `main`'s newest commit if its images are ready, else its own, and skips when what's live already includes it, so production doesn't move back to an older commit (unless the app isn't answering, which the job warns about).
After a failed deploy, `:main` still points at the failed commit, and anything that redeploys `:main` (saving an environment variable, an apply) tries it again; push a fix or roll back.
The backup job needs no deploy: Render pulls its `:main` before every run, so the next nightly backup uses the new image.

### Rolling back

Run **Actions → Deploy → Run workflow** with an earlier commit's full SHA: it points `:main` back at that commit's images and deploys them.
Wait until no deploy is running or waiting first, or a late one may redeploy the bad commit.
The next push to `main` deploys again, so hold merges until the fix is ready.
Rolling back doesn't undo migrations: the older image runs against the newer schema.
So roll back past a migration only if the older version runs on the new schema.

### Approving infrastructure applies

`infra.yml` runs when a pull request or a push to `main` touches `infra/**` other than Markdown:

- **Pull requests** from branches in this repository run `terraform plan` and write it to the job summary. Review it there like the code. Fork and Dependabot pull requests get no plan, since they can't read the secrets; CI's `terraform` job still checks their formatting and validity.
- **By hand:** Actions → Infrastructure → Run workflow plans `main` without applying. After an apply it should show no changes; anything else is drift from changes made in Render's dashboard.
- **Pushes to `main`** run `terraform apply -auto-approve` in the `infrastructure` environment, which waits for your approval.

GitHub keeps only the newest apply waiting for approval; an older one shows as cancelled. Re-run it if you still want it.

### A stale state lock

A plan or apply that fails with `Error acquiring the state lock` while nothing else runs is blocked by a lock a killed run left behind.
Check nothing is running or waiting, copy the lock's `ID` from the failed run's "Lock Info", run **Actions → Unlock Terraform state** with it, approve it, then re-run the failed job.
With the state's credentials locally, `terraform -chdir=infra force-unlock <ID>` does the same.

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
  curl -sS -X POST "https://api.render.com/v1/services/<recipebox-backup's ID: terraform -chdir=infra output -raw backup_job_id>/jobs" \
    -H "Authorization: Bearer $RENDER_API_KEY" -H 'Content-Type: application/json' \
    -d '{"startCommand": "sh -c '"'"'set -euo pipefail; aws s3 cp s3://$R2_BUCKET/recipebox-2027-01-14T0800Z.dump - --endpoint-url $R2_ENDPOINT | pg_restore --clean --if-exists --no-owner -d $DATABASE_URL'"'"'"}'
  ```

## Checking the client IP

The service sets `RECIPEBOX_PROXY_HOPS=2`: requests come through Cloudflare, then Render's proxy, and each appends one `X-Forwarded-For` entry, so a request arrives with `<whatever the client sent>, <client>, <Cloudflare>` (see [ADR 0002](../docs/knowledge/adr/0002-in-memory-rate-limits-client-ip-by-proxy-hops.md)).
To check that the app picks the client's address, open `/login` with a forged header, then print your own public IP:

```sh
curl -4 -s -o /dev/null -H 'X-Forwarded-For: 203.0.113.9' https://<the service's onrender.com host>/login
curl -4 https://api.ipify.org
```

In Render's logs, find the `request` line that has `/login` as its `uri`. Its `ip` must be **your own public IP**.
Anything else means the count is wrong:

- `203.0.113.9`: one hop too many. The app trusts what the client sent, so anyone can dodge the per-IP limits.
- A Cloudflare address ([their ranges](https://www.cloudflare.com/ips/)): one hop too few. Nothing warns about this one, because the address is public.
- A private address (such as `10.…`), with the warning `client IP from X-Forwarded-For is not a public address; check -proxy-hops` (logged once after each start): two or more too few, because Render added hops inside its network.
- A private address without that warning: the app didn't use the header. The count is `0`, or two or more too many.

To fix it, change `RECIPEBOX_PROXY_HOPS` on the service's **Environment** page (saving redeploys) and repeat the check. Then put the value that works in `main.tf`, or the next apply undoes it.
If no value up to `3`, the most the app takes, works, set `0`: every visitor then shares one limit, but nobody can forge an address.
