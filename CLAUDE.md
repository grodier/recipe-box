# CLAUDE.md

Recipe box: a household's shared calendar of what it cooked, what it changed from the recipe, and how each person liked it. A Go server (chi, `html/template`, Postgres, goose) with a server-rendered web app first, then a JSON API for a native iPhone app. The plan is issue #1.

Never push to `main`. `/build` opens a PR for its own slice; otherwise open a PR only when asked.

This repository is public: no Claude session links in commits, PR descriptions or comments.

## Agent skills

- Skills: `/shape`, `/build`, `/review`, `/explain`, `/retro` from grodier/agent-skills
- Check: `make check`
- Conventions: docs/knowledge/CONVENTIONS.md (code), docs/knowledge/STYLE.md (look); where they are silent, follow grodier/rss (Paper Round)
- Tracker: GitHub issues (grodier/recipe-box)
- Knowledge: docs/knowledge/ (GLOSSARY.md, CONVENTIONS.md, STYLE.md, adr/)
- Screenshots: `make screenshots` (PNGs in screenshots/)
- Tiers: `tier:auto`, `tier:glance`, `tier:review`

### Planning before building

Issues labelled `needs-plan` get a `/shape` session before `/build`. If a slice needs a UX or data-model choice that neither its issue nor the spec (#1) settles, stop and ask instead of choosing.

### Writing

Write for a busy reader on a phone. Lead with the outcome. Every sentence tells the reader
something they lack; cut the rest. Plain words over jargon; name the thing, not its category.
Skip what the diff, CI or the code already shows. Comments only on public API, or starting
`Why:` to say what the code can't show; `make check` holds Go, SQL and CSS to this. For PRs,
issues, docs and explanations, load the `plain-language` skill.
