# Rules for this repository

For people and AI assistants.

- **Commits have no co-authors.** Never add a `Co-Authored-By` line to a commit or pull request, for anyone. Never name an AI assistant as author or committer. A hook and CI reject it.
- Read `docs/SPEC.md` before changing behavior, and update it in the same commit. When a part gets built, tested or live, tick its box in section 17 and run `node scripts/progress.mjs`.
- Never record money on a guess: if the kind or amount is unclear, the bot asks.
- `api/internal/core` uses the standard library only. A test checks it.
- Write every text in Indonesian and add its English (`api/internal/core/domain/lang.go`, `web/lib/texts.ts`). Tests fail without it.
- After changing `api/db`, run `make generate` in `api/`. Never edit a migration that was released; add a new one.
- Never commit `.env`, keys, or real slips, names, phone or account numbers. Test data is invented.
- Before a commit: `make test` in `api/` (with `TEST_POSTGRES_URL`), `npm run build && npm run typecheck` in `web/`.
