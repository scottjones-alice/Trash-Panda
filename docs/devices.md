# Physical testing record

Copy this sheet for each run. Record PASS, FAIL, BLOCKED or N/A with evidence per line. All native gates are open. A build, emulator or Wine run cannot close them.

| Run metadata | Record |
|---|---|
| Date, tester initials and run ID | |
| Archive name, SHA-256 and revision | |
| Device model, revision and OS build | |
| Display resolution, DPI and refresh | |
| Expo client, SDK or IDF and build settings | |
| Expected and observed outcome, steps, severity | |
| Evidence location, owner and retest revision | |

Keep invitations, private names, profile IDs, network addresses and unrelated apps out of evidence. Use disposable test data. Back up existing data first. Download the matching archive and checksum file, verify the SHA-256 and keep both together. A checksum detects accidental damage. It does not authenticate the publisher.

## Windows

- [ ] Follow every item in docs/verification.md. Cover offline launch, migration, duplicate instances, input pass-through, both tray paths, pause, quiet, hide, focus, topmost, resizing, interactions, rapid drag, Explorer restart, suspend, backup and removal.
- [ ] Record mixed-DPI and negative-origin monitor evidence, including display removal while hidden. Run ten-minute active and five-minute paused samples. Inspect Task Manager GDI objects separately from total handles.
- [ ] Compare the installed art to docs/motion.mp4 at all three widths. Check moving feet against a fixed guide, actual direction changes, both ears, tail clearance, sleep entry and recovery, and eating forearms. Repeat ten pets during other actions and record any abrupt pose changes.

## Phones — repeat independently for Android and iOS

- [ ] Follow mobile/README.md. Record device, OS, Expo Go or native build and SDK version. Verify all 15 clips load without adjacent cells or empty flashes. Try pet, feed, play, rename, both traits and quiet mode. Confirm persistence after force quit and reboot.
- [ ] Test portrait layout, increased text, TalkBack or VoiceOver, background/foreground, power saver, screen lock, camera permission denial and manual entry. Check a small and large phone when available.
- [ ] Observe at least 15 minutes of animation and five minutes backgrounded. Record stalls, heat, battery drop and any crashes. Verify a standalone development build with bundled assets offline. Metro-dependent launch is a separate case.
- [ ] Perform the LAN matrix below, then test local edits without the PC and verify no background sync. Remove test data only after evidence is saved.

## Trusted LAN matrix — repeat with each phone

- [ ] Confirm no listener before Pair.exe. Start the helper on the Wi-Fi interface. Verify matching identity and traits after confirmation, preservation of local quiet setting and shutdown of the helper. Confirm a second use fails.
- [ ] Test cancellation before import, 120-second expiry, wrong key, malformed invitation, disallowed address, camera denied, Wi-Fi interrupted, client isolation and a new invitation after failure. No failed attempt should replace local data.
- [ ] Verify refreshing requires a new invitation and overwrites mobile identity fields only after approval. Check no keys in URLs, analytics or saved app settings. Treat terminal QR output as a secret.

## ESP32-S3

- [ ] Follow docs/hardware.md for the Waveshare trial. Verify exact SKU, factory backup, serial, RGB, capacitive touch, storage, heap, PSRAM and ten boots. Mark application tests blocked until the panel adapter exists.
- [ ] Run the host decoder test in firmware/README.md. Verify frame counts and packet corruption rejection before integrating. After porting, record timed load trials and power cycles. Keep unsupported radios disabled until a reviewed implementation exists.

## Exit gate

No unexplained data loss, captured input, unsafe network exposure, inaccessible tray, missing device recovery or repeatable crash. File defects with one reproducible scenario each. Retest fixes on the affected revision. Record visual approval separately from technical checks.
