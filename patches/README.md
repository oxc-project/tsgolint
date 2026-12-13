# Patches

`0008-fix-checker-skip-import-helpers-for-files-without-a-.patch` fixes a nil
pointer panic in the checker. The program adds the synthetic `tslib` import using
each file's own compiler options, but the checker decides whether helpers are
needed using the program's options. A source file from a referenced project that
does not set `importHelpers` has no helpers import, so the checker now treats its
helpers module as unknown instead of resolving a nil specifier. See
[#1289](https://github.com/oxc-project/tsgolint/issues/1289).

`0007-perf-batch-selected-file-declaration-diagnostics.patch` adds a compiler API
for collecting declaration diagnostics for selected files after semantic checking.
It runs one task per compiler-owned checker without holding the checker mutex,
which declaration emit resolvers acquire internally. External checker pools retain
sequential collection. TSGolint calls this API only when type checking and
declaration output are enabled.

`0006-perf-add-opt-in-node-count-checker-assignment.patch` enables descending
node-count round-robin assignment only when `OXLINT_TSGOLINT_CHECKER_SCHEDULING=sorted`.
It sorts a stable copy of the program files, including declarations, before
associating them with checkers. Program order is unchanged, and single-checker
pools skip sorting. All other values retain the original assignment. See the
[checker scheduling options](https://github.com/oxc-project/tsgolint/pull/1240).

These patches do not change the behavior of typescript-go.
The main purpose of the patches is to tune tsgo performance a bit.

Module resolution caching is tracked [here](https://github.com/microsoft/typescript-go/issues/673).

TODO: propose upstreaming other patches

TODO: right now patches are created via `git format-patch` and applied via `git am`.
We should probably use something like [this](https://github.com/pulumi/ci-mgmt/blob/d98489a822ebd290978a238d54c1d32e4aaca208/provider-ci/internal/pkg/templates/base/scripts/upstream.sh) or [this](https://github.com/microsoft/go-infra/tree/9ac588cb17d2f3713c37efe33babe37f2f4d625f/cmd/git-go-patch).
