# Glossary

One line per term: what it means to someone using the app, what it isn't, and its name in code. Addresses, limits, who can change what and how a page behaves live in the code or the issue.

- **Space**: the people and records that share one set of recipes and one calendar. Either a personal space or a shared space. Matches atproto Spaces. Not a "household", "family", "team" or "group". `space.Space`, the `spaces` table.
- **Personal space**: the one space every account has, seen only by its owner and shown as "Personal". `space.Personal`.
- **Shared space**: a space its members name, like a household or a recipe club. A person can be in any number. `space.Shared`.
- **Default space**: the space new things go in when you haven't chosen one. Not where you land, which is Recipes. `space.Space.Default`.
- **Member**: a person in a space. All members of a shared space are equal. The `space_members` table.
- **Recipes**: the list of every recipe in every space you're in, and the page you land on. Not "All recipes", and not "box" or "recipe box", which is the app's name.
- **Recipe**: a dish saved in one space. The same dish in two spaces is two recipes. Not a cook, which is one time a space made it. `recipe.Recipe`, the `recipes` table.
- **Version**: a recipe's details as one member saved them. A recipe shows its newest. Not a second recipe. `recipe.Version`, the `recipe_versions` table.
- **Cook**: one time a space made a recipe, and its date. Not a "meal" or "entry". `cook.Cook`, the `cooks` table.
- **Recipe note**: one member's standing note on a recipe ("always double the garlic"). Not a reaction, which is about one cook. Not in code yet.
- **Reaction**: one member's verdict on one cook: 1–5 stars, a note on what they changed and how it turned out, or both. Not a "rating" of a recipe; a recipe's ratings are the stars from its reactions. `cook.Reaction`, the `reactions` table.
- **Photo**: a picture attached to a cook by a member. A recipe's gallery is its cooks' photos. Not in code yet.
- **Calendar**: the cooks of every space you're in, by month or week. A view, not a record.
- **Selected day**: the day highlighted on the calendar, whose cooks are listed with it.
- **Discover**: new articles from food sites the app follows. Not in code yet.
- **Settings**: the page about you: your account and your spaces. Not "profile" or "account page".
- **Invite**: a link that joins one person to a shared space. An open invite is one not yet used, expired or canceled. Not in code yet.
- **Author**: the member who created a record. A recipe shows it as "added by". `recipe.Recipe.AuthorID`.
- **TID**: atproto timestamp ID. Identifies a record together with its author and record type, never alone. Not a DID. `tid.TID`.
- **DID**: atproto account ID. Not a TID. Not in code yet.
- **Account**: one person's login: a name and one or more sign-in methods. A member is an account in a space. Not a "user" or "profile". `account.Account`, the `accounts` table.
- **Sign-in method**: one way into an account: email and password now; Apple, Google or atproto later. The `sign_in_methods` table.
- **Confirmed email**: an address its owner has proven is theirs, using a link sent to it. Not "verified". Not in code yet.
- **Outbox**: the emails waiting to be sent. Not in code yet.
- **Sign-up list**: the emails allowed to sign up without an invite. `server.Config.SignupEmails`.
- **Log in / log out**: the words for getting into your account and leaving it. "Sign-in method" stays the name for the ways in. Not "sign in" in page text.
