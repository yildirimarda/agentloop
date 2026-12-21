---
name: agentloop-android-ui-tests
description: Test Compose UI without an emulator using Robolectric and Roborazzi screenshot tests. Use when writing or changing UI tests, screenshot (golden image) tests, or when a task says to verify how a screen looks.
license: MIT
metadata:
  managed-by: agentloop
---

# UI tests without an emulator

There is no emulator, so UI is tested on the JVM: Robolectric runs Compose
tests, Roborazzi captures screenshots and compares them with committed golden
images. This is the only visual feedback you get — use it for every UI change.

## Setup (once per project; check `app/build.gradle.kts` first)

- Plugin `io.github.takahirom.roborazzi`; test dependencies: `robolectric`,
  `roborazzi`, `roborazzi-compose`, `androidx.compose.ui:ui-test-junit4`
  (versions in the version catalog; see the verified versions under Notes).
- `android { testOptions { unitTests { isIncludeAndroidResources = true } } }`

## A screenshot test

```kotlin
@RunWith(RobolectricTestRunner::class)
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@Config(sdk = [34], qualifiers = RobolectricDeviceQualifiers.Pixel5)
class LoginScreenTest {
  @get:Rule val compose = createComposeRule()

  @Test fun idle() {
    compose.setContent { AppTheme { LoginScreen(state = LoginUiState.Idle, onSubmit = {}) } }
    compose.onRoot().captureRoboImage("src/test/screenshots/login_idle.png")
  }
}
```

Test the composable with fixed state (no ViewModel, no network, no clock), one
test per meaningful state: empty, loading, error, filled, long text.

## Tasks

| Task | Meaning |
|---|---|
| `:app:recordRoborazziDebug` | write or overwrite golden images |
| `:app:verifyRoborazziDebug` | fail when a screenshot differs from its golden |
| `:app:compareRoborazziDebug` | write diff images, never fails |

Run them with `scripts/gradle-quiet.sh`. Workflow: change the UI, run
`record…`, open the new PNGs to judge them (they are images, view them
selectively), commit them with the change, and make sure `verify…` passes. The
verify gate (`build`) does not compare screenshots unless the project wires
`verifyRoborazziDebug` into `check`, so run `verify…` yourself before you finish.
Never record over a golden just to make a failing test pass: first decide
whether the difference is intended.

Behaviour tests (clicks, text, state changes) use the same rule with
`compose.onNodeWithText("…").performClick()` and `assertIsDisplayed()`; they
need no screenshot.

## Notes

- Keep goldens small: one component or screen per image, a single device size.
- Robolectric downloads its Android SDK jars on first use; the Gradle cache
  volume keeps them afterwards.
- Verified in this image (arm64 Linux): Robolectric **4.18.1**, Roborazzi 1.32.0,
  Compose BOM 2024.10.01, Kotlin 2.0.21, AGP 8.7.3. `GraphicsMode.Mode.NATIVE`
  renders real pixels; `verifyRoborazziDebug` passes on an unchanged UI and
  fails when the UI changes.
- Use Robolectric 4.18 or newer. Older versions (4.14.x) fail on arm64 Linux with
  "The Robolectric native runtime is not supported on Linux (aarch64)" — upgrade
  the version, do not switch to `GraphicsMode.LEGACY` (it does not draw Compose
  faithfully) or to an emulator.
