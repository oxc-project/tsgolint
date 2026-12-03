---
name: tsgolint-update-typescript-go
description: "Update the `typescript` submodule in the `oxc-project/tsgolint` repository, regenerate the full `patches/*.patch` series against the new upstream base, regenerate shims, open a PR, and watch CI to completion. Use when working on routine TypeScript bump PRs for TSGolint or when repeating the same workflow as prior submodule update PRs."
---

# Update TypeScript

Use this workflow for the standard TSGolint `typescript` refresh.

## Workflow

1. Inspect the last successful submodule-update PR in the repo history.

Use it to mirror the expected shape of the change:

- advance the root `typescript` gitlink to a real upstream `microsoft/TypeScript` commit
- rebase and re-export the full `patches/*.patch` series onto that upstream base
- regenerate shims from the patched compiler
- make any small TSGolint compatibility fix required by upstream API drift
- open a PR titled `chore: update TypeScript submodule`
- wait for CI to finish and report the result

2. Fetch the latest `microsoft/TypeScript` upstream state.

Check the current root gitlink and the current checkout inside `typescript/` separately.
The submodule checkout may temporarily sit on a patched local branch while you refresh the patch series, but the final root gitlink committed in TSGolint should point at the upstream base commit, not at a local patched commit.

3. Rebuild the patch stack on top of the new upstream base.

Inside `typescript/`:

- create a temporary branch from the target upstream commit
- replay `../patches/*.patch` with `git am --3way --no-gpg-sign`
- remember that the Go module and patched sources live under `tsc/`
- resolve drift in the submodule if upstream moved APIs or signatures
- continue until the full patch stack applies cleanly

If a patch fails, preserve its intent while adapting it to the new upstream files.
Fetch history as needed if the shallow checkout lacks a blob required for three-way replay.

4. Re-export the entire patch series for every gitlink bump, even when all existing patches replay cleanly.

Set `patch_output_dir` to an empty directory outside `patches/` and `upstream_base` to the new upstream commit. Run the export from inside `typescript/`.

```sh
git format-patch --no-signature --output-directory "$patch_output_dir" "$upstream_base"..HEAD
```

Replace the files in `patches/` with the exported series, removing any superseded patch files.
Keep the existing numbering and filenames when possible.

5. Regenerate shims from the patched compiler.

From the TSGolint root, run `just shim` and make any small call-site changes needed for upstream API changes.

6. Verify using the same model as CI.

Replay the exported series with `git am --3way --no-gpg-sign` in a fresh depth-one checkout of the new upstream commit.
This verifies that the patches apply with the objects available in CI.
Use `.github/actions/setup/action.yml` as the reference for copying collections before running the CI Go tests against the patched state.

7. Prepare the final root repo state.

Before committing in TSGolint:

- set the root `typescript` gitlink to the upstream commit being adopted
- stage the gitlink, re-exported patches, shim changes, and any compatibility fixes for the same commit
- do not commit unrelated local workspace changes

8. Create and monitor the PR.

Push a branch on `origin`, open a PR against `main`, and watch the checks until they finish.
For this repo, the relevant PR checks usually include:

- `test-go`
- `test-e2e`
- `lint`
- `autofix`
- `check-schemas`
- `test-windows` may be skipped on PRs

If GitHub exposes Actions runs instead of classic statuses, query the check runs for the PR head SHA and wait until all required checks are completed.

## Guardrails

- Never commit a root gitlink pointing at a local-only patched `typescript` commit.
- Never discard unrelated root worktree changes unless the user explicitly asks.
- Treat the previous successful `chore: update TypeScript submodule` PR as the template for branch name, commit message, PR title, and expected diff shape.
- If CI is red, inspect the failing job before changing anything. Prefer a minimal follow-up fix over speculative refactors.
