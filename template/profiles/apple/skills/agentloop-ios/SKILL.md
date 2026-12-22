---
name: agentloop-ios
description: Work in an iOS project (Swift, SwiftUI, Swift Package logic module, Xcode). Use when adding or changing app code, view models, packages or tests, or when deciding where a build or test can run in this repository.
license: MIT
metadata:
  managed-by: agentloop
---

# iOS project work

You work in a Linux container. It has the Swift toolchain, but **no Xcode, no
SwiftUI, no UIKit and no simulator**. Anything that needs them runs later, on
the host, in a throwaway macOS VM — you cannot start it. So: put as much as
possible where you CAN test it, and keep the rest thin.

## What runs where

| Code | Where it is built and tested | How |
|---|---|---|
| Swift Package logic (models, view models, networking, formatting) | here, in Docker | `scripts/swift-quiet.sh test`, `... test --filter FooTests` |
| SwiftUI views, app target, UI tests | the host's Tart VM, after your session | `scripts/tart-verify.sh` (the owner's `HOST_VERIFY_CMD`); you only write the code |

Never call `tart`, `xcodebuild` or `swift build` on the app target here: they do
not exist or cannot see UIKit/SwiftUI. If you are unsure a view compiles, make it
smaller and simpler instead.

## Layout: thin views over a logic package

- `Packages/<Name>Core/` — a Swift Package with ALL logic and its tests. No
  `import SwiftUI`/`UIKit`; guard platform APIs with `#if canImport(...)`
  (on Linux use `import FoundationNetworking` for `URLSession`).
- `<Name>/` — the app target: SwiftUI views that only render state and forward
  user actions to a view model from the package. No business logic in views.
- View models are `@MainActor` and use the `@Observable` macro (Observation),
  not `ObservableObject`; models are `Sendable` structs.
- Add new files by putting them in the target's folder. Projects created with
  Xcode 16 or newer use folder-synchronized groups, so no `project.pbxproj` edit
  is needed (check: the target's folder is listed as a synchronized group). If
  the project does not use them, say so in the PR instead of hand-editing
  `project.pbxproj`.

## Toolchain versions (read before using new APIs)

- Docker has Swift **6.2.1**; the VM image has **Xcode 27.2** (Swift 6.4.2, iOS
  27.2 simulator; devices such as iPhone 17). The logic package must build on
  BOTH: use `// swift-tools-version:6.0` (never newer than 6.2) and no API that
  only exists in the newer SDK.
- Swift 6 language mode with strict concurrency: fix data-race errors rather than
  silencing them with `@unchecked Sendable` or `nonisolated(unsafe)`.
- Tests: Swift Testing (`import Testing`, `@Test`, `#expect`) or XCTest for logic;
  UI tests are XCTest (XCUITest) and run only in the VM.

## UI code you cannot compile here

- Give interactive views an `accessibilityIdentifier` so UI tests can find them.
- Add a `#Preview` per screen-level view; navigation uses `NavigationStack`.
- User-visible text goes through `String(localized:)` or `LocalizedStringKey`.

## Never

- Add signing identities, provisioning profiles, API keys or `.p12`/`.pem` files
  to the repo. Simulator builds need no signing (`CODE_SIGNING_ALLOWED=NO`).
- Delete or skip a failing UI test because you cannot run it; say in the PR
  description that it ran only on the host.

macOS targets in the same repo: `agentloop-macos`.
