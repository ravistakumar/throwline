# Releasing throwline

For the maintainer. No release has been made yet; this is the procedure for the first one and the
ones after it.

A release is a tag `vX.Y.Z` on a commit of `main`. Pushing the tag starts
[.github/workflows/release.yml](../.github/workflows/release.yml), which:

1. runs the CI checks again on Linux and macOS (`make check` and `scripts/e2e.sh`);
2. refuses a tag whose commit is not on `main`, and a tag with no section in `CHANGELOG.md`;
3. builds the archives with [scripts/dist.sh](../scripts/dist.sh), checks their sums, and checks
   that the binary for the build machine's own system reports the tag as its version;
4. creates a **draft** release with the archives, `SHA256SUMS` and the tag's `CHANGELOG.md` section
   as its notes.

Nothing is published until you publish the draft. The workflow never pushes, tags or marks a
release as latest.

Versions follow [Semantic Versioning](https://semver.org/): `vX.Y.Z`, or `vX.Y.Z-suffix` (for
example `v0.1.0-rc.1`) for a pre-release, which the workflow marks as one. The workflow and
`scripts/dist.sh` accept nothing else.

## Where the version comes from

`throwline version` prints the version in Go's build information. `go build` takes it from the git
tag on the commit it builds (Go 1.24 and later), so a build of a clean checkout of `v0.1.0` says
`throwline v0.1.0`, and `go install github.com/ravistakumar/throwline/cmd/throwline@v0.1.0` gives the
same. A build anywhere else reports a pseudo-version such as `v0.0.0-<date>-<commit>`, with `+dirty`
when files are changed or untracked, or `dev` when there is no build information. There is no
version string in the code to update.

## A trial run

Before the first release, and whenever the workflow or `scripts/dist.sh` has changed, try it with a
pre-release tag, which needs no changelog commit:

```sh
git switch main && git pull --ff-only     # main, green in CI
git tag -a v0.1.0-rc.1 -m "throwline v0.1.0-rc.1 (trial)"
git push origin v0.1.0-rc.1
```

A pre-release tag whose version has no heading of its own in `CHANGELOG.md` takes the
`## [Unreleased]` section as its notes, and that section must not be empty. Check the draft as in
step 6 below, then delete the draft (Releases, the draft, "Delete") and the tag:

```sh
git push origin :refs/tags/v0.1.0-rc.1
git tag -d v0.1.0-rc.1
```

If the trial fails, fix it and try `-rc.2`. Never reuse a pre-release tag once it has been pushed.

## Steps

1. **Check that `main` is green** in CI on macOS and Linux, and that your checkout is `main` at the
   commit CI tested: `git switch main && git pull --ff-only`.
2. **Write the release notes.** In `CHANGELOG.md`, add a heading for the version (without the `v`)
   and today's date under `## [Unreleased]`, and move the entries under it:

   ```markdown
   ## [Unreleased]

   ## [0.1.0] - 2027-01-15

   ### Added
   ...
   ```

   Keep `## [Unreleased]`, empty, for what comes next. The draft's notes are everything between
   `## [0.1.0] ...` and the next `## ` heading, published as written, so read the section as a
   stranger would.
3. **Get that commit onto `main`.** If `main` is protected, through a pull request:

   ```sh
   git switch -c changelog-0.1.0
   git commit -am "changelog: 0.1.0"
   git push -u origin changelog-0.1.0    # open the pull request; merge it once CI is green
   ```

4. **Tag the commit on `main`, once CI is green on it, and push the tag:**

   ```sh
   git switch main && git pull --ff-only
   git log -1 --oneline                  # the changelog commit, or its merge
   git tag -a v0.1.0 -m "throwline v0.1.0"
   git push origin v0.1.0
   ```

5. **Wait for the Release workflow** (the Actions tab). Each check stops with an error that says what
   is wrong.
6. **Check the draft** (Releases, "Draft"):
   - four archives, `throwline_v0.1.0_{linux,darwin}_{amd64,arm64}.tar.gz`, and `SHA256SUMS`;
   - the notes are the `CHANGELOG.md` section, then a last line naming the Go that built it;
   - optionally, download one archive and `SHA256SUMS`, run
     `shasum -a 256 -c --ignore-missing SHA256SUMS`, unpack the archive, and run
     `./throwline_v0.1.0_darwin_arm64/throwline version`: it prints `throwline v0.1.0`.
7. **Publish** the draft. Whether it is "latest" is your choice when you publish.

If something is wrong after the tag is pushed: delete the draft and the tag
(`git push origin :refs/tags/v0.1.0`, `git tag -d v0.1.0`), fix it on `main`, and tag again. The Go
module proxy may already have recorded the tag (anyone's `go install ...@v0.1.0` does that) and
keeps it for good; if that may have happened, make a new version instead. Once a release is
published, never move its tag.

## Checking the archives locally

```sh
VERSION=v0.0.0-dev sh scripts/dist.sh
cd dist && shasum -a 256 -c SHA256SUMS     # sha256sum -c SHA256SUMS on Linux
```

`scripts/dist.sh` builds throwline for linux/amd64, linux/arm64, darwin/amd64 and darwin/arm64 into
`dist/throwline_<version>_<os>_<arch>.tar.gz` (each holds a folder with `throwline`, `LICENSE`,
`README.md` and `CHANGELOG.md`) and writes `dist/SHA256SUMS`. It replaces earlier archives and
leaves other files in `dist/` alone. It runs the binary for your own machine: when `HEAD` carries
the tag `VERSION` and nothing is changed or untracked, the binary must report that version;
otherwise the script prints what it reports. It refuses a `VERSION` that is not `vX.Y.Z[-suffix]`.
`dist/` is git-ignored; `make clean` removes it.

## Reproducibility

The binaries are built with `-trimpath`, CGO off and `-ldflags "-s -w"`, so the same commit built
with the same Go version gives the same bytes. The release is built with setup-go's newest stable
Go at the moment the workflow runs; the workflow log and the last line of the draft's notes name
it. To rebuild a release's binaries, use that Go.

The archives list their entries in a fixed order, owned by `root` (0), with modes 0755 and 0644 and
every time set to `SOURCE_DATE_EPOCH` (the commit time of `HEAD` unless you set it), in ustar
format, compressed with `gzip -n`. GNU tar and gzip (Linux, as the workflow uses) and bsdtar and
Apple's gzip (macOS) compress differently, so the sums of a Mac build differ from the release's even
when the files inside are the same: compare a release with a build on Linux.

The macOS binaries are not signed or notarized. A browser marks a downloaded archive as quarantined,
and macOS may then refuse to run the binary; download with `curl -LO`, or clear the mark on the
archive after checking its sum: `xattr -d com.apple.quarantine throwline_<version>_darwin_<arch>.tar.gz`.
