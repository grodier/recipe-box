# 1. Own server first, records shaped for atproto

Status: accepted (2026-12-12). Its consequences on editing and household-owned data are superseded by 0003.

## Context
We want people to own their data, and atproto is the obvious home. But every record in an atproto repo is public today; private and permissioned data is still being designed. Our data is a family's private meal log, and its core is a shared space several people write to, the part of atproto that's least settled.

## Decision
Store data on our own server and Postgres. Shape every record like an atproto record: it has an author and a client-made TID, and is identified by (author, record type, TID), matching `at://<DID>/<type>/<TID>`. Reactions are separate records owned by one person. The export writes records in this shape.

## Alternatives rejected
- **atproto now, public records**: a household's meals and notes would be public.
- **atproto now, a shared "household" account holding the data**: still public, and every member would act through one account.
- **Plain server with database IDs**: simplest, but moving to atproto later would mean reworking every record and URL.

## Checks
Database rules refuse a second record with the same household, record type and TID (issues #10, #12). The export test checks each record carries author, type and TID (#21).

## Consequences
Any member can edit shared recipes and cooks, which atproto only allows an account's owner to do. At the move, recipes and cooks will most likely go to a household-owned shared space and reactions to each person's repo. Until then, people own their data through the export, not their own repo.
