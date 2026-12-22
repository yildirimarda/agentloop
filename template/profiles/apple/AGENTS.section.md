## Apple profile: what runs where

You work in a Linux container: the Swift toolchain is here, **Xcode, SwiftUI,
UIKit and simulators are not**. Your shell tool gives up after about 2 minutes,
and SwiftPM/xcodebuild logs are huge. Both are handled by
`scripts/swift-quiet.sh`; use it instead of calling `swift` directly.

**Here, in Docker (fast, you run these):**
- all logic-package tests: `scripts/swift-quiet.sh test`
- one test class: `scripts/swift-quiet.sh test --filter LoginViewModelTests`
- compile only: `scripts/swift-quiet.sh build`
- a run that may exceed 2 minutes (first build of a big package): start it in
  the background, `scripts/swift-quiet.sh test > logs/long.txt 2>&1 &`, then read
  `tail -n 20 logs/long.txt`. The full log of the last run is `logs/swift-last.log`
  (grep it, never print it whole).

**On the host, in a Tart macOS VM (you never run these):**
- the app targets, SwiftUI views and UI tests, e.g.
  `scripts/tart-verify.sh -- scripts/swift-quiet.sh xcodebuild -scheme <App> -destination 'platform=iOS Simulator,name=iPhone 17' test`
  and, for the Mac target, `-destination 'platform=macOS'`.
- They run after your session, only if the owner set `HOST_VERIFY_CMD` in
  `.agentloop.local`; a failure there gives you one fix session with the output.
  Without it nobody compiles the UI: say so in the PR description when your change
  touched views.
- `tart`, `xcodebuild` and simulators do not exist in this container. Do not try.

**Why UI code must stay thin:** a logic bug is found here in seconds; a UI bug
only after the session, in a VM that boots and builds for minutes. So views only
render state and forward actions; formatting, validation, navigation decisions
and networking live in `Packages/<Name>Core` with tests you can run now. A view
you cannot compile should be small enough to be obviously right.

**Rules:**
- The logic package must build with Swift 6.2.1 (this image) and with the newer
  Xcode toolchain on the host: `// swift-tools-version:6.0`, never newer than 6.2.
- Never hand-edit `project.pbxproj`; never commit signing material
  (certificates, provisioning profiles, `.p12`, keys).
- Replace the example commands in "Project reference" above with
  `Tests: scripts/swift-quiet.sh test` for this project.
- iOS details: skill `agentloop-ios`; macOS target: skill `agentloop-macos`.
