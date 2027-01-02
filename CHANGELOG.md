# Changelog

## [0.25.0](https://github.com/yildirimarda/agentloop/compare/v0.24.0...v0.25.0) (2027-01-02)


### Features

* add the Go skeleton, a Docker-based Go toolchain script and a CI proposal ([#144](https://github.com/yildirimarda/agentloop/issues/144)) ([777fc1f](https://github.com/yildirimarda/agentloop/commit/777fc1feadea1c0c47753fb2bf803664e25d91c4))
* add the strangler shim that hands listed modes to the Go binary ([#145](https://github.com/yildirimarda/agentloop/issues/145)) ([3a7ba81](https://github.com/yildirimarda/agentloop/commit/3a7ba81922267d49bb4f82f311bfea9b7ffe31f2))
* files the host trusts and runs are always held for a human ([#177](https://github.com/yildirimarda/agentloop/issues/177)) ([238ee94](https://github.com/yildirimarda/agentloop/commit/238ee94d0a7b83bb5929c2d480074caeec9f1541))
* generate an inventory of run.sh as the checklist for the Go move ([#141](https://github.com/yildirimarda/agentloop/issues/141)) ([af7b680](https://github.com/yildirimarda/agentloop/commit/af7b680fbe34be8ab45923eee3be0435327be60b))
* map every plan item and inventory line to the Go port in PARITY.md ([#143](https://github.com/yildirimarda/agentloop/issues/143)) ([022f433](https://github.com/yildirimarda/agentloop/commit/022f4331dcb1acbff89bd663ff9fb16c4a9be0c5))
* per-project volumes, Graphify MCP in the image, enforce_admins default, pinned image, decisions ([#185](https://github.com/yildirimarda/agentloop/issues/185)) ([b69d6fd](https://github.com/yildirimarda/agentloop/commit/b69d6fd4dc91a5dc699f4d38554bce6ed1a1e7f4))
* port --coverage and --skills to Go, checked against the bash output ([#151](https://github.com/yildirimarda/agentloop/issues/151)) ([0bc605a](https://github.com/yildirimarda/agentloop/commit/0bc605a34286673cb2a1f8e414ebcfe017e01f9b))
* port engine command lines and the stream readers to Go, compared with the jq programs ([#156](https://github.com/yildirimarda/agentloop/issues/156)) ([30390fa](https://github.com/yildirimarda/agentloop/commit/30390faa2309ec1041e55deab9b41de345275aa2))
* port git operations and the run lock to Go ([#155](https://github.com/yildirimarda/agentloop/issues/155)) ([23c77c5](https://github.com/yildirimarda/agentloop/commit/23c77c53f8b181b118288efc6510c3fb2fb22bfb))
* port history, --stats and --report to Go, checked against the awk output ([#150](https://github.com/yildirimarda/agentloop/issues/150)) ([4474156](https://github.com/yildirimarda/agentloop/commit/44741565dc33c1af239e3d6da6e3ab3ee4e86dd7))
* port process execution and the Docker wrappers to Go, compared with in_container ([#152](https://github.com/yildirimarda/agentloop/issues/152)) ([783812d](https://github.com/yildirimarda/agentloop/commit/783812dccad9c3207b879440981899b78c1f2cda))
* port rate limits, provider-error retries, model fallback and escalation to Go ([#157](https://github.com/yildirimarda/agentloop/issues/157)) ([0d5da18](https://github.com/yildirimarda/agentloop/commit/0d5da18e1767b6d1e53863e2c463c7f92fc3f852))
* port secrets and the git guard writer to Go, compared with run.sh ([#153](https://github.com/yildirimarda/agentloop/issues/153)) ([5f63549](https://github.com/yildirimarda/agentloop/commit/5f6354935441055b0acec043d55a80df44729cea))
* port settings to Go (defaults, .agentloop.local, profiles, validation) and serve --save from the binary ([#147](https://github.com/yildirimarda/agentloop/issues/147)) ([33d94bd](https://github.com/yildirimarda/agentloop/commit/33d94bd334f42d9b1b39f10c51debb25d9b25e1a))
* port the command line parser and --help to Go, serve --help from the binary ([#148](https://github.com/yildirimarda/agentloop/issues/148)) ([3dad7b0](https://github.com/yildirimarda/agentloop/commit/3dad7b0c1551a8205a9be199c75d2026aa5b35ec))
* port the GitHub layer to Go (PR reads and writes, wait for merge, CI logs, trusted text) ([#154](https://github.com/yildirimarda/agentloop/issues/154)) ([195737b](https://github.com/yildirimarda/agentloop/commit/195737b29e2ef3a09a400f31266f165f42a0b634))
* port the plan parser and --next to Go, checked against the awk code ([#149](https://github.com/yildirimarda/agentloop/issues/149)) ([ac93994](https://github.com/yildirimarda/agentloop/commit/ac9399412c317de204f7a3ad13dc68f629a3db61))
* port the session runner and its watchdogs to Go ([#158](https://github.com/yildirimarda/agentloop/issues/158)) ([4fda2e4](https://github.com/yildirimarda/agentloop/commit/4fda2e42dd2b7e779196628023882a20684e53f3))


### Bug Fixes

* atomic lock take-over, real-stash check, paginated review and comment reads ([#171](https://github.com/yildirimarda/agentloop/issues/171)) ([b9d6454](https://github.com/yildirimarda/agentloop/commit/b9d6454a1c28ccc30a9ac999a1430715e5aa51cc))
* final review (whole-config restore, disarmed PRs, trusted files, automerge re-check) ([#178](https://github.com/yildirimarda/agentloop/issues/178)) ([a15b99a](https://github.com/yildirimarda/agentloop/commit/a15b99aa9655061c97512da37e67d522d73ccf4e))
* host gate not re-run after a trusted-file fix, early disarm, plan PRs held by the host, routed keys dropped, installer refuses its own repo; tests and KNOWN-GAPS ([#197](https://github.com/yildirimarda/agentloop/issues/197)) ([bdac4a7](https://github.com/yildirimarda/agentloop/commit/bdac4a79bc43c59a34352f1cc8460908df61b48b))
* incremental watchdog reads, Stream timeouts, doctor timeouts, one-call file list, resume/skip/switch edge cases, docs ([#169](https://github.com/yildirimarda/agentloop/issues/169)) ([2624959](https://github.com/yildirimarda/agentloop/commit/2624959d4a9548b7e145d25f2a38f09628ff237b))
* leftovers (stream line cap, base-branch attributes, history header, installer timeouts/uninstall, ci.yml, docs) ([#172](https://github.com/yildirimarda/agentloop/issues/172)) ([fcac98d](https://github.com/yildirimarda/agentloop/commit/fcac98d4445b4d6ac92da79a07de0d64abae0fe5))
* open review items, tests, KNOWN-GAPS as done/not-done tables ([#190](https://github.com/yildirimarda/agentloop/issues/190)) ([fcd79e9](https://github.com/yildirimarda/agentloop/commit/fcd79e9d45aa4442d37a9c84cd23c4d421136e8a))
* review round 2 (interrupts, fail-closed holds, secrets off argv, installer, docs) ([#168](https://github.com/yildirimarda/agentloop/issues/168)) ([b589f49](https://github.com/yildirimarda/agentloop/commit/b589f49ad0c9828da471639b89ac70b6b983e7ed))
* review round 4 (host-trusted mounts, risk re-checks, prune safety, installer, workflow hardening) ([#170](https://github.com/yildirimarda/agentloop/issues/170)) ([1762e96](https://github.com/yildirimarda/agentloop/commit/1762e965f7fb462d732c562b38902f0990eb31a6))
* review round 7 (trusted git config, foreign files, fail-closed big PRs, docs) ([#173](https://github.com/yildirimarda/agentloop/issues/173)) ([b4b7d3d](https://github.com/yildirimarda/agentloop/commit/b4b7d3d880d47efbd4690c4770939d48f314f5c5))
* review round 8 (rename-aware paginated PR file reads, pipefail images, pending workflow patch) ([#174](https://github.com/yildirimarda/agentloop/issues/174)) ([a543a76](https://github.com/yildirimarda/agentloop/commit/a543a76a8d41a59464df9159f848223d241bcf96))
* review round 9 (planted git config undone, auto-merge disarmed on holds, no-follow log writes, installer uninstall, repaired workflow patch) ([#175](https://github.com/yildirimarda/agentloop/issues/175)) ([f866b8a](https://github.com/yildirimarda/agentloop/commit/f866b8a9e384fb6991d3b7a1006dee0b920f65c9))
* second review round: hidden git state (skip-worktree, replace refs, info/attributes, moved base ref), disarmed CI-fix and conflict sessions, PLAN.md rewrite hold, hard-link-safe logs, token counting, CRLF resume, automerge without required checks, setup-github hardening; tests and KNOWN-GAPS ([#198](https://github.com/yildirimarda/agentloop/issues/198)) ([ce33973](https://github.com/yildirimarda/agentloop/commit/ce3397361c61e44f6faed3d5a466a836de45b7ac))
* the open items (loop edge cases, doctor, config, installer, tests, docs) + KNOWN-GAPS ([#184](https://github.com/yildirimarda/agentloop/issues/184)) ([d59f9f1](https://github.com/yildirimarda/agentloop/commit/d59f9f147a2bf97acac527ffe5bb25b32b2eed28))
* webhook URL off the command line, shellcheck-clean workflow snippets in the templates ([#182](https://github.com/yildirimarda/agentloop/issues/182)) ([b0ee8a8](https://github.com/yildirimarda/agentloop/commit/b0ee8a846a8a63776fef2ceb13c75929ac96d7d4))

## [0.24.0](https://github.com/yildirimarda/agentloop/compare/v0.23.0...v0.24.0) (2026-12-30)


### Features

* --doctor checks a NVIDIA NIM model against the endpoint's model list ([#122](https://github.com/yildirimarda/agentloop/issues/122)) ([c91c706](https://github.com/yildirimarda/agentloop/commit/c91c706107d7dadda82f467b980221c260a6b412))
* add --continue-on-blocked and a depends: item line ([#123](https://github.com/yildirimarda/agentloop/issues/123)) ([27785c2](https://github.com/yildirimarda/agentloop/commit/27785c2cc59a915b8739f228d571c3d7f25db94d))
* add --coverage, spec ids missing from the plan and the tests ([#132](https://github.com/yildirimarda/agentloop/issues/132)) ([6a77051](https://github.com/yildirimarda/agentloop/commit/6a77051f3b2af891a5fa100ad5bda13ea8d421e2))
* add --lint-plan, a read-only review of the open plan items ([#130](https://github.com/yildirimarda/agentloop/issues/130)) ([a83658f](https://github.com/yildirimarda/agentloop/commit/a83658f8eb10178c87ea3509ed5cac43dbb701e3))
* add --save KEY=VALUE to keep a setting in .agentloop.local ([#120](https://github.com/yildirimarda/agentloop/issues/120)) ([94a2daf](https://github.com/yildirimarda/agentloop/commit/94a2daf56a4b4c506f85c8ae9d43da7f8636600e))
* add --watch-issues, an issue bot on --issue, and a ten-minute quick start ([#134](https://github.com/yildirimarda/agentloop/issues/134)) ([c7cbf3b](https://github.com/yildirimarda/agentloop/commit/c7cbf3bff0b4208d8dfab57460cea53504625151))
* add a benchmark harness (tests/bench fixture and scripts/bench.sh) ([#131](https://github.com/yildirimarda/agentloop/issues/131)) ([438b95b](https://github.com/yildirimarda/agentloop/commit/438b95b44e9452bfcfb9e3b30bd04409e145bcf5))
* add a per-item token cap (MAX_ITEM_TOKENS) enforced by the session watchdog ([#127](https://github.com/yildirimarda/agentloop/issues/127)) ([9074918](https://github.com/yildirimarda/agentloop/commit/9074918328d500d3d02597d32253c94eba76bcc5))
* add a PR size guard (MAX_PR_LINES) that holds oversized PRs for a human ([#126](https://github.com/yildirimarda/agentloop/issues/126)) ([5ca63db](https://github.com/yildirimarda/agentloop/commit/5ca63db291e14e712f457995a88897d6e5922202))
* add a risk policy (HUMAN_PATHS and approve: human) that keeps a PR from auto-merging ([#125](https://github.com/yildirimarda/agentloop/issues/125)) ([53f14eb](https://github.com/yildirimarda/agentloop/commit/53f14eb4b7694b4e8947421e8630fe5cc418ce7c))
* add ESCALATE_MODEL so fix sessions run on a stronger model ([#128](https://github.com/yildirimarda/agentloop/issues/128)) ([81fc038](https://github.com/yildirimarda/agentloop/commit/81fc038c558507ba78b6e3a448aded4eeb4ca023))
* end a session that repeats the same tool call (LOOP_REPEAT) ([#129](https://github.com/yildirimarda/agentloop/issues/129)) ([daae5d5](https://github.com/yildirimarda/agentloop/commit/daae5d587a94a121bffb70602701cefc65a38760))
* hold a per-working-tree run lock so two runs cannot collide ([#139](https://github.com/yildirimarda/agentloop/issues/139)) ([d651196](https://github.com/yildirimarda/agentloop/commit/d65119622e649b57988cbb94c29fe8563c1d6773))
* keep the Mac awake during a run with caffeinate (KEEP_AWAKE) ([#124](https://github.com/yildirimarda/agentloop/issues/124)) ([dbb1e0a](https://github.com/yildirimarda/agentloop/commit/dbb1e0abf7a776d53caf9fd9ac97654191aad275))
* ship a cloud-run proposal, ci-proposals/agentloop-run.yml, and a guide ([#133](https://github.com/yildirimarda/agentloop/issues/133)) ([a32449e](https://github.com/yildirimarda/agentloop/commit/a32449ef8acfc561242ae8672bb65a1c9893a42a))


### Bug Fixes

* give loop-labelled PRs a Conventional Commit title and a body ([#119](https://github.com/yildirimarda/agentloop/issues/119)) ([8335f8f](https://github.com/yildirimarda/agentloop/commit/8335f8fb5378aa3e11f78fe620af7053be0465d9))
* keep provider-qualified model ids as given in install.sh --model ([#121](https://github.com/yildirimarda/agentloop/issues/121)) ([23a835f](https://github.com/yildirimarda/agentloop/commit/23a835f632d7155ed9687646fa9f74d9f6699822))
* push from the loop after a fix session that committed without pushing ([#117](https://github.com/yildirimarda/agentloop/issues/117)) ([0457cae](https://github.com/yildirimarda/agentloop/commit/0457cae752a11ca39615714ab142ff4f108892f9))
* retitle held PRs, check every model in doctor and tighten the lint prompt ([#135](https://github.com/yildirimarda/agentloop/issues/135)) ([b5b5603](https://github.com/yildirimarda/agentloop/commit/b5b56037d582b4bb6926a70a567f5164424781f2))

## [0.23.0](https://github.com/yildirimarda/agentloop/compare/v0.22.0...v0.23.0) (2026-12-26)


### Features

* add ./run.sh --report, a read-only summary of logs/history.tsv ([#113](https://github.com/yildirimarda/agentloop/issues/113)) ([a53153a](https://github.com/yildirimarda/agentloop/commit/a53153ae0de496413a2089233582843344df1d60))
* add an optional per-item role: line with starter tester and analyst roles ([#112](https://github.com/yildirimarda/agentloop/issues/112)) ([5a71a17](https://github.com/yildirimarda/agentloop/commit/5a71a17237515161d6ac9b66e0cc6f397cdfba28))
* add an optional per-item verify: line that proves one plan item inside the container ([#110](https://github.com/yildirimarda/agentloop/issues/110)) ([14a8a41](https://github.com/yildirimarda/agentloop/commit/14a8a415fe2d67bfd0273e4be75eb0b05ab3136e))
* ship ten starter roles (developer, reviewer, security, debugger, refactorer, docs, architect, devops, tester, analyst) ([#114](https://github.com/yildirimarda/agentloop/issues/114)) ([76b6a91](https://github.com/yildirimarda/agentloop/commit/76b6a9120ed79ec4fcc755949f212635dbc8d0d2))

## [0.22.0](https://github.com/yildirimarda/agentloop/compare/v0.21.1...v0.22.0) (2026-12-22)


### Features

* add --selftest android --emulator and record the Android emulator as no-go on arm64 Linux ([#106](https://github.com/yildirimarda/agentloop/issues/106)) ([8bb31e7](https://github.com/yildirimarda/agentloop/commit/8bb31e73096c1e9669032c5cd5d2d1c61cb05702))
* add ./run.sh --selftest apple --xcode and record the first real Xcode run ([#99](https://github.com/yildirimarda/agentloop/issues/99)) ([f0e8ba8](https://github.com/yildirimarda/agentloop/commit/f0e8ba8efdca4b313a42216de5dbf64d4b1a9af1))
* add ./run.sh --selftest PROFILE to verify a profile on the host ([#76](https://github.com/yildirimarda/agentloop/issues/76)) ([e77fd89](https://github.com/yildirimarda/agentloop/commit/e77fd89d61d112dac3aff190fe007b7cea325806))
* add a Linux-only Android CI proposal and profile ci-proposals support in install.sh ([#85](https://github.com/yildirimarda/agentloop/issues/85)) ([335c4ae](https://github.com/yildirimarda/agentloop/commit/335c4ae6151b0d45402342f990dcbaa9f6c52e35))
* add android profile defaults (profile.env) ([#81](https://github.com/yildirimarda/agentloop/issues/81)) ([3b5c580](https://github.com/yildirimarda/agentloop/commit/3b5c580a1775ffbf30c172d98dcc0bf33f6d03fa))
* add apple profile defaults (profile.env) ([#91](https://github.com/yildirimarda/agentloop/issues/91)) ([d833948](https://github.com/yildirimarda/agentloop/commit/d833948279464e5335ec92c6eb1696ed19d52883))
* add CACHE_VOLUMES for per-project Gradle and SwiftPM cache volumes ([#71](https://github.com/yildirimarda/agentloop/issues/71)) ([efe572f](https://github.com/yildirimarda/agentloop/commit/efe572faf5e9815ed1cd2edb08d04ad028e9d1dd))
* add HOST_VERIFY_CMD, a verification gate that runs on the host ([#75](https://github.com/yildirimarda/agentloop/issues/75)) ([5302786](https://github.com/yildirimarda/agentloop/commit/53027865a35c6f9b5ad755caaa062d53cf6c1e83))
* add install.sh --profile to install a platform profile ([#73](https://github.com/yildirimarda/agentloop/issues/73)) ([f1fdcfc](https://github.com/yildirimarda/agentloop/commit/f1fdcfccab7dd186f53e1f5568b128f27d8f60fd))
* add PLATFORM, DOCKER_MEMORY and DOCKER_CPUS container settings ([#69](https://github.com/yildirimarda/agentloop/issues/69)) ([9466a0e](https://github.com/yildirimarda/agentloop/commit/9466a0e337f94fae1afe110a1a3d49f18cdfb640))
* add PROFILE setting with profiles/NAME.env defaults ([#72](https://github.com/yildirimarda/agentloop/issues/72)) ([beb917e](https://github.com/yildirimarda/agentloop/commit/beb917ecc9e3189f5ff085a8ea83b319cae1b573))
* add scripts/gradle-quiet.sh and profile scripts support in install.sh ([#82](https://github.com/yildirimarda/agentloop/issues/82)) ([7288dfa](https://github.com/yildirimarda/agentloop/commit/7288dfa21b1f99723d46f1297db8438d88f767e5))
* add scripts/swift-quiet.sh for the apple profile ([#92](https://github.com/yildirimarda/agentloop/issues/92)) ([69e5861](https://github.com/yildirimarda/agentloop/commit/69e5861a84b82a37d9b9bc68fb5c5db77478bdf2))
* add scripts/tart-verify.sh and a Tart sample step in --selftest apple ([#93](https://github.com/yildirimarda/agentloop/issues/93)) ([45f861e](https://github.com/yildirimarda/agentloop/commit/45f861edad1ca2869d972b7c71ee21fced946748))
* add TART_IMAGE, TART_CPUS and TART_MEMORY settings and Tart checks in --doctor ([#94](https://github.com/yildirimarda/agentloop/issues/94)) ([a1e2949](https://github.com/yildirimarda/agentloop/commit/a1e29494bf9d8e0ed45d5f3b6d1e7696b6f4ae8d))
* add the agentloop-android and agentloop-android-ui-tests skills ([#84](https://github.com/yildirimarda/agentloop/issues/84)) ([a57c8ce](https://github.com/yildirimarda/agentloop/commit/a57c8ce85c655962555477b6bf6470c2432ff96e))
* add the agentloop-ios and agentloop-macos skills ([#97](https://github.com/yildirimarda/agentloop/issues/97)) ([29828d2](https://github.com/yildirimarda/agentloop/commit/29828d2788dcb8b13a08cc9b51e76a6cef96fd3d))
* add the AGENTS.md reference section for the apple profile ([#98](https://github.com/yildirimarda/agentloop/issues/98)) ([2749740](https://github.com/yildirimarda/agentloop/commit/2749740b8631c8273f76a89b16e94a2aec35e722))
* add the android profile image (JDK 17 + Android SDK, linux/amd64) and an architecture check in --selftest ([#78](https://github.com/yildirimarda/agentloop/issues/78)) ([c31632b](https://github.com/yildirimarda/agentloop/commit/c31632b0590205e88c700ac60bd631a1f4812474))
* add the apple profile image (Swift 6.2.1 on Ubuntu arm64, checksum-pinned) ([#87](https://github.com/yildirimarda/agentloop/issues/87)) ([030b1b4](https://github.com/yildirimarda/agentloop/commit/030b1b49460db9fc105912ff60a7d0a506272f9a))
* build a sample project in --selftest android to catch a broken arm64 aapt2 ([#89](https://github.com/yildirimarda/agentloop/issues/89)) ([a17abea](https://github.com/yildirimarda/agentloop/commit/a17abeaf9ff71bfd5005d35a218039c23119b671))
* check a profile's host tools, disk space and platform in --doctor ([#74](https://github.com/yildirimarda/agentloop/issues/74)) ([1abad26](https://github.com/yildirimarda/agentloop/commit/1abad267137f8dbce1de522e4a4a9de3f7e2ed0a))
* make the android image native arm64 with a pinned arm64 aapt2 (no Rosetta) ([#80](https://github.com/yildirimarda/agentloop/issues/80)) ([e5b3ff4](https://github.com/yildirimarda/agentloop/commit/e5b3ff4f96b0b32c372b2a315ba55d15e37364d7))
* pick the installed profile up from the .agentloop stamp when PROFILE is unset ([#95](https://github.com/yildirimarda/agentloop/issues/95)) ([de44b36](https://github.com/yildirimarda/agentloop/commit/de44b360ad985cc49896b234058054c1b2cb189f))
* warm Gradle at image build and document Gradle under the 2 minute shell timeout ([#83](https://github.com/yildirimarda/agentloop/issues/83)) ([45f6377](https://github.com/yildirimarda/agentloop/commit/45f63770ce00317f8e30e585253e54cdbdd79894))
* warn in --doctor when the Docker VM disk is nearly full ([#88](https://github.com/yildirimarda/agentloop/issues/88)) ([29d05cd](https://github.com/yildirimarda/agentloop/commit/29d05cd5bb101da5cf663bc0a6ff6d8c71b8c92d))


### Bug Fixes

* stream --selftest progress live, with a heartbeat during the docker build ([#79](https://github.com/yildirimarda/agentloop/issues/79)) ([6744382](https://github.com/yildirimarda/agentloop/commit/67443823b515bbb1ec728460f2a32b588c76a500))

## [0.21.1](https://github.com/yildirimarda/agentloop/compare/v0.21.0...v0.21.1) (2026-11-23)


### Bug Fixes

* tell the CI-fix agent to read the error literally, compare environments and never weaken a check ([#66](https://github.com/yildirimarda/agentloop/issues/66)) ([a2abf01](https://github.com/yildirimarda/agentloop/commit/a2abf01f8f415efdbdff72902d598486fdb78fbe))

## [0.21.0](https://github.com/yildirimarda/agentloop/compare/v0.20.2...v0.21.0) (2026-11-17)


### Features

* close the early-automerge race, carry work off merged branches, sync conflicting PRs, restore lockfile drift, prune merged local branches ([#63](https://github.com/yildirimarda/agentloop/issues/63)) ([bd875ca](https://github.com/yildirimarda/agentloop/commit/bd875ca681cdcbcf59b84746ebb41176ef2e8947))

## [0.20.2](https://github.com/yildirimarda/agentloop/compare/v0.20.1...v0.20.2) (2026-11-15)


### Bug Fixes

* retry a session that ended on a length-truncated step (reasoning ate the output limit) ([#60](https://github.com/yildirimarda/agentloop/issues/60)) ([87eddea](https://github.com/yildirimarda/agentloop/commit/87eddea1516dbf63c4d4abf292019402738b332e))

## [0.20.1](https://github.com/yildirimarda/agentloop/compare/v0.20.0...v0.20.1) (2026-11-15)


### Bug Fixes

* turn plan discovery into a mandatory checklist so small models record follow-ups ([#58](https://github.com/yildirimarda/agentloop/issues/58)) ([bfb85ad](https://github.com/yildirimarda/agentloop/commit/bfb85ad3833825aebc134dedddf01e8e9e7fbc27))

## [0.20.0](https://github.com/yildirimarda/agentloop/compare/v0.19.1...v0.20.0) (2026-11-14)


### Features

* retry a task after transient provider errors (429/5xx/timeout), budgeted per task ([#55](https://github.com/yildirimarda/agentloop/issues/55)) ([94e5e1f](https://github.com/yildirimarda/agentloop/commit/94e5e1f2b00f3854b82a5b53c990a93978a3de31))

## [0.19.1](https://github.com/yildirimarda/agentloop/compare/v0.19.0...v0.19.1) (2026-11-12)


### Bug Fixes

* nudge a session that stops before commit/push/PR and clarify the PLAN tick rule ([#52](https://github.com/yildirimarda/agentloop/issues/52)) ([5da4f99](https://github.com/yildirimarda/agentloop/commit/5da4f993a2c10ede7c2199ca5e6abdffacadacb7))

## [0.19.0](https://github.com/yildirimarda/agentloop/compare/v0.18.0...v0.19.0) (2026-11-09)


### Features

* check management in github-setup, resume counts and hints, cached tokens in rate limits ([b7d4099](https://github.com/yildirimarda/agentloop/commit/b7d4099c4eadb9bfdd0fe5deeb495568cd0ac911))

## [0.18.0](https://github.com/yildirimarda/agentloop/compare/v0.17.0...v0.18.0) (2026-11-08)


### Features

* rate limits, --resume, task position, --set and SMALL_MODEL ([fd11041](https://github.com/yildirimarda/agentloop/commit/fd1104104d0d576fde18f1928329b170288c2759))

## [0.17.0](https://github.com/yildirimarda/agentloop/compare/v0.16.1...v0.17.0) (2026-11-01)


### Features

* --fallback-models — switch models when a session yields nothing ([1635c9d](https://github.com/yildirimarda/agentloop/commit/1635c9d717ddc0e5effaaf613358d30b12a414e7))
* --issue N and --address-review N — GitHub issues and PR reviews as agent input ([f655b34](https://github.com/yildirimarda/agentloop/commit/f655b345d8980cddcdaef5cc64fcdf0beb055cd0))
* ./run.sh --doctor health check and ./run.sh --build with stale-image detection ([6d16c8e](https://github.com/yildirimarda/agentloop/commit/6d16c8e928c90bcf1f852d8c377130c936caf3ed))
* detect the default branch instead of hardcoding main (run.sh, git guard, setup-github.sh) ([abbd1f7](https://github.com/yildirimarda/agentloop/commit/abbd1f7d3ba2dc75c579ca6b8317fec293bfca90))
* engine-independent git guard — no force pushes, no pushes to main, no leaked secrets ([e33b055](https://github.com/yildirimarda/agentloop/commit/e33b055b8c44702f91c9779cc0a53c40125d694b))
* graph-seeded prompts — bash asks the knowledge graph so every model starts oriented ([2ba41e4](https://github.com/yildirimarda/agentloop/commit/2ba41e4c912a2ec93354f802ae5b7d496955387e))
* item details — indented lines under a PLAN.md item reach its session as acceptance criteria ([35449ed](https://github.com/yildirimarda/agentloop/commit/35449ed818a779d823f6c7781cd4e7f0ffc24684))
* portable agent skills for every engine, and sessions that record what they learn ([52da406](https://github.com/yildirimarda/agentloop/commit/52da4062fe793fc612856a71096605958909a3c9))
* richer live view — Claude tool inputs, MCP status, thinking and failures; skill loads ([0a4058f](https://github.com/yildirimarda/agentloop/commit/0a4058feec61da13e7db062ddc65a2dfe84eeeff))
* run history with --stats, graceful --stop, --max-cost budget and --notify ([d44717e](https://github.com/yildirimarda/agentloop/commit/d44717ea3cf8023bae7ff4676fe6cb34042871f9))
* secrets from environment variables where the macOS keychain is missing (Linux, WSL, CI) ([1c633db](https://github.com/yildirimarda/agentloop/commit/1c633db251590d475ed90ab00d8e008ddf9b8967))
* verify gate, --review, --watch, per-item engine/model routing, and PRs opened from bash for orphaned commits ([382a08a](https://github.com/yildirimarda/agentloop/commit/382a08aae564e07e76e80f0879553b0e042aa265))


### Bug Fixes

* close git-guard bypasses and harden the loop after an independent review ([126baaa](https://github.com/yildirimarda/agentloop/commit/126baaac553f00b49fb9942ca6ec9caec7bbcd19))
* judge sessions on an existing PR by its head on GitHub; fresh fixes count per item ([e63e6de](https://github.com/yildirimarda/agentloop/commit/e63e6deb0f104c3e376991b64fc43eba5495cbfe))
* report empty sessions correctly and exit 0 when a run finishes the plan ([ce6afcb](https://github.com/yildirimarda/agentloop/commit/ce6afcb48a9c1e4d4e8c12f866e037f18e9fe041))
* restore deterministic PR labelling, stop at once on blocked PRs, report failed branch protection ([60bb45c](https://github.com/yildirimarda/agentloop/commit/60bb45c2c029c8ea5ebe7a1a4341ea86eb7afe99))
* stop the run when a required secret is missing; portable temp files ([f613e25](https://github.com/yildirimarda/agentloop/commit/f613e25c1eef0a1ae9d4e4a923e1c973a01ee197))
* validate numeric and boolean settings before a run starts ([8e4d8ab](https://github.com/yildirimarda/agentloop/commit/8e4d8ab8f6f813bf4c8fc820f773d06d69dca3a8))

## [0.16.1](https://github.com/yildirimarda/agentloop/compare/v0.16.0...v0.16.1) (2026-10-30)


### Bug Fixes

* capture CI failure logs reliably — retry, trace to logs/*-cifail.txt, strip prefixes and post-job noise ([#45](https://github.com/yildirimarda/agentloop/issues/45)) ([1a071ae](https://github.com/yildirimarda/agentloop/commit/1a071aee708b8feaee44a01763a3c217551e2784))

## [0.16.0](https://github.com/yildirimarda/agentloop/compare/v0.15.16...v0.16.0) (2026-10-30)


### Features

* per-job CI failure logs, keep branch and return to main on failure, container cleanup on Ctrl+C, stall timeout, NVIDIA NIM ([#43](https://github.com/yildirimarda/agentloop/issues/43)) ([66a4ddb](https://github.com/yildirimarda/agentloop/commit/66a4ddbf61d272233d2152951f07a40d12ea880e))

## [0.15.16](https://github.com/yildirimarda/agentloop/compare/v0.15.15...v0.15.16) (2026-10-11)


### Bug Fixes

* chown /work to agent before WORKDIR, not just the venv mount point ([ce502c3](https://github.com/yildirimarda/agentloop/commit/ce502c3a04b77d932af0b6107ac4161560750043))

## [0.15.15](https://github.com/yildirimarda/agentloop/compare/v0.15.14...v0.15.15) (2026-10-11)


### Bug Fixes

* install python3-venv so the Headroom build step doesn't fail ([f9947a4](https://github.com/yildirimarda/agentloop/commit/f9947a44e68850668701d5704d536081eae80f92))

## [0.15.14](https://github.com/yildirimarda/agentloop/compare/v0.15.13...v0.15.14) (2026-10-11)


### Bug Fixes

* pre-create /work/.venv in the image so the agent-venv volume isn't root-owned ([9e8fb27](https://github.com/yildirimarda/agentloop/commit/9e8fb2737b6111b6ff9785eeedc8aef2ebc09ee6))

## [0.15.13](https://github.com/yildirimarda/agentloop/compare/v0.15.12...v0.15.13) (2026-10-11)


### Bug Fixes

* port agent-venv isolation to template; add host.docker.internal reachability ([f96148d](https://github.com/yildirimarda/agentloop/commit/f96148d5c4fa0729299aa52a1a484a1cac732490))

## [0.15.12](https://github.com/yildirimarda/agentloop/compare/v0.15.11...v0.15.12) (2026-10-11)


### Bug Fixes

* isolate container venv from bind-mounted repo (host CLT-prompt loop) ([da0de5a](https://github.com/yildirimarda/agentloop/commit/da0de5a25e8711458ec3c7f8eba1e7c80d7208c3))

## [0.15.11](https://github.com/yildirimarda/agentloop/compare/v0.15.10...v0.15.11) (2026-09-13)


### Bug Fixes

* **ci-template:** frozen sync + no-sync runs + ruff version logging ([b2c30e4](https://github.com/yildirimarda/agentloop/commit/b2c30e4bd84a7e5288532108c860a70cbf9522f8))

## [0.15.10](https://github.com/yildirimarda/agentloop/compare/v0.15.9...v0.15.10) (2026-09-13)


### Bug Fixes

* **automerge:** grant checks:read — an explicit permissions block zeroes unlisted permissions, 403ing every poll ([24c8636](https://github.com/yildirimarda/agentloop/commit/24c86362182d02c2e304a83352b3b21e19063f98))

## [0.15.9](https://github.com/yildirimarda/agentloop/compare/v0.15.8...v0.15.9) (2026-09-13)


### Bug Fixes

* **automerge:** poll the check-runs REST API with visible errors — gh pr checks --json failed silently every iteration ([44bcfe9](https://github.com/yildirimarda/agentloop/commit/44bcfe9dc96114be9ebb169e423319a7dd1ae6f3))

## [0.15.8](https://github.com/yildirimarda/agentloop/compare/v0.15.7...v0.15.8) (2026-09-13)


### Bug Fixes

* **automerge:** re-trigger on synchronize, one watcher per PR, self-excluding checks poll; loop labels PRs deterministically ([c9e9ec6](https://github.com/yildirimarda/agentloop/commit/c9e9ec64dce6eba15c47c3c6fddf1b7d90f5570a))

## [0.15.7](https://github.com/yildirimarda/agentloop/compare/v0.15.6...v0.15.7) (2026-09-13)


### Bug Fixes

* exclude the automerge orchestration workflow from the CI verdict and failure-log fetch ([55fa08b](https://github.com/yildirimarda/agentloop/commit/55fa08b61c2e9e554cfd4aa4782a6143f23e14ef))

## [0.15.6](https://github.com/yildirimarda/agentloop/compare/v0.15.5...v0.15.6) (2026-09-13)


### Bug Fixes

* **automerge:** read repo settings and PR checks with GITHUB_TOKEN — fine-grained PATs cannot read check results; merge still uses the PAT ([b224304](https://github.com/yildirimarda/agentloop/commit/b224304f11d6bef68cee91bc82f9ddd92db0334c))

## [0.15.5](https://github.com/yildirimarda/agentloop/compare/v0.15.4...v0.15.5) (2026-09-13)


### Bug Fixes

* automerge watches PR checks where the auto-merge feature is unavailable ([2db05a0](https://github.com/yildirimarda/agentloop/commit/2db05a038fb8e43e18249296071e48c0f11b5df6))

## [0.15.4](https://github.com/yildirimarda/agentloop/compare/v0.15.3...v0.15.4) (2026-09-12)


### Bug Fixes

* forbid committing generated artifacts in the agent workflow rules ([e58d3f2](https://github.com/yildirimarda/agentloop/commit/e58d3f28049061eaabde4f22a00974dd5a704b11))

## [0.15.3](https://github.com/yildirimarda/agentloop/compare/v0.15.2...v0.15.3) (2026-09-12)


### Bug Fixes

* survive branch-protection 403 in github-setup; automerge falls back to watch-and-merge where native auto-merge is unavailable ([9642ec1](https://github.com/yildirimarda/agentloop/commit/9642ec1abe8ab007ae2769adc0792ac9a741be37))

## [0.15.2](https://github.com/yildirimarda/agentloop/compare/v0.15.1...v0.15.2) (2026-09-12)


### Bug Fixes

* let --init replace an untouched installer plan skeleton; real plans stay protected ([7bfcf4c](https://github.com/yildirimarda/agentloop/commit/7bfcf4ccd983dde4df7badad68f5cb57234447cd))

## [0.15.1](https://github.com/yildirimarda/agentloop/compare/v0.15.0...v0.15.1) (2026-09-03)


### Bug Fixes

* verify the post-merge pull before plan accounting — a swallowed pull failure produced false not-ticked warnings ([94cd9f9](https://github.com/yildirimarda/agentloop/commit/94cd9f96b00857e76d711242bc5ed43570984b0a))

## [0.15.0](https://github.com/yildirimarda/agentloop/compare/v0.14.0...v0.15.0) (2026-09-02)


### Features

* move plan-item ticking from the model to the loop — deterministic, forgettable no more ([46f7133](https://github.com/yildirimarda/agentloop/commit/46f71330e85535e8d46e4cfa0e015b18b3935c9e))

## [0.14.0](https://github.com/yildirimarda/agentloop/compare/v0.13.2...v0.14.0) (2026-09-02)


### Features

* token budget - compaction pruning, tool output caps, cache pinning, output discipline rules, optional headroom proxy ([f9650ea](https://github.com/yildirimarda/agentloop/commit/f9650ea34c0a7f23c80d4395b30cce330a296cf5))

## [0.13.2](https://github.com/yildirimarda/agentloop/compare/v0.13.1...v0.13.2) (2026-09-02)


### Bug Fixes

* retry CI log fetch, name the failing jobs, and teach fix sessions to reproduce via ci.yml commands first ([2ab8be7](https://github.com/yildirimarda/agentloop/commit/2ab8be75a9b53764341166853bcef37ad6f1ab98))

## [0.13.1](https://github.com/yildirimarda/agentloop/compare/v0.13.0...v0.13.1) (2026-09-02)


### Bug Fixes

* **ci:** open release PRs with a PAT so their checks run without maintainer approval ([7125246](https://github.com/yildirimarda/agentloop/commit/712524603c00ec813789c10e984c3ae5fce4d37b))
* detect plan-tick regressions after merge; teach conflict resolution to never untick other items ([dc6105b](https://github.com/yildirimarda/agentloop/commit/dc6105bd8c9047382a3afe462185965aad0435ee))

## [0.13.0](https://github.com/yildirimarda/agentloop/compare/v0.12.3...v0.13.0) (2026-09-02)


### Features

* --ambitious flag adds a product-vision pass to replan ([df28bd4](https://github.com/yildirimarda/agentloop/commit/df28bd4fe1a1fa64179ca3cd033d139ed12d2d35))

## [0.12.3](https://github.com/yildirimarda/agentloop/compare/v0.12.2...v0.12.3) (2026-09-01)


### Bug Fixes

* tell CI-fix sessions the plan tick is expected; document tick-travels-with-branch semantics ([767ac6b](https://github.com/yildirimarda/agentloop/commit/767ac6b4385780c4a1f8eb3992543a0548698ee2))

## [0.12.2](https://github.com/yildirimarda/agentloop/compare/v0.12.1...v0.12.2) (2026-08-31)


### Bug Fixes

* merge with AUTOMERGE_TOKEN so bot merges trigger release-please ([f2fb5f0](https://github.com/yildirimarda/agentloop/commit/f2fb5f0613e7219b2943e8eb221527cb92620621))

## [0.12.1](https://github.com/yildirimarda/agentloop/compare/v0.12.0...v0.12.1) (2026-08-31)


### Bug Fixes

* raise shellcheck severity from error to warning in CI and fix SC2164 finding ([#18](https://github.com/yildirimarda/agentloop/issues/18)) ([0ba93fa](https://github.com/yildirimarda/agentloop/commit/0ba93fa80d5ff3a8d3fb4d3971bbf40a8cbeead3))

## [0.12.0](https://github.com/yildirimarda/agentloop/compare/v0.11.1...v0.12.0) (2026-08-31)


### Features

* auto-replan on plan completion; installer --check/--uninstall; engine contract docs; update-diff summary; parser fixture tests ([1c99ed1](https://github.com/yildirimarda/agentloop/commit/1c99ed1bc3ebc3fd028e05a729fd2d46f6f304c7))
* codex engine, installer --only, shellcheck in agent image ([dcf3075](https://github.com/yildirimarda/agentloop/commit/dcf307524c6e6dae92d11e2d336d449cca6c8eaf))

## [0.11.1](https://github.com/yildirimarda/agentloop/compare/v0.11.0...v0.11.1) (2026-08-31)


### Bug Fixes

* verify work via the PR on GitHub, not lagging local refs; stream model reasoning in live view ([95874a9](https://github.com/yildirimarda/agentloop/commit/95874a98229b0f1d4996ea3f7d03cf0f3ba9ff3f))

## [0.11.0](https://github.com/yildirimarda/agentloop/compare/v0.10.0...v0.11.0) (2026-08-31)


### Features

* task mode waits for merge with CI auto-fix; readable live stream (real OpenCode schema); .agentloop.local per-machine overrides ([d229d70](https://github.com/yildirimarda/agentloop/commit/d229d70bfc7af5b368189cebb535b5b1448a536c))

## [0.10.0](https://github.com/yildirimarda/agentloop/compare/v0.9.0...v0.10.0) (2026-08-30)


### Features

* task mode now waits for merge with CI auto-fix; readable live stream in terminal ([ab83d69](https://github.com/yildirimarda/agentloop/commit/ab83d69af499c7b7bdf367b05536e2449e084951))

## [0.9.0](https://github.com/yildirimarda/agentloop/compare/v0.8.0...v0.9.0) (2026-08-30)


### Features

* reclassify release.yml as user-owned — projects customize release-type ([08080f1](https://github.com/yildirimarda/agentloop/commit/08080f16cbb50a22949c066d5865af70aa876ec0))

## [0.8.0](https://github.com/yildirimarda/agentloop/compare/v0.7.0...v0.8.0) (2026-08-30)


### Features

* auto-retry failed CI by feeding the failing log back to the agent (--ci-retries) ([565a86f](https://github.com/yildirimarda/agentloop/commit/565a86f479b851971bb18d0f47ea4ade2a815e8a))

## [0.7.0](https://github.com/yildirimarda/agentloop/compare/v0.6.1...v0.7.0) (2026-08-29)


### Features

* create the work branch in bash so the agent can never dirty main ([92cd6b4](https://github.com/yildirimarda/agentloop/commit/92cd6b454a511fc9b3efe87d37484f16ec67f924))

## [0.6.1](https://github.com/yildirimarda/agentloop/compare/v0.6.0...v0.6.1) (2026-08-28)


### Bug Fixes

* pre-create volume mount points in agent image — fresh volumes were root-owned (EACCES) ([96cf3cf](https://github.com/yildirimarda/agentloop/commit/96cf3cf4659118a57480ecc388e3be7e64d6bfe0))

## [0.6.0](https://github.com/yildirimarda/agentloop/compare/v0.5.1...v0.6.0) (2026-08-28)


### Features

* support multiple required status checks (comma-separated CHECK) ([09ead3c](https://github.com/yildirimarda/agentloop/commit/09ead3c7d925738f4a350b44e66c9c0e554307ca))

## [0.5.1](https://github.com/yildirimarda/agentloop/compare/v0.5.0...v0.5.1) (2026-08-28)


### Bug Fixes

* read CI verdict via Actions API; document required Actions permissions and setup order ([26db55d](https://github.com/yildirimarda/agentloop/commit/26db55d671ba6cfb5f4b08eb478784864e6ca704))

## [0.5.0](https://github.com/yildirimarda/agentloop/compare/v0.4.0...v0.5.0) (2026-08-28)


### Features

* let the agent propose CI changes via ci-proposals/ instead of touching workflows ([39b4591](https://github.com/yildirimarda/agentloop/commit/39b4591cbeb71078c471914bf88e98537eaa5250))

## [0.4.0](https://github.com/yildirimarda/agentloop/compare/v0.3.0...v0.4.0) (2026-08-28)


### Features

* keep existing CI untouched and auto-detect the required check name ([dc5e41b](https://github.com/yildirimarda/agentloop/commit/dc5e41b70ec3cba8c8db3e47e9d222efc8d6b62f))

## [0.3.0](https://github.com/yildirimarda/agentloop/compare/v0.2.0...v0.3.0) (2026-08-28)


### Features

* format detection, --replan converter, CHECK passthrough ([b09dcc9](https://github.com/yildirimarda/agentloop/commit/b09dcc90204e1290e855f5a4aa49f8e5bb18ac6e))

## [0.2.0](https://github.com/yildirimarda/agentloop/compare/v0.1.3...v0.2.0) (2026-08-28)


### Features

* detect non-checkbox plans, make --replan the format converter, guide next steps when plan completes ([5e3dd5e](https://github.com/yildirimarda/agentloop/commit/5e3dd5ec638277d04b7e4c690c45a7a15f758c77))

## [0.1.3](https://github.com/yildirimarda/agentloop/compare/v0.1.2...v0.1.3) (2026-08-24)


### Bug Fixes

* restore personalized repo URLs and correct installed-files tree in docs ([e72f2fc](https://github.com/yildirimarda/agentloop/commit/e72f2fce8ed1db307b7071cf7eb031452ab7c169))

## [0.1.2](https://github.com/yildirimarda/agentloop/compare/v0.1.1...v0.1.2) (2026-08-24)


### Bug Fixes

* keep installer help in sync and make template CI green on empty repos ([bc2646f](https://github.com/yildirimarda/agentloop/commit/bc2646fb1c15555d5f289673c94b5a92fb2bdd2c))

## [0.1.1](https://github.com/yildirimarda/agentloop/compare/v0.1.0...v0.1.1) (2026-08-24)


### Bug Fixes

* set git identity in test suite so CI runners can commit ([2ed4a19](https://github.com/yildirimarda/agentloop/commit/2ed4a1900443706b59d08b486720b6443c005ba5))

## 0.1.0 (2026-08-23)

Initial release.

- Plan-driven autonomous loop (`run.sh`): deterministic item selection,
  merge-waiting, repo-state verification, discovery with growth cap
- Two engines: OpenCode + OpenRouter free models (default), Claude Code +
  Anthropic (`--engine claude`) with per-session cost reporting
- Graphify knowledge-graph integration over MCP for both engines
- Docker sandbox with git/gh/uv/terraform/java/spark toolchain
- Fully containerized GitHub access: agent pushes, PR polling and repo setup
  (`run.sh --github-setup`) all run in-container with keychain tokens — the
  host needs no gh login or GitHub credentials
- GitHub side: branch protection, auto-merge, release-please, labels
- Installer with managed/user file classes, `--update`, `--ref` pinning,
  `--model` flags, `--dry-run`
