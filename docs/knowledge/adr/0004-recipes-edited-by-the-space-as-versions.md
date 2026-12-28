# 4. Anyone in a space edits its recipes, and each save is a version

Status: accepted (2026-12-28). Supersedes 0003's author-only editing for recipes. Cooks, reactions and recipe notes are still edited only by their author.

## Context
0003 let only a recipe's author edit it, because atproto lets only an account write its own records. In a shared space that felt broken: two people cook from the same recipe, and one of them can't fix it.

## Decision
Every save of a recipe is a new version: its own record, with its author, a TID, the recipe it belongs to and the version it replaced. It holds a full copy of the recipe's details. The space sees the newest version, the one nothing has replaced. Nobody's record is changed by someone else, so this can still move to atproto. Only the person who added a recipe can delete it.

## Alternatives rejected
- **Leave a note instead** (0003): notes don't fix a wrong amount.
- **Our server holds the edit until the author's app writes it**: an edit could wait for weeks, and it would put one person's words in another's storage.
- **Each person picks their own version**: two people would open one recipe and see different amounts.
- **Versions that store only what changed**: on atproto, losing one would break every later one.

## Checks
A database rule refuses two versions that replace the same one, so racing saves can't both win (#216). A store test shows the version nothing has replaced, whatever its TID or save time (#216). Handler tests let any member edit (#217) and refuse a delete by anyone but the author with 403 (#20).

## Consequences
Someone who saves second must look at the other person's text first (#218). Versions add up, and history can show and bring back any of them (#224). atproto's Spaces proposal isn't final, so check that members can still write records about each other's before moving.
