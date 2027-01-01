# Releases and versioning

## Version number

`MAJOR.MINOR.PATCH`, the number is a promise to the user who updates.

- **MAJOR**: breaking change, e.g. a database migration that cannot be undone or a removed feature.
- **MINOR**: new feature, backward-compatible (a `feat` in the release).
- **PATCH**: bug fix only (`fix`, `build`), nothing new for the user.
- When unsure, ask the user. The user decides the number (once a `feat` shipped as patch `v0.14.1` on request).

## Release checklist

A release is made only when the user asks. The tag is the source of truth, nothing hand-edits a version.

1. After any direct push to `main`, check it is green (`gh run list --branch main --limit 3`). `scripts/release-prepare` checks it again. A merge by the auto-merge bot (Dependabot) pushes with `GITHUB_TOKEN` and starts no CI on `main`: `release-prepare` then fails with "kein Lauf gefunden". Push a small `docs` or `chore` commit to `main` so CI runs on the head, then continue.
2. Look at the commits since the last tag (`git log --oneline <last tag>..main`), propose the version.
3. Compare `GLOSSARY.md`, `README.md` and the files directly in `docs/` (`berechnung.md`, `csv.md`, also ones added later) with the current implementation. Read them in full, also passages no commit touched: a sentence can be outdated while every word in it is still current, so a search for old terms misses it. Commit fixes as `docs`, push with `git push origin HEAD:main` and wait for `main` to be green. With nothing to fix, say so.
4. README screenshots are renewed here and only here, they are slow and cost tokens. If the commits since the last tag change something a user sees in the app, run `scripts/screenshots`, commit `docs/screenshots` as `docs(readme)`, push with `git push origin HEAD:main` and wait for `main` to be green. With nothing visible changed, skip this step and say so.
5. If the release has big news, write the block **Die größten Neuerungen** first (`changelog.md`) and commit it. Prepare the changelog with `scripts/release-prepare vX.Y.Z --dry-run`, check the shown section and the version hint with the user, then run it without `--dry-run`. It checks that `main` is clean, current and green, runs `scripts/check`, moves `.changelog/unreleased.md` into `CHANGELOG.md` as `## vX.Y.Z - YYYY-MM-DD` (empty sections left out, the collective lines for refactorings and Dependabot added), empties `unreleased.md`, commits as `docs` and sets the tag locally (by hand: `git tag -a vX.Y.Z -m "vX.Y.Z"`). It never pushes. Push the commit with `git push origin HEAD:main`, `main` must be green again before the tag goes out.
6. Once `main` is green again, push the tag with exactly `git push origin vX.Y.Z`, as its own call (the guard allows only that form). If the guard blocks it anyway, the user pushes it with `! git push origin vX.Y.Z`. A plain push sends no tags.
7. Wait for `release.yml` and `ha-addon.yml` (background `until` loop, no sleep chains). `release.yml` fails at the start if `CHANGELOG.md` has no `## vX.Y.Z` entry.
8. Verify and report:
   - release notes on GitHub (the section of this version, the last line `Alle Änderungen im Vergleich: vA...vB`)
   - `larknafets/ha-addons` `nebenkostenrechner/config.yaml` shows `version: "X.Y.Z"` (mirrored by the bot)
   - image `ghcr.io/larknafets/nebenkostenrechner:X.Y.Z` exists, `Validate Add-ons` in `ha-addons` is green
9. Remind the user: back up the database before updating. Never claim a check ran that did not.

A wrong tag that is not pushed yet is deleted locally (`git tag -d`). A pushed tag is never moved without asking.

## Channels: release and nightly

- **Release** is a tag `v*`: `release.yml` builds the image and creates the GitHub release from `CHANGELOG.md`, `ha-addon.yml` mirrors the version into `larknafets/ha-addons`, folder `nebenkostenrechner`.
- **Nightly** is `main` from the last night: `nightly.yml` (02:17 UTC, skipped without a commit in the last 24 hours, or started by hand for any branch) pushes the image tags `nightly` and `nightly.YYYYMMDD-<sha7>` and writes the dated version into `larknafets/ha-addons`, folder `nebenkostenrechner-nightly`. Only the newest 7 dated images are kept.
- No separate nightly or release branch: `main` is the nightly, a tag is the release.
- The nightly add-on has its own slug and its own data.

Changelog rules and release notes: `changelog.md`.
