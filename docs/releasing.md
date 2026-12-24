# Releasing Lens

A release has a build for each kind of Mac, `SHA256SUMS` with their checksums, and `SHA256SUMS.sig`, the signature of that list. GitHub builds and signs it. No key is on anybody's computer.

## Once for the repository

An administrator of the repository runs this, with `gh` signed in:

```sh
go run ./internal/release/setup breferrari/lens          # only says what it would do
go run ./internal/release/setup -apply breferrari/lens   # does it
```

It makes published releases impossible to change, and lets only administrators make a tag `v*`. It makes two environments, `release` and `release-backup`, that only a run for such a tag can use, each with a key of its own. The private halves go straight to GitHub, which never shows them again. The public halves go into `internal/release/keys.txt`: **commit that file**, because Lens trusts only the keys in it.

It can run again. What is there already stays.

## A release

```sh
git fetch origin
git tag v1.2.3 origin/main
git push origin v1.2.3
```

The workflow runs all checks, builds, signs, and publishes when every file is there. It refuses a commit that is not on `main`, and a key that Lens does not trust. If it failed on the way, run it again.

An administrator can do all of this, so whoever has that account can publish a Lens that others trust.

## If the first key is lost, or somebody else may have it

Every Lens trusts both keys, so the second one can sign the release that brings a new first key:

1. Make a new first key: `go run ./internal/release/setup -apply -replace release breferrari/lens`. Merge the change to `keys.txt`.
2. Let the second key sign: `gh variable set LENS_RELEASE_ENVIRONMENT --body release-backup`. Make a release.
3. Go back to the first key: `gh variable delete LENS_RELEASE_ENVIRONMENT`.

A Lens from before that release does not know the new key, so it has to be updated to that release first. If somebody else may have the old key, such a Lens still trusts it: say so in the notes of the release.

## What is signed

The line `lens v1.2.3`, then `SHA256SUMS` as it is, with Ed25519. The version is in it so that an old release cannot be passed off as a new one. `internal/release` signs and checks.
