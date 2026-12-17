# Living companion • Windows acceptance

## What was exercised here

Linux x86-64 with Go 1.27.5. Go vet passed for Linux and Windows amd64. Linux race tests covered the model, atlas loader and authenticated transfer including an actual Go to Node loopback exchange. Wine 10 on an isolated 1280×800 X display passed the Windows layout, timing, window lifecycle, storage, simulation, placement, trait, atlas and single-use tests. The Node interoperability test runs on Linux and is skipped in Wine.

Manual Wine smoke testing showed the new character, initial profile migration, tray feeding, fast dragging from (334,227) to (574,398), resizing to 320×240 and a relaunch at the expected adjusted (534,338). A lost release observed in early tests was corrected with a mouse-button check limited to an active press. The final desktop tests passed after the correction. These checks do not establish native compatibility.

## Windows 11 x64 release gate

All items below require native verification. Record the ZIP SHA-256, OS build, CPU/GPU, monitor arrangement and scales, and outcome per item. Save the original profile first. Use a standard account, an editor and a second display. Do not use confidential documents for tests.

1. **Install offline.** Disconnect networking, extract the ZIP and launch TrashPanda.exe. Expect a single raccoon near the cursor display's bottom right, one tray icon, no console, no sign-in and no runtime installation. Launch twice. Verify the second invocation reports an existing instance. No network listener should exist for the desktop process.
2. **Transparency and focus.** Place Pip over a bright editor, then dark wallpaper. Inspect fur outlines for dark fringes, seams or a bounding rectangle. Click transparent corners. The application behind Pip should receive those clicks. Type in the editor for two minutes while Pip moves. Confirm uninterrupted focus. Pet the visible face ten times and drag rapidly over a corner. Check no stuck drag and that the menu still opens.
3. **Motion.** Check idle breathing, ears, nose, paw placement and the tail against docs/motion.mp4. Exercise Offer a snack, Play and petting. Select Lively and observe walking and running in both directions. Increase Sleepiness, watch settling, sleep and wake. Check the tail follows turns and note any foot sliding, clipping, animation pauses or abrupt cuts. Record any action that was not observed. Random selection has no guaranteed deadline.
4. **Sizing and placement.** Cycle 160, 240 and 320 px. Check the feet stay close to the same baseline. Drag ten times between 100% and 150% DPI screens, including one above or left of primary. Check each taskbar edge and negative origins. Disconnect the active monitor while idle, asleep and hidden, then reconnect. The sprite must remain recoverable inside an available work area. Use Bring here from the tray. Test topmost both ways against an ordinary window.
5. **Interruption controls.** Exercise Pause for 60 seconds. Check that dragging works but animation freezes. Hide and restore, enter and leave Focus while paused, then resume. Quiet should prevent travel for ten minutes. Repeat with mischief None. Check combined settings, native menu access through Win+B, magnification and screen reader labels. Try a fullscreen application and document any obstruction.
6. **Persistence.** Save the profile, change both traits, topmost, size, quiet and position. Exit and restart. Confirm changes and stable ID. Restart Explorer, check the tray returns, then suspend and resume Windows. Exit from the tray and check Task Manager for termination. Restore a profile from the original preview without Width and verify a default 240 px width. With a backup available test damaged JSON, verify a warning and preservation, then restore the backup.
7. **Resources.** Sample Task Manager or Performance Monitor every five seconds over ten minutes with active animation, then five minutes paused. Proposed targets are under 1% average total CPU, under 80 MiB private working set after warm-up and no sustained GDI growth. Capture peaks on pose changes and check hidden or paused animation work stops. Record actual numbers before making efficiency claims.
8. **Optional pairing.** Reconnect only to a trusted LAN. Follow mobile/README.md with the phone. Verify Pair.exe closes after a valid pull or 120 seconds. Verify a second use fails, mobile changes stay local, desktop state stays intact and no companion secrets appear in the request URL. The helper displays a sensitive one-time token. Keep it out of screenshots and logs.

## Repeatable Windows run

Keep the ZIP and SHA256SUMS.txt in the same download folder. Open PowerShell there. Before extracting, run the following and compare the 64 digits to the matching entry. Stop on a mismatch. Use an approved local execution policy and inspect the script first.

```powershell
Get-FileHash .\Trash-Panda-Windows-x64.zip -Algorithm SHA256
Get-Content .\SHA256SUMS.txt
Expand-Archive .\Trash-Panda-Windows-x64.zip -DestinationPath .\PandaTrial
Set-Location .\PandaTrial
.\tools\Test-Windows.ps1 -Archive ..\Trash-Panda-Windows-x64.zip -Manifest ..\SHA256SUMS.txt
.\TrashPanda.exe
```

After warm-up run `.\tools\Test-Windows.ps1 -Seconds 600`. Pause via the tray, then run `.\tools\Test-Windows.ps1 -Seconds 300`. Each command prints a timestamped CSV path under the current user's temporary folder. The CSV records total-system CPU share, working set, private bytes and process handle count. Use Task Manager for private working set and GDI counts. Neither private bytes nor the total handle count is a substitute. Exit via the tray after both samples.

Contributors can instead use a clean source checkout with x64 Go 1.27.5. Run `.\tools\Test-Windows.ps1 -Build` for non-interactive tests and the two binaries in dist. Close any existing Pip instance and repeat with `-Build -Interactive` in a normal signed-in desktop session to exercise the temporary window and tray. Keep the pointer still while the test runs. CI omits the interactive switch. A GUI smoke test does not replace the manual checks.
