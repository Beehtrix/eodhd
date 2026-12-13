# Copilot contribution instructions

Choose an open issue, check for an existing pull request, and reproduce the behavior before changing it. Prefer a targeted fix or a useful test to a larger rewrite. Follow the repository conventions in [AGENTS.md](../AGENTS.md).

## Definition of done

- `gofmt -l .` prints nothing.
- `go vet ./...` and `go test ./...` pass.
- Keep the pull request to one focused change and link the issue with a GitHub closing keyword (for example, `Closes #N`, `Fixes #N`, or `Resolves #N`).
- For new behavior or a bug fix, add a test that fails against the old code.
- Do not open dependency-update or translation pull requests.
- Disclose in the pull request description if an AI agent wrote the change.

