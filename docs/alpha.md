## Trash Panda v0.1.0-alpha.1

Early device testing preview from the unmerged review branch. Verify the downloaded ZIP against SHA256SUMS.txt before extracting.

- **Windows x64** contains the unsigned TrashPanda.exe companion and optional Pair.exe helper. Native Windows desktop acceptance is pending, including mixed-DPI monitors, pointer transparency, tray recovery and resource measurements.
- **Expo** contains the Android and iOS source project and bundled artwork. Use Node 24, npm ci and a compatible Expo SDK 58 client. No signed APK or IPA is included. Real phone animation, permissions, offline use and camera-based pairing are unverified.
- **ESP32-S3** contains the generic serial smoke project and animation pack. No board has been flashed or tested. The Waveshare 25948 still needs an RGB display, touch and PSRAM adapter. **Do not flash the generic DevKitC settings onto the Waveshare.**
- **Source** contains the complete tracked project, renderer, checks and test guides.

The optional LAN prototype imports a single encrypted identity and trait snapshot. Use a trusted private network, keep the invitation secret and expect no continuous sync. Desktop-to-phone transfer on physical hardware is unverified. Use docs/devices.md in the archives to record results. Back up existing profiles first.
