# go-lld-basics

Personal learning project: low-level design (LLD) fundamentals in Go. Not related to any office/work project; don't apply work conventions here.

## Layout
- `00-oop-theory/`: language-agnostic OOP theory notes only, no code.
- `01`–`10`: one concept per numbered folder showing the Go version; each is its own `package main` with `main.go` + `README.md`.
- `10-solid/<principle>/` follows the same pattern.
- Module name: `go-lld-basics` (imports look like `go-lld-basics/03-encapsulation/account`).

## Conventions
- Go 1.24, standard library only.
- Keep examples small and runnable: `go run ./<folder>`.
- Topic `README.md` notes are written by me in my own words. Don't fill them in unless I ask; suggest or review instead.
- After changes, run `go vet ./... && go build ./...`.
