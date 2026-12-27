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
`internal/clientip/clientip_test.go` covers which `X-Forwarded-For` entry is picked for 0 to 3 hops, and the fallback when there are fewer entries than hops. `internal/server/ratelimit_test.go` covers each limit, the header being ignored at 0 hops, attempts sent at once against the per-email limit, and the warning about a non-public address. `internal/server/request_log_test.go` covers the client IP in the request log.

## Consequences
- A deploy resets every limit. Someone guessing passwords gets a fresh budget with each deploy.
- Running a second instance would split the counts between processes, so each limit would effectively double. Move them to Postgres before that happens.
- A wrong hop count fails without an error. Requests reach the app as `<whatever the client sent>, <client>, <Cloudflare>`.
  - At 0, the app sees only Render's proxy address, and every visitor shares one limit.
  - One too many does the same for visitors who send no `X-Forwarded-For` of their own (browsers don't): the app falls back to Render's proxy address. A client that does send the header picks its own key, and can send a new one with every request for unlimited per-IP tries. Only the per-email limit still holds.
  - One too few picks Cloudflare's address. It's public, so there's no warning, and visitors share a few Cloudflare addresses' limits.
  - The warning `client IP from X-Forwarded-For is not a public address` means the picked entry is private. Either the count is two or more too low (Render added hops inside its network), or it's too high and a client sent a private address of its own. No warning doesn't mean the count is right.
  - Every request is logged with the IP the app picked, as Paper Round does. "Checking the client IP" in [`infra/README.md`](../../../infra/README.md#checking-the-client-ip) uses that to catch each of these mistakes; run it after setting or changing the count.
- The request log keeps the whole URI, path and query, so a link with a secret in it is logged, secret included.
- Every request must come through Cloudflare. A request that reaches Render's proxy directly could forge its address.
- Anyone who knows a member's email can keep that member locked out by sending 10 wrong passwords every 15 minutes. While the limit holds, even the right password is refused. The windows are fixed, so an attacker who sends 10 tries at the start of each one keeps the member out indefinitely; the member gets in only when the attacker stops or the app restarts. Paper Round accepts this while its users are a handful of known people, because there a password reset gets a locked-out owner in (grodier/rss#265, `docs/backlog.md`). Recipe box is invite-only, but has no way past the lock-out until password reset (#9) does the same. Before sign-up opens to strangers, key the limit on IP and email together, or slow attempts down instead of refusing them, as Paper Round's backlog suggests.
- Because a wrong password and an unknown email get the same error, both count toward the per-email limit, so a refusal doesn't reveal whether an account exists. Paper Round counts only wrong passwords, because it shows which emails have accounts.
