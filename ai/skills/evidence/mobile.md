# Capture a mobile app

The rules for every capture are in [SKILL.md](SKILL.md#capture). Mobile web
is under *Web* there.

Capture on the iOS Simulator and the Android emulator by default. They give
pixel-exact PNGs at the device's native scale with no extra tools. Use a real
device only for what a simulator cannot show: camera, push, haptics,
biometrics, real performance.

| | iOS Simulator | Android emulator or device |
|---|---|---|
| Clean status bar | `xcrun simctl status_bar booted override --time 9:41 --batteryLevel 100 --cellularBars 4` | `adb shell settings put global sysui_demo_allowed 1`, then `adb shell am broadcast -a com.android.systemui.demo -e command enter` and `-e command clock -e hhmm 0941` |
| Screenshot | `xcrun simctl io booted screenshot out.png` | `adb exec-out screencap -p > out.png` |
| Video | `xcrun simctl io booted recordVideo --codec=h264 out.mp4`, stop with Ctrl-C | `adb shell screenrecord /sdcard/out.mp4` (3 minutes at most), then `adb pull /sdcard/out.mp4` |
| Reset | `xcrun simctl status_bar booted clear` | `adb shell am broadcast -a com.android.systemui.demo -e command exit` |

- Pass `--codec=h264` to `recordVideo`. The default HEVC does not play in
  every browser.
- If the project already has Maestro or Detox flows, capture from them
  (Maestro `takeScreenshot` and `startRecording`), so a reviewer can rerun the
  same steps. Do not add one only for evidence.
- Real iPhone: QuickTime, New Movie Recording, with the iPhone as the source,
  for video; Xcode, Devices and Simulators, Take Screenshot, for stills.
