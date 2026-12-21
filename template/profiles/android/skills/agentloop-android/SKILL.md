---
name: agentloop-android
description: Work in an Android project (Kotlin, Jetpack Compose, Gradle). Use when adding or changing app code, Gradle files, dependencies, or when running builds, unit tests or lint in this repository.
license: MIT
metadata:
  managed-by: agentloop
---

# Android project work

There is no emulator and no device. Everything below runs on the JVM.

## Run Gradle only through the wrapper script

`scripts/gradle-quiet.sh <tasks>` prints the first failure and the last 60 log
lines; the full log is `logs/gradle-last.log` (grep it, never print it).

| Goal | Command |
|---|---|
| Compile | `scripts/gradle-quiet.sh :app:compileDebugKotlin` |
| Unit tests (module) | `scripts/gradle-quiet.sh :app:testDebugUnitTest` |
| One test class | `scripts/gradle-quiet.sh :app:testDebugUnitTest --tests '*FooTest'` |
| Lint | `scripts/gradle-quiet.sh :app:lintDebug` |
| Everything | left to the verify gate (`build`); too slow for your shell |

Avoid `connectedAndroidTest` and anything else that needs a device.

## Layout and conventions

- Single module `app/` unless the plan says otherwise; code in
  `app/src/main/java/<package>/`, unit tests in `app/src/test/`, resources in
  `app/src/main/res/`. Check `settings.gradle.kts` before assuming modules.
- Dependencies and plugin versions live in `gradle/libs.versions.toml` (version
  catalog); reference them as `libs.…`. Adding one: see `agentloop-dependencies`.
- Pin `buildToolsVersion = "35.0.0"` in `android { }` — the image has exactly
  that version; the plugin's default would be downloaded.
- Kotlin: immutable `val` and data classes; no `!!`; coroutines and `Flow` for
  async work; inject dispatchers so tests can replace them.
- Architecture: UI observes a `ViewModel` exposing `StateFlow<UiState>`; the
  ViewModel calls a repository; no Android framework types in the domain layer.
- Compose: stateless composables that take state and lambdas (state hoisting);
  `modifier: Modifier = Modifier` as the first optional parameter; no business
  logic in composables; add a `@Preview` for each screen-level composable.
- Kotlin 2.x with Compose: apply the `org.jetbrains.kotlin.plugin.compose`
  Gradle plugin instead of setting a compiler extension version.
- Prefer KSP over kapt when a library supports both.

## Traps

- `Unresolved reference: R` or generated binding classes: compile once
  (`:app:compileDebugKotlin`) and re-read; do not hand-write `R`.
- Missing `namespace` in `android { }` fails the build on current plugin versions.
- New string, color or drawable resources go in `res/`, never hard-coded in Kotlin.
- Do not commit `local.properties`, `build/`, `.gradle/` or keystores.

Screenshot and UI tests: `agentloop-android-ui-tests`.
