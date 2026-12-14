# 2. In-memory rate limits, client IP by proxy hop count

Status: accepted (2026-12-14)

## Context
Log-in and sign-up need limits against password guessing and sign-up spam (#41). Two choices shape them: where the counts live, and how the app finds the client's IP. On Render the app sees every request coming from Render's proxy, and the client's IP is in `X-Forwarded-For`. Render's proxy keeps whatever `X-Forwarded-For` the client sent and appends to it, so the leftmost entry can be forged. Paper Round (grodier/rss) already settled both choices for the same host, and this repo follows its conventions.

## Decision
Counts live in each process's memory, in fixed windows (`internal/ratelimit`), so a restart or deploy resets them. The limits are Paper Round's: 20 log-ins per 10 minutes per IP, 10 failed log-ins per 15 minutes per email, 10 sign-ups per hour per IP. A failed log-in is counted before the password check and given back unless the email or password was wrong, so attempts sent at once can't all get past the limit.

The client's IP is the `X-Forwarded-For` entry `-proxy-hops` places from the right (`internal/clientip`). On Render that is 2: Cloudflare, then Render's proxy. The default, 0, ignores the header. IPv6 clients are counted by their /64 network (their home's whole block of addresses), since one client usually controls all of it.

## Alternatives rejected
- **Counts in Postgres:** they would survive deploys and work across instances, but every attempt would cost a database write, and the app runs as one instance.
- **The leftmost `X-Forwarded-For` entry:** the client chooses it, so anyone could dodge the IP limits.
- **Trusting a list of Render's proxy addresses:** Render doesn't publish them. In Paper Round, a stale list made every visitor share one limit (grodier/rss#212).
- **`CF-Connecting-IP`:** it ties the app to Cloudflare.

## Checks
`internal/server/ratelimit_test.go` covers each limit, the header being ignored at 0 hops, attempts sent at once against the per-email limit, and the warning about a non-public address.

## Consequences
- A deploy resets every limit. Someone guessing passwords gets a fresh budget with each deploy.
- Running a second instance would split the counts between processes, so each limit would effectively double. Move them to Postgres before that happens.
- A wrong hop count fails without an error. Behind Render, 0 makes every visitor share one limit, so a few wrong passwords could lock the household out. One hop too few picks Render's internal address, and the app logs `client IP from X-Forwarded-For is not a public address` once. One too many picks an address the client can forge, and nothing warns about it. Check the count after each deploy that changes the proxies, with Paper Round's "Checking the client IP" (grodier/rss `infra/README.md`).
- Every request must come through Cloudflare. A request that reaches Render's proxy directly could forge its address.
- Because a wrong password and an unknown email get the same error, both count toward the per-email limit, so a refusal doesn't reveal whether an account exists. Paper Round counts only wrong passwords, because it shows which emails have accounts.
