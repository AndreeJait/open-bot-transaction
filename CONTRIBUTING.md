# Contributing

Turn on the commit hook once per clone:

```sh
git config core.hooksPath .githooks
```

## Commits

- Use [Conventional Commits](https://www.conventionalcommits.org/): `feat: ...`, `fix: ...`, `docs: ...`.
- **No co-authors.** A commit with a `Co-authored-by` line is rejected by the hook and by CI. This includes lines that AI tools add by themselves. If a commit already has one, remove it with `git commit --amend` or an interactive rebase before you push.
- When merging a pull request on GitHub, delete any `Co-authored-by` line it suggests.

## Tests

```sh
cd api && TEST_POSTGRES_URL='postgres://app:app@localhost:5432/app_test?sslmode=disable' make test
cd web && npm ci && npm run build && npm run typecheck
```

The scenario tests wipe the database they are given. Use invented slips, names and numbers only.

The other rules are in [AGENTS.md](AGENTS.md).
