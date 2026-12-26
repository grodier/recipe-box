# Conventions

Design rules for this repo that no tool checks and the code alone doesn't show. Review applies them alongside the review skill's DESIGN.md, which holds the rules true in any repo; this file holds only what follows from this one's Go, `html/template` and Postgres. The look is in [STYLE.md](STYLE.md).

A rule earns a place here when a review point recurs and no test or lint could catch it. Name types only as examples, and never describe what a page or feature does: the code shows that, and a copy here goes stale first. When a test or lint can carry a rule, move it there and delete it here.

## Templates

1. **Templates choose; Go decides.** A template builds links and labels from fields and picks between values with `if`, `or`, `eq` and `len`. A choice that needs more branching, or encodes a product rule, is a method on the page's type, like `AriaCurrent`, or is worked out in the handler, like `OnlyYouCanSee`.
   *Why:* a rule written in markup can't be tested alone, and the next template that needs it copies it. *Source:* PR #113, "Is AddTo right?"
2. **A template function is pure, cheap, presentation only, and used in more than one template**, like `avatarLetter`. Anything that needs the database, can fail, or depends on more than the value in front of it is worked out in the handler. Presentation never goes on a domain type: `account.Account` doesn't know about avatars.
   *Why:* a template function runs inside markup, where an error or a slow call can't be handled. *Source:* PR #81, "why was avatar letter a template function as opposed to being precomputed?"

## Paths

3. **Write a fixed path as a literal, not a constant**, as in `http.Redirect(w, r, "/recipes", http.StatusSeeOther)` and `href="/calendar"`. A path built from values gets a function only when Go code or more than one template builds it, like `recipePath(key, id)`; otherwise the template writes it out.
   *Why:* the reader sees where a link or redirect goes without looking up a name, and a constant for one route asks for a constant for every route. *Source:* PR #113, review.

## Data

4. **A rule that keeps bad data out goes in both the code and the database. A judgement goes only in code. A rule between rows goes only in the database.** The code check gives the person a clear message; the constraint stops any writer that skips it, as with a link's scheme or a title's length. A rule that may change, like refusing a host with no dot, stays in code, so changing it needs no migration and old rows needn't pass it. Uniqueness, foreign keys and membership belong to the database, where two racing requests can't both pass.
   *Why:* each rule lives where it can be enforced and changed at the right cost. *Source:* PR #91, "When does it make sense to add db constraint vs code check?"
