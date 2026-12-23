# Releasing

This fork is released with `scripts/release`, which also updates the Homebrew
formula in `vjeantet/homebrew-tap` (local clone: `../homebrew-tap`, or set
`TAP_DIR`). Versions are `<year>.<n>`: 26.1, 26.2, and so on. Do not edit
`Version` in `server.go`, create tags or edit the formula by hand.

1. List the changes under a `# Unreleased` heading at the top of `CHANGELOG.md`
   and commit everything. Both repositories must be clean and up to date.
2. Run `scripts/release <version>`. It runs the checks and tests, shows the diff
   and the commits, then asks for confirmation before it commits, tags and
   pushes both repositories.
3. Check the result:
   `brew update && brew upgrade vjeantet/tap/devd && brew test vjeantet/tap/devd`

The confirmation is the user's decision: show them the version and the commits
to be pushed, and only answer `y` (`echo y | scripts/release <version>`) once
they have agreed.

If the tag was pushed but the tap update failed, run the same command again.

# Pitfalls

- If Go reports "inconsistent vendoring", an untracked `vendor` directory is
  present: use `GOFLAGS=-mod=readonly`.
- The module path is still `github.com/cortesi/devd`, so `go install` with a
  remote version installs the original project, not this fork.
- `go install ./cmd/devd` creates `~/go/bin/devd`, which can hide the Homebrew
  version in `PATH`.
