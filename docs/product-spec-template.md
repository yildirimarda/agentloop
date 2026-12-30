# Product spec: <app name>

<!--
HOW TO USE THIS FILE
- Copy it into BOTH platform repos (Android and Apple) as SPEC.md and keep the two copies identical.
  The spec is the single source of truth for WHAT the app does; each repo's PLAN.md says HOW and in
  which order that platform builds it (see "Deriving a PLAN.md" in docs/SETUP.md).
- Every feature, endpoint and token has a stable ID (F-01, API-01, T-color-primary). PLAN.md items cite
  these IDs, so "done" is checkable and the two platforms stay comparable
  (`./run.sh --coverage SPEC.md --against ../other-repo/PLAN.md` lists what no plan item or test mentions).
- Write for an agent that has never seen the app: concrete values, no "etc.", no "as usual".
- Delete these comments and any section that does not apply (say "none" rather than leaving it empty).
-->

## 1. Overview

- **What it is** (two sentences):
- **Who uses it, and for what job:**
- **Platforms:** Android (Kotlin, Jetpack Compose) · iOS (Swift, SwiftUI) · macOS (Swift, SwiftUI) <!-- strike what you do not build -->
- **Out of scope for this version:**

## 2. Features

<!-- One row per feature. Order = build order. Acceptance criteria are testable statements, not wishes. -->

| ID | Feature | Acceptance criteria | Platforms | Depends on |
|---|---|---|---|---|
| F-01 | Sign in | Given valid credentials, when the user submits, then the home screen shows. Given invalid credentials, then an error `auth.invalid` is shown and the form keeps its input. | all | API-01 |
| F-02 | <next feature> | | | |

### Screens and navigation

<!-- A list is enough: screen name, what it shows, where each action leads. -->

- **Home** — shows …; tapping a row opens **Detail**; the toolbar button opens **Settings**.

## 3. API contract

<!-- The one place both clients get the backend from. If the API already has an OpenAPI file, link it
     here and list only the endpoints the app uses. -->

- **Base URL:** `https://api.example.com/v1` (staging: `https://staging.api.example.com/v1`)
- **Auth:** `Authorization: Bearer <token>`; the token comes from API-01 and lasts 1 hour.
- **Errors:** every non-2xx response is `{ "code": "auth.invalid", "message": "…" }`; clients show text by `code`, never by `message`.

| ID | Method and path | Request | Response | Errors |
|---|---|---|---|---|
| API-01 | `POST /sessions` | `{ "email": string, "password": string }` | `201 { "token": string, "expiresAt": ISO-8601 }` | `401 auth.invalid` |
| API-02 | `GET /items` | query `cursor?: string` | `200 { "items": [Item], "next": string \| null }` | `401 auth.expired` |

**Item** `{ "id": string, "title": string, "createdAt": ISO-8601 }`

<!-- Dates are ISO-8601 UTC strings. Money is integer minor units. Say so once, here. -->

## 4. Design tokens

<!-- Named values both platforms implement. Android: resources and a Compose theme. Apple: asset catalog
     colors and a Swift enum. Names are identical on both; only the code form differs. -->

**Colors** (light / dark)

| Token | Light | Dark | Used for |
|---|---|---|---|
| `color.primary` | `#0A66C2` | `#6CB0F5` | buttons, links |
| `color.background` | `#FFFFFF` | `#101214` | screen background |
| `color.error` | `#B3261E` | `#F2B8B5` | error text and borders |

**Typography** — `type.title` 22/28 semibold · `type.body` 16/24 regular · `type.caption` 12/16 regular (size/line height in points or dp; system font on both platforms)

**Spacing and shape** — `space.1` 4 · `space.2` 8 · `space.3` 16 · `space.4` 24 · `radius.card` 12 · `radius.button` 8

**Icons:** <!-- SF Symbols on Apple, Material Symbols on Android; list the name pair per icon -->

## 5. Behaviour rules that cut across features

- **Offline:** <!-- what works without a network, what is cached -->
- **Loading and empty states:** <!-- every list has a skeleton and an empty message -->
- **Accessibility:** every control has a label; text scales with the system setting; contrast follows the tokens above.
- **Localization:** <!-- languages; all text through string resources -->
- **Privacy and permissions:** <!-- data collected, permissions requested and why -->

## 6. Test data and acceptance

- **Test account:** `demo@example.com` / the password in the secrets store <!-- never write a real secret here -->
- **Fixtures:** <!-- where fixture JSON for the API lives, so both platforms test against the same responses -->
- **The app is accepted when:** every F-xx above passes its acceptance criteria on every listed platform, unit tests pass in CI, and screenshots of each screen match the design.

## 7. Open questions

<!-- Anything undecided. An agent must stop and ask (PR with the `blocked` label) rather than guess. -->

-
