# Trash Panda

**One companion. Every device. Endless mischief.**

[Motion study](docs/motion.mp4) · [All 15 poses](docs/poses.png) · [Windows acceptance](docs/verification.md) · [Mobile](mobile/README.md) · [ESP32-S3](firmware/README.md)

Meet Pip, an original animated raccoon with a ringed tail and a procedural fur coat. This is a portable, offline engineering preview targeting Windows 11 x64. Native Windows acceptance is pending. There is no installer, sign-in, service, web runtime or AI requirement.

## Device testing

[All device checks](docs/devices.md) · [Waveshare selection](docs/hardware.md) · [CI and release procedure](docs/review.md)

Start with the Windows ZIP. The mobile and firmware archives are development projects. Hardware support is pending the physical checklist.

## Start

1. Extract the entire Windows ZIP to a writable folder, for example under Documents.
2. Run TrashPanda.exe as a normal user. The preview is unsigned. Follow your security policies if Windows blocks it. You can also build from reviewed source below.
3. Look near the bottom right of the display containing the mouse pointer. On later launches Pip remembers the last place you dropped them. Look in the notification area's hidden icons for the raccoon.

Click Pip to pet them or wake them from sleep. Drag to set a new home position, including on a different monitor. Walking stays on that display. Right-click Pip or click the tray icon to open the native menu.

| Control | Effect |
|---|---|
| Offer a snack and Play | Trigger eating or playful reactions while visible and unpaused. |
| Size | Cycle 160, 240 and 320 physical pixels wide. |
| Pause | Freeze behaviour and animation. Dragging still works. Toggle to resume. |
| Hide | Remove the window until toggled. Hidden companions conserve resources by suspending animation and behaviour. |
| Focus | Hide and pause, preserving previous hide and pause selections. Toggle from the tray to return. |
| Quiet | Prevent walking while keeping idle, sleep and petting. |
| Always on top | Toggle above ordinary windows. Exclusive fullscreen and protected screens are outside this guarantee. |
| Mischief | None stops walks. Gentle and Lively allow excursions up to 120 and 240 pixels from the anchor. |
| Curiosity and Sleepiness | Cycle inclinations through 20, 50 and 80 percent. These influence decisions, not direct probabilities. |
| Bring here | Reveal Pip near the menu location, clear focus and hide, and keep any explicit pause. |
| Exit | Stop the process. |

Pause, hide and focus apply for the session. Size, position, traits, quiet, mischief and topmost preference persist. The selected width stays fixed across displays. The sprite can appear smaller on dense displays.

## Your data

Exit before editing or copying `%LOCALAPPDATA%\TrashPanda\profile.json`. Change Friend.Name in a text editor to rename Pip in the tray tooltip. Keep the JSON valid and leave ID and Version intact. Back up this file to a private location. Restore by copying it back with the application closed. A malformed profile can block launch. Move it aside to start fresh or restore a known good copy. A fresh profile generates a new identity.

To uninstall, exit and remove the extracted folder. To delete local companion data too, delete the TrashPanda folder under LocalAppData and any backups you made. No automatic startup, keyboard hooks, analytics or remote storage. Only the optional Pair.exe helper listens on the network. It sends a one-time identity and trait snapshot. See [pairing](docs/protocol.md). The profile is plaintext and intended for a single Windows user.

## Build and test

Use a supported Go release (module minimum 1.26, verified with Go 1.27.5). From the repository root in x64 Windows PowerShell run

```powershell
go mod download
go test ./...
go vet ./...
go build -trimpath -ldflags="-H windowsgui -s -w" -o TrashPanda.exe ./cmd/trashpanda
go build -trimpath -ldflags="-s -w" -o Pair.exe ./cmd/pair
.\TrashPanda.exe
```

For an interactive integration test, exit the application first. The test creates a temporary profile and briefly shows a window and tray icon.

```powershell
$env:PANDA_DESKTOP_TEST = "1"
go test -count=1 -timeout 25s -v ./cmd/trashpanda
Remove-Item Env:PANDA_DESKTOP_TEST
```

Cross-build from Linux with `GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-H windowsgui -s -w" -o TrashPanda.exe ./cmd/trashpanda`. Run portable tests with `go test ./...`. Run npm ci in mobile first for the optional PANDA_INTEROP=1 test. Go modules are pinned. Rebuild the artwork only when changing the rig. See [asset generation and provenance](docs/adr/004-rig.md).

## Contributing

Keep behaviour deterministic in internal/panda. Windows API calls belong in cmd/trashpanda. Include regression tests for rule changes and describe any native checks performed. Original code and artwork are MIT licensed. See THIRD_PARTY.txt for the Windows dependency notices. Mobile dependencies retain their own licences.

See [vocabulary](CONTEXT.md), [progress](PROGRESS.md), [decisions](docs/adr) and [verification](docs/verification.md). Future goals include personality development, meaningful memories, progression, voluntary care, device travel, optional assistance and other platforms.
