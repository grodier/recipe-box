# Glossary

- **Household**: the people who share one recipe box and calendar. A person can belong to more than one. Not a "family" or "team". Not in code yet.
- **Member**: a person in a household. All members are equal. Not in code yet.
- **Recipe box** (the box): all of a household's recipes. A view, not a record. Not in code yet.
- **Recipe**: a dish in the box: a title, an optional link to where it came from, notes. Holds a link, not a copy of the recipe. Not in code yet.
- **Cook**: one time the household made a recipe: date, who cooked, changes. The calendar shows cooks. Not a "meal" or "entry". Not in code yet.
- **Changes**: what you did differently from the recipe that time ("used thighs, doubled garlic"). Belongs to a cook. Not in code yet.
- **Reaction**: one member's verdict on one cook: 1–5 stars and an optional note. Only its author changes it. Not a "rating" of a recipe; a recipe's stars are the average of its reactions. Not in code yet.
- **Photo**: a picture attached to a cook by a member. A recipe's gallery is its cooks' photos. Not in code yet.
- **Calendar**: a household's cooks shown by date. A view, not a record. Not in code yet.
- **Invite**: a single-use link, valid 7 days, that joins a person to a household. It lets them sign up even if their email isn't on the sign-up list. Not in code yet.
- **Author**: the member who created a record. Every record has one. Not in code yet.
- **TID**: atproto timestamp ID, 13 characters, made by the client when a record is created. Identifies a record together with its author and record type, never alone. Not a DID. `tid.TID`.
- **DID**: atproto account ID, linked to an account when atproto sign-in arrives. Not a TID. Not in code yet.
- **Account**: one person's login: a name and one or more sign-in methods. Its ID is internal, never shown. A member is an account in a household. Not a "user" or "profile". `account.Account`, the `accounts` table.
- **Sign-in method**: one way into an account (email and password now; Apple, Google, atproto later), identified by its kind and subject, e.g. kind `email`, subject the lowercased email. An account can have several. The `sign_in_methods` table.
- **Sign-up list**: the emails allowed to sign up without an invite, set on the server. Sign-up is invite-only otherwise. `RECIPEBOX_SIGNUP_EMAILS`, `server.Config.SignupEmails`.
- **Log in / log out**: what a person does at /login and /logout. "Sign-in method" stays the name for the ways in. Not "sign in" in page text.
