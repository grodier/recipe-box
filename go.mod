module github.com/grodier/recipe-box

go 1.26.5

// The frontend's npm packages (see web/), so ./... never walks into them.
ignore ./web/node_modules

tool honnef.co/go/tools/cmd/staticcheck

require github.com/go-chi/chi/v5 v5.5.0

require (
	github.com/BurntSushi/toml v1.4.1-0.20240526193622-a339e1f7089c // indirect
	golang.org/x/exp/typeparams v0.0.0-20231108232855-2478ac86f678 // indirect
	golang.org/x/mod v0.35.0 // indirect
	golang.org/x/sync v0.20.0 // indirect
	golang.org/x/tools v0.44.1-0.20260420230617-19499e7caabc // indirect
	honnef.co/go/tools v0.8.1 // indirect
)
