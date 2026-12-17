# Patches

`0002-patch-expose-more-functions-via-the-shim-with-type-f.patch` wraps TypeScript's
config registry for single-run project discovery. It creates a snapshot from the
provided file system without editor overlays and exposes the three config lookups
used by TSGolint without exporting the compiler's internal builder types.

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

These patches adapt the native TypeScript compiler for TSGolint and tune tsgo performance.

TODO: propose upstreaming other patches

TODO: right now patches are created via `git format-patch` and applied via `git am`.
We should probably use something like [this](https://github.com/pulumi/ci-mgmt/blob/d98489a822ebd290978a238d54c1d32e4aaca208/provider-ci/internal/pkg/templates/base/scripts/upstream.sh) or [this](https://github.com/microsoft/go-infra/tree/9ac588cb17d2f3713c37efe33babe37f2f4d625f/cmd/git-go-patch).
