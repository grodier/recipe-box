# Conventions

How this repo's Go and templates are written. Review checks them, since no linter can. Each rule came from a review point; add one when a point recurs, and delete one that no longer matches the code. The look is in [STYLE.md](STYLE.md).

## Pages

1. **Every logged-in page's data is an `appPage`**. Each page builds it with `newAppPage(r, …)`, passing its place in the bars (rule 2). It holds the account and the space the address names, empty when it names none. The bars read `.Account` and `.AriaCurrent` (rule 2); the page body reads `.Space`. A page with more data embeds it in its own struct, such as the recipe page adding its recipe, so templates read those fields the same way everywhere. A page's own fields hold domain values named for what they are, like `Spaces` and `DefaultSpace`, not for the one control that uses them, like `AddTo`. The template builds links, labels and simple choices from them with `or`, `eq` and `len`. A fact that needs branching is a method on the page type, like `OnlyYouCanSee`.
   *Why:* the space and account belong to the page, not to the bar that also shows them. A field named for a control repeats data the next control will need. *Source:* PR #81, "Is space belonging to bar the right choice?"; PR #113, "Is AddTo right?"
2. **A page says where it sits in the bars with `pageAt` or `pageUnder`, passed to `newAppPage`:** `newAppPage(r, pageUnder(navRecipes))`. The bars ask `{{with .AriaCurrent "recipes"}} aria-current="{{.}}"{{end}}`: `page` on the link's own page, `true` on a page under it, like a recipe under Recipes. A new link adds one `navLink` constant; a new page adds a row to `TestBarsMarkWhereYouAre`.
   *Why:* the address can't tell which tab a page sits under, and one method per link would grow the type with every page. *Source:* PR #81, review pass; PR #108, review.

## Handlers

3. **A handler decides the response; helpers return a value and an error.** A helper that loads data never calls `s.serverError` or writes to `w`. The handler does:
   ```go
   rec, err := s.recipes.Get(r.Context(), page.Space.ID, id)
   if err != nil {
   	s.serverError(w, r, err)
   	return
   }
   ```
   *Why:* the right response depends on the caller (HTML, JSON, a redirect), and a helper that writes one can't be reused. *Source:* PR #81, "Should it be in charge of getting bar information AND handling error response?"
4. **Fixtures for a development page are literals inside its handler.** `partsHandler` builds its sample account and space in the function, with no package-level names.
   *Why:* nothing else uses them, and a package-level value is shared state for one handler. *Source:* PR #81, "Is this going on to get messy over time?", then the review pass.

## Templates

5. **A template function is pure, cheap, presentation only, and used in more than one template**, like `avatarLetter`. Anything that needs the database, can fail, encodes a product rule, or depends on more than the value in front of it is computed in the handler. Presentation never goes on a domain type: `account.Account` doesn't know about avatars.
   *Why:* a template function is called from markup, where errors and slow calls can't be handled. *Source:* PR #81, "why was avatar letter a template function as opposed to being precomputed?"
6. **Name a type, function or template for its job, readable from where it's used.** `avatarLetter`, not `initial`. Don't wrap one field in a struct of its own: `barPage{Bar bar}` was a page holding nothing but the bar.
   *Why:* names are read at call sites and in templates, far from their definition. *Source:* PR #81, "Initial feels like a bad name" and "barPage feels like the wrong name".
7. **A partial that can render twice has no ids.** The parts page shows `topbar` in two states and `tabbar` beside it, so ids in it would repeat. Ids go only on single-use page markup, and only when something needs them.
   *Why:* repeated ids are invalid HTML and break `getElementById` and `aria-describedby`. *Source:* PR #81, review pass.

## Tests

8. **Page tests find elements by what they do:** a link's `href` (`linkTo`), a form's button text, what a screen reader hears (`screenReaderText`). Not by class names, element order or ids added for the test. The HTML helpers live in `internal/server/html_test.go`; add new ones there.
   *Why:* tests should fail when behaviour breaks and survive a markup change that keeps it. *Source:* PR #81, review pass; Settings finds Log out by its text, so more forms can join the page.

## Paths

9. **Write a fixed path as a literal, not a constant**, as in `http.Redirect(w, r, "/recipes", http.StatusSeeOther)` and `href="/calendar"`. A path built from values gets a function only when Go code or more than one template builds it, like `recipePath(key, id)`; otherwise the template writes it, as in `href="/recipes?space={{.Key}}"`.
   *Why:* the reader sees where a link or redirect goes without looking up a name, and a constant for one route asks for a constant for every route. *Source:* PR #113, review.
