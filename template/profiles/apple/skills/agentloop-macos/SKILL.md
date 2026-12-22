---
name: agentloop-macos
description: Add or change the macOS target of an Apple project and share SwiftUI code with the iOS app. Use when a task mentions macOS, AppKit, menus, windows, the Mac app target, or code that must work on both iOS and macOS.
license: MIT
metadata:
  managed-by: agentloop
---

# macOS target in the same repository

Read `agentloop-ios` first: the same rules apply (Linux container without Xcode;
logic in a Swift Package; thin SwiftUI views; the app builds on the host in a
throwaway macOS VM). This skill covers what differs for the Mac.

## One repo, shared code

- Logic stays in `Packages/<Name>Core/` and is shared by both apps untouched.
- Shared SwiftUI views live in a `Shared/` folder compiled into BOTH app targets
  (with folder-synchronized groups new files are picked up without
  `project.pbxproj` edits; see `agentloop-ios`).
- Platform differences are small and local: `#if os(macOS)` / `#if os(iOS)` around
  one modifier or one adapter type, not around whole screens. Shared views must
  not import `UIKit` or `AppKit`; put such code in `iOS/` or `macOS/` folders.
- A window-based UI: `WindowGroup`, `Settings { }` for preferences,
  `.commands { }` for menu items with keyboard shortcuts, `NavigationSplitView`
  for sidebar layouts. Do not port a phone navigation stack to the Mac unchanged.

## Building and testing

- macOS needs no simulator: tests run directly in the VM with
  `xcodebuild -scheme <Name>-macOS -destination 'platform=macOS' test`. That
  runs on the host (`scripts/tart-verify.sh`), never here.
- What you CAN run here is the logic package: `scripts/swift-quiet.sh test`.
  Everything about windows, menus and AppKit is written carefully and
  verified later on the host.

## Mac specifics

- The App Sandbox is on by default: network, file access and similar need
  entitlements in the `.entitlements` file. Add only what the feature needs
  (e.g. `com.apple.security.network.client`) and name each one in the PR.
- File access goes through `fileImporter`/`fileExporter` or security-scoped
  bookmarks, not hard-coded paths.
- Builds in the VM need no signing (`CODE_SIGNING_ALLOWED=NO`); never commit
  certificates, provisioning profiles or notarization credentials.
- Accessibility identifiers and keyboard navigation matter more than on iOS:
  every control reachable by keyboard, every list row labelled.
- In XCUITest on macOS, a SwiftUI `Text` exposes its string as the element's
  `value` (its `label` is empty): assert with `element.value as? String`.
