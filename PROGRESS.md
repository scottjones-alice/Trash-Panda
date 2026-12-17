# Roadmap and handoff

1. [x] Discovery and boundaries. See CONTEXT.md and docs/adr.
2. [x] Offline model. Same seed and inputs produce the same actions. Settings survive restart. Missing screens recover inside a work area.
3. [x] Artwork after model. Distinct idle, walk, sleep and pet frames with transparent margins and mirrored movement.
4. [x] Windows host after 2–3. Cross-build a GUI executable. Exercise click, drag, tray and interruption controls under Wine. Native monitor changes remain in gate 5.
5. [ ] Windows milestone after 4. Pass native checklist, package portable build and review resource measurements.
6. [ ] First substantial public release after 5. Demonstrate a retained interaction, evolving preference and collectible across restart. Verify export, restore and deletion offline. Six months away incurs zero loss.
7. [ ] Connected devices after 6. Pair two devices, converge after disconnected edits, demonstrate independent presence and an explicit travel round trip. Test a home on real hardware before claiming support.

## Discovery resolutions
Round 1 confirms one named original raccoon initially, future designs, accessories and possibly species. Companion, optional virtual pet and assistant coexist. No mandatory care, guilt, input interference, real icon theft or file manipulation. Later explore virtual collecting, a home, edge climbing, music reactions and permission-based integrations.

Rounds 2–8 use reversible defaults. Short autonomous strolls near a user-selected anchor preserve placement. Clicking pets, dragging moves. Quiet suppresses walking, focus hides until resumed, pause freezes. Owner choices outrank traits. No ambient monitoring. Offline absence freezes progression. Name and trait editing can use the local profile initially. Full backup ownership includes permanent local deletion. Future travel and evolving traits are explicit requirements. No AI or always-on sync. The later preview adds manual snapshot import.

## Current handoff

Windows x64 preview packaged locally. Automated checks and Wine smoke tests passed. Next run the [native checklist](docs/verification.md) before release. Fix failures and record real resource numbers. No push, merge, hosted service or hardware integration. The current portable settings file provides manual backup and restore. Mobile supports one-way import. Learning, memories and ongoing sync are pending.

## Living companion milestone
- [x] Generated 15 clips and 450 transparent frames from an original articulated fur rig. Shared Windows and Expo atlases.
- [x] Added 160/240/320 px widths, sleep transitions, running, feeding and play. Initial Windows host tests passed on Wine.
- [x] Expo Android and iOS bundle exports. Added local mood, preferences, petting and food.
- [x] Single-use LAN snapshot from Go to JavaScript with authenticated encryption and one-use guard. Tested via loopback.
- [x] ESP32-S3 core, RGB565 packaging and host tests over all 225 reduced frames.
- [ ] Native Windows, real phone pairing and board acceptance. Confirm performance, anatomical polish and animation timing on devices before wider release.

### Validation update
ESP32-S3 generic serial smoke image cross-built with PlatformIO 6.2.0 and ESP-IDF 5.1.1. The C core and all reduced frames passed host checks with AddressSanitizer and UndefinedBehaviorSanitizer. No firmware was flashed. The previous Windows preview evidence is superseded by docs/verification.md. Next run that checklist and mobile/README.md on physical devices. The purchase and bench sequence is in firmware/README.md.

## Device readiness
- [x] Review workflow, gated prerelease and local ZIP/checksum pipeline. Actionlint validated the workflow. GitHub-hosted execution is pending publication.
- [x] Native Windows script syntax checked. Separate automated desktop test, resource sampler and manual checklist.
- [x] Revised facial proportions, limb articulation, gait, resting boundaries and desktop turn. 15 common actions plus a separate turn. Revalidate subjective motion on devices.
- [x] Android and iOS JS exports and physical test procedures. Source package for Expo Go. No signed installers.
- [x] Vendor SKU and throughput review. Prefer Waveshare 25948 for testing. Updated 2,444,162-byte pack and ESP32-S3 generic build verified.
- [ ] GitHub publication, hosted CI, native Windows, phone testing, RGB board adapter, panel and touch acceptance. See docs/devices.md.
