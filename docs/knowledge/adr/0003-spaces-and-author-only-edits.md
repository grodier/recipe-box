# 3. Personal and shared spaces, edited only by each record's author

Status: accepted (2026-12-14). Partly supersedes 0001's consequences. Its author-only editing is superseded by 0004 for recipes.

Amended (2026-12-17, #86): log-in and sign-up now send you straight to your default space's Recipes page, `/spaces/<key>/recipes`, not to `/`. The same function decides it for `/`, so one place still decides where you land.

Amended (2026-12-21, #60): you land on Recipes, `/recipes`, which shows every space you're in, with recipes sharing a link shown as one. Sign-up, log-in and `/` each redirect straight to `/recipes`, so no one function decides where you land any more. A space's own Recipes page, `/spaces/<key>/recipes`, is gone, with no redirect: the app has no users whose links it would break. `/spaces/<key>` is now only the start of its records' addresses, not a page, until #56 gives it one. A shared space's key is its TID.

Amended (2026-12-21, #56): `/spaces/<key>` is the space's page, under Settings, and `/spaces/self` is Personal's.

## Context
#1 gave each person one household. Two people who signed up before inviting each other had no clean way to join, and nobody could be in a household and a recipe club at once. atproto's Spaces proposal (bluesky-social/proposals 0016) now defines personal spaces and member spaces. Each record lives in its author's own storage, in exactly one space, and only its author can change it.

## Decision
Records belong to a space. Every account has one personal space, key `self`, that can't be left or shared, and can join any number of shared spaces. A recipe in two spaces is two records, merged by link only in the All recipes view. Only a record's author edits or deletes it. Each person keeps their own recipe notes. Deleting a recipe others have cooked gives each of them a copy that their cooks move to.

Each space has one address, `/spaces/<key>`, with its records under it. `/` only redirects to your default space, and sign-up and log-in send you to `/`, so one place decides where you land.

## Alternatives rejected
- **One household per person, merged on join**: joining would delete your box, and clubs would be impossible.
- **Any member edits any record**: works on our server, but atproto can't express it, so the move would need edit records or a shared account.
- **One record shared by several spaces**: atproto addresses a record by its space, so a record can't sit in two.
- **Showing the default space at `/`**: the page there would change when the default does, and a link copied from it would open the other person's default, not this space.

## Checks
Database rules: one personal space per account, one member in a personal space, one note per person per recipe (#7, #57). Handler tests refuse edits by non-authors with 403 (#20, #57).

## Consequences
A spouse can't fix a typo in a recipe someone else added; they leave a note instead. Copies made on delete or leave are done by our server today. On atproto only the other person's app can write them, so our server holds each copy until then: it shows the copy in their place, and their app writes it to their storage the next time they open it, unless they already have one.
