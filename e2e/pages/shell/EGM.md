# Shell Home Page Object

## Overview

Provides the Playwright Page Object Model for the authenticated home shell (`/`), covering the Event Feeds and Menu launcher tabs, upcoming event quick-RSVP cards, and personal liturgical duty confirmations.

## Interface

- `HomePage` (`[home.page.ts:HomePage]`): Extends `BasePage`; exposes tab switching (`openFeedsTab`, `openMenuTab`), launcher assertions/navigation (`expectRendered`, `expectVisibleTiles`, `expectHiddenTiles`, `openTile`), event feed helpers (`expectFeedEventVisible`, `clickFeedRsvp`, `expectFeedRsvpPressed`), and liturgical duty helpers (`expectLiturgicalDutyVisible`, `confirmLiturgicalDuty`, `expectLiturgicalDutyStatus`).

## Invariants

- `expectRendered` requires an `h1` greeting matching `/^(Halo,|Selamat datang di Domus)/` and verifies the `"Organisasi"`, `"Kegiatan"`, and `"Pengguna"` launcher links under the `"Menu"` tab (`[home.page.ts:expectRendered]`).
- `expectFeedRsvpPressed` waits until the RSVP choice button's `aria-pressed` attribute equals `"true"` (`[home.page.ts:expectFeedRsvpPressed]`).

## Side Effects

- Mutates event RSVP status and liturgical duty confirmation state through browser clicks (`[home.page.ts:clickFeedRsvp]`, `[home.page.ts:confirmLiturgicalDuty]`).

## Verification

- Run: `bun run typecheck` (or `bun run e2e` from `e2e/`)
