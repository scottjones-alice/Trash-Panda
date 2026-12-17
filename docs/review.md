# Development review and publication

Review the local branch review/device-testing against main. The original companion/living branch retains the incremental development history. The review branch presents the same final files in a single commit with neutral metadata. Use only the review branch for a proposed public PR. Check the diff against current main before publication. No remote changes are required to reproduce builds.

## Review priorities

1. Check the Go model, stride limits, tray lifecycle, capture and mixed-monitor recovery. Run tools/Test-Windows.ps1 and the native checklist.
2. Compare docs/motion.mp4 and docs/poses.png to the actual client. art/rig.cpp is the artwork source. The extra turn sheet is desktop-only.
3. Check cmd/pair and mobile/sync.cjs against docs/protocol.md. Invitations are secrets. Keep log captures and user profiles out of source control.
4. Review mobile/README.md and docs/hardware.md before touching hardware. The generic ESP32 build is intentionally excluded from public flash images.

## Automation

.github/workflows/dev.yml has five jobs. PRs and pushes to main, companion/** and review/** validate Windows, Expo and the generic ESP32-S3 project. After all three succeed, the packaging job verifies four archives and publishes a device-builds Actions artifact for 14 days. A normal PR or branch push cannot publish a GitHub Release. Manual dispatch is available once the workflow exists on the default branch.

Only an explicitly authorised push of a dev-* tag creates a GitHub prerelease. Restrict those tags to trusted maintainers using a GitHub ruleset before releasing. The publishing job alone has contents write, uses the existing tag and verifies the downloaded hashes without executing any archive contents. Require a separate approval decision before pushing the review branch, creating a PR, merging or publishing a tag. No workflow has run on GitHub yet.

For a local package, build both x64 binaries into dist, run `python firmware/pack.py dist/pip.tpa` with Python 3.12 and Pillow, then `python tools/package.py` at the root of a clean Git checkout. It reads tracked paths and only three explicit build inputs. Check with `cd dist && sha256sum -c SHA256SUMS.txt`. Local packages are unsigned. Hashes are per build. The firmware package contains sources and a reduced animation pack. The mobile package is a ready-to-run Expo project. Neither is an installable app-store image.
