## Android profile: running Gradle

Your shell tool gives up after about 2 minutes, and a full Gradle log is
thousands of lines. Both are handled by `scripts/gradle-quiet.sh`; use it for
every Gradle call instead of `./gradlew` directly.

**Run (fast, under 2 minutes):**
- one module's unit tests: `scripts/gradle-quiet.sh :app:testDebugUnitTest`
- one test class: `scripts/gradle-quiet.sh :app:testDebugUnitTest --tests '*LoginViewModelTest'`
- compile only: `scripts/gradle-quiet.sh :app:compileDebugKotlin`

**Avoid in the shell (slow, or output you cannot afford):**
- `./gradlew build`, `connectedAndroidTest`, `assemble` of all variants,
  `--info`, `--debug`, `--scan`, and plain `./gradlew` without the wrapper script.
- Anything that needs an emulator or a device: there is none. Use JVM unit tests
  and Robolectric/Roborazzi (see the `agentloop-android-ui-tests` skill).

**The full build runs without you:** after your session `run.sh` runs the verify
gate (`scripts/gradle-quiet.sh build` — assemble, unit tests and lint) with no
shell timeout, and gives you one fix session if it is red. Do not try to
replicate it in the foreground. If a task you must run could take longer than
2 minutes, start it in the background and read the log later:
`scripts/gradle-quiet.sh <tasks> > logs/long.txt 2>&1 &`, then check
`tail -n 20 logs/long.txt`. The full log of the last run is
`logs/gradle-last.log`; read it with `grep`/`tail`, never whole.

**Gradle is warm, but only for the image's versions.** The image ships Gradle 8.9
and the Android Gradle Plugin 8.7.3 already downloaded. Another version
downloads once (slow the first time, then cached in the per-project Gradle volume).
Pin `buildToolsVersion = "35.0.0"` in `android { }`: Android Gradle Plugin's default
build-tools version is not installed and would be downloaded.
