# Trash Panda on a phone

This is a local Expo SDK 58 project. The mobile ZIP contains source and all 15 atlases. Use Node 24 LTS with npm. In the folder containing package.json run

```sh
npm ci
npm test
npx expo install --check
npx expo start --lan
```

On a trusted network, connect the computer and phone to the same Wi-Fi. Install an [Expo Go release compatible with SDK 58](https://expo.dev/go). Scan Metro's QR using Expo Go on Android or the system camera on iOS. Accept the development session. Initial dependencies and Expo Go installation need internet access. The development client needs the Metro server for loading the project. A packaged build includes local assets.

If the installed Expo Go version cannot run SDK 58, build locally using `npx expo run:android` with Android Studio and a configured SDK, or `npx expo run:ios` on macOS with Xcode and signing as needed. Use a clean working copy for native generation. Check [Expo setup](https://docs.expo.dev/get-started/set-up-your-environment/). The command `npx expo export --platform all` verifies JS and asset bundling. It does not produce a signed APK or IPA.

## Phone acceptance

- Watch two complete idle cycles. Confirm no adjacent sprite appears or black rectangle surrounds Pip. Tap the animal and try Pet, Feed and Play. Check the matching pose and mood.
- Edit the name, cycle both traits and enable Quiet. The animal should stay in the resting and breathing cycle between interactions. Relaunch and check all changes survive. Storage is app-local plaintext. Deleting app data removes it.
- Background and resume. Test small and large screens, portrait layout, text scaling, screen reader labels and camera permission denial.
- For pairing, first run TrashPanda.exe on Windows. Run Pair.exe from a private terminal. If multiple adapters exist supply the PC Wi-Fi IPv4 as an argument, for example `Pair.exe 192.168.1.20`. Use only a trusted network with local traffic permitted. Never expose the port publicly.
- Inside Trash Panda choose Scan invitation and point the phone at **Pair.exe's QR**, separate from the Expo launch QR. Alternatively enter its entire tp1 token. Confirm the proposed import. Verify the desktop name and both traits appear, quiet mode stays local and the invitation no longer works. Test cancellation, expiry, changed key, Wi-Fi loss and a new invitation.
- The transfer uses encrypted messages over local HTTP. OS transport policy, restricted local network permissions, client isolation and firewalls can block it, particularly in a stock Expo Go client. Keep OS protections in place. No persistent device trust is stored. See the full project's docs/protocol.md.

Mobile features have bundle and automated logic checks. Actual devices are still required for display, camera and networking acceptance.

## Physical phones

Use the mobile archive with Node 24 on the development computer. Unzip it, enter mobile, and run the three validation commands above before starting Metro. Use a disposable profile. Keep the phone and development computer on the same trusted Wi-Fi, with device-to-device access. The console may show two different QR codes during testing. The Metro code opens the app. Only scan the Pair.exe invitation from inside the app.

### Android

1. Install the matching Expo Go client from the official Expo distribution. Open Expo Go, choose Scan QR code and scan the terminal's Metro code. If prompted, permit camera access for this scan.
2. If Expo Go cannot run SDK 58, use a fresh copy, Android Studio and the SDK required by Expo. Enable developer options and USB debugging on a test handset, connect with a data cable and approve only your own computer. Confirm the serial appears as device in `adb devices`. Run `npx expo run:android --device` and select the handset. Disable debugging after testing.
3. Test the system Back gesture, TalkBack and enlarged text. Deny camera access inside the app and try manual token entry. Test after force stop, relaunch and loss of Wi-Fi. Some Android builds disallow local HTTP. Record this as blocked instead of weakening cleartext policy.

### iPhone

1. Install Expo Go from the App Store, scan the Metro QR with the iPhone Camera app and open the link. Permit local network access if requested. If the installed SDK differs, use a compatible local Xcode build. Apple limits the versions available through the store.
2. For a native development build use a Mac with Xcode, select a development signing team, connect the phone with a data cable and trust only that Mac. Enable Developer Mode when required by iOS. Run `npx expo run:ios --device` in a clean project copy. Select the physical iPhone. Signing or bundle identifier conflicts must be handled in the local development project.
3. Verify safe areas, software keyboard dismissal, VoiceOver and Dynamic Type. Verify denial and regrant of Camera and Local Network permissions. Test app switching, lock/unlock and relaunch after a force quit. No microphone permission should be necessary.

For a separate offline launch check use a locally built release configuration with bundled JS and assets, after the normal signing and development setup. Do not distribute a debug build. Check launch in airplane mode after fully closing the app. A live Metro connection is not evidence of offline readiness. Record results using docs/devices.md in the archive.
