# Releasing Lens

A release has a build for each kind of Mac, `notes.json` with what changed, `SHA256SUMS` with their checksums, and `SHA256SUMS.sig`, the signature of that list. GitHub builds and signs it. No key is on anybody's computer.

## Once for the repository

An administrator of the repository runs this, with `gh` signed in:

```sh
go run ./internal/release/setup breferrari/lens          # only says what it would do
go run ./internal/release/setup -apply breferrari/lens   # does it
```

It makes published releases impossible to change, and lets nobody but an administrator move or delete a tag `v*`. It makes two environments, `release` and `release-backup`, that only a run for such a tag can use, each with a key of its own. The private halves go straight to GitHub, which never shows them again. The public halves go into `internal/release/keys.txt`: **commit that file**, because Lens trusts only the keys in it.

It can run again. What is there already stays.

## A release

It takes two clicks: a merge, and a button.

**1. Merge what it says.** The session that prepares the release makes a pull request with two files, the headline and `CHANGELOG.md`:

```sh
git fetch --tags origin
echo "Lens says what is new" > changes/v1.2.3.headline
go run ./internal/release/changelog v1.2.3
```

[What a release says](#what-a-release-says) explains both. Without this step the release still works, but it has no headline, and `CHANGELOG.md` gets its notes with the next one.

**2. Press the button.** On GitHub: **Actions**, **Bump and release**, **Run workflow**. Choose what goes up: `patch`, `minor` or `major`. It takes the newest release tag, works out the next version, builds it, makes the tag on `main` and starts the release. Without any release yet, every choice gives `v0.1.0`.

With **rehearse** on, it stops after the build: no tag, no release. It cannot try the signature, because only a run for a tag gets the key.

By hand it is a tag, and then the version is yours to choose:

```sh
git fetch origin
git tag v1.2.3 origin/main
git push origin v1.2.3
```

The release workflow runs all checks, builds, signs, and publishes when every file is there. It refuses a commit that is not on `main`, and a key that Lens does not trust. If it failed on the way, run it again.

If the button made the tag but could not start the release, start it: `gh workflow run release.yml --ref v1.2.3`.

## What a release says

A change that a user can see has a note: a file of its own in `changes/`, in the pull request that makes the change. It is one line, the kind and a sentence about what the user sees or can do:

```
New: Lens shows what is new before you update it.
Fixed, needs you: Start Lens again to see it.
```

- The kind is `New`, `Better` or `Fixed`. `needs you` behind it says that the user has to do something themselves. Those come first.
- The sentence fits into two lines of 42 letters, for a phone. It is plain text, without Markdown.
- The name is the task and a few words, `lens-65-changelog.txt`, or only words. Keep it: a note belongs to the first release that has its file, and with a new name it would count as new. The text can be corrected at any time.
- A change without a note is not in the changelog. Nothing checks that.

The headline of a release is one line in `changes/v1.2.3.headline`, with the version that it is for.

From these files, `internal/release/changelog` makes:

- **`CHANGELOG.md`**, with the version that comes next, by the command above. Never edit it by hand. A note that is merged after that is in the release, and gets into this file with the next one.

- **The text of the release on GitHub** and **`notes.json`**, which the release workflow makes itself. `notes.json` has the notes of all versions, so that a Lens that skipped some needs only the newest one. `SHA256SUMS` lists it, so the signature covers it.

Nothing that is written badly stops a release. A note without a kind comes last, under "Also". An empty one is left out, and a long one stays whole. The page of the run says so, and a rehearsal shows it before there is a tag, with the text of the release.

v0.1.0 is from before this and is not in the changelog.

## Who can release

Whoever can write to the repository: with the button, or with a tag. So whoever has such an account can publish a Lens that others trust.

To let each release wait for a yes, add yourself under "Required reviewers" of the environments `release` and `release-backup`, in the settings of the repository. GitHub gives a run the key only after that yes.

## If the first key is lost, or somebody else may have it

Every Lens trusts both keys, so the second one can sign the release that brings a new first key:

1. Make a new first key: `go run ./internal/release/setup -apply -replace release breferrari/lens`. Merge the change to `keys.txt`.
2. Let the second key sign: `gh variable set LENS_RELEASE_ENVIRONMENT --body release-backup`. Make a release.
3. Go back to the first key: `gh variable delete LENS_RELEASE_ENVIRONMENT`.

A Lens from before that release does not know the new key, so it has to be updated to that release first. If somebody else may have the old key, such a Lens still trusts it: say so in the notes of the release.

## What is signed

The line `lens v1.2.3`, then `SHA256SUMS` as it is, with Ed25519. The version is in it so that an old release cannot be passed off as a new one. `internal/release` signs and checks.
