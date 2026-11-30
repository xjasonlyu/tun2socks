# AGENTS.md

## Code

- Put platform-specific code in files named by `GOOS` or a build constraint, e.g., `dialer/sockopt_linux.go`, `core/device/fdbased/fd_unix.go`, with a `_others.go` fallback (`//go:build !unix && !windows`) when other platforms need a stub.
- After changing platform-specific code, run `make lint`, which runs `golangci-lint` for darwin, windows, linux, freebsd and openbsd. A plain `golangci-lint run` only checks the host platform.
- Before hand-writing a generic helper, look for one in `buffer/` and `internal/`, e.g., `buffer.Get`/`buffer.Put` for byte buffers or `pool.New` for a typed `sync.Pool`, and use it.
- Write a value used in only one place, e.g., a timeout, inline: `context.WithTimeout(ctx, 5*time.Second)`. Name it as a constant only when it is reused.
- Don't change production code just for tests, e.g., by turning a constant into a variable that tests override. Let the test take the real duration instead; a few extra seconds are fine.
- Test only what the change needs; don't over-test.

## Comments

Comments are there to make the code easier to understand, so keep them short and few.

- Doc comments are one or two lines on what the thing does. No examples, no edge-case details, nothing the code already says.
- Short comments that help are welcome, e.g., a note on why a socket option is set, `return // connection closed`, or a one-line note on what a test case checks.
- Shorten a long comment rather than deleting it; delete only comments that add nothing.

## Workflows

- Order a workflow's top-level keys as in GitHub's workflow syntax docs: `name`, `run-name`, `on`, `permissions`, `env`, `defaults`, `concurrency`, `jobs`.

## Git

- Don't credit AI tools in commits or pull requests: no `Co-Authored-By` trailer for an AI in commit messages, and no "Generated with ..." line in PR descriptions.

### Commits

- Title commits and PRs `Type(scope): summary`, e.g., `Fix(stack): respond to ICMPv4 echo messages`. Types are `Build`, `CI`, `Chore`, `Docs`, `Feature`, `Fix`, `Improve`, `Refactor`, and `Revert`. The scope is the area changed, e.g., `proxy/ssh` or `engine`, and may be dropped for repo-wide changes. Wrap code and protocol names in backticks.
- Keep commit and PR titles within about 50 characters. This is a guideline, not a hard limit, but follow it when you can.

### Pull requests

- Keep PR descriptions concise: clearly say what the PR does and roughly how, with no code snippets and no detailed reasoning. Skip the how when the change is simple. Use these sections:
  - `## Summary`: start with the related issue or PR, if any. Use `Fixes #N` (for a bug) or `Closes #N` only when the PR fully resolves the issue, since GitHub closes it on merge; otherwise use `Related to #N` or `Follows #N`. Then say briefly what the PR does and why (motivation, trade-offs). Give examples only when the case is too complex without one.
  - `## Key Changes`: bullets listing the main changes. Omit it when the Summary already covers them.
  - `## Testing`: bullets listing the tests that ran, e.g., `go test ./transport/socks5/...`. Omit it when no tests ran.
