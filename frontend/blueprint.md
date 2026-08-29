# Chand — Frontend Blueprint (Vanilla Stack)

> Living reference doc. Update this as decisions change — don't redo groundwork twice.

## 0. Why this doc exists
Chand's frontend is being rebuilt from React to plain HTML/CSS/JS so the code stays fully
understandable while the project is being learned from the ground up. This doc locks down
the structure, naming, and design system once, so every new page reuses the same skeleton
instead of reinventing it.


The plan: build it simple and honest now → later, once more comfortable, refactor into
something polished (possibly back to a framework, possibly not).

---

## 1. Tech approach

- **No build step.** Plain `.html`, `.css`, `.js`. Open with a local static server
  (e.g. `npx serve`, VS Code Live Server, or Go's own `http.FileServer` later) — not `file://`,
  so `fetch()` calls behave correctly once the backend is wired in.
- **Multi-page app (MPA)**, not a single-page app. Each page is its own `.html` file. This
  matches "plain and simple" and avoids needing a client-side router.
- **MVC-lite, per page:**
  - **Model** — plain JS module owning state + data access (`fetch` calls, localStorage for
    now, later real API calls). No DOM code.
  - **View** — plain JS module that takes state and renders/updates DOM nodes. No fetch calls,
    no business logic.
  - **Controller** — plain JS module that wires up event listeners, calls the model, then
    tells the view to re-render. This is the only file that touches both.
  - This keeps each page's JS in 3 small files instead of one tangled script, and maps
    cleanly onto a real backend later (Model → API client, Controller → route handler feel).
- **Monolith-with-microservice-feel:** one repo, one deploy unit for now, but each page's
  `model.js` talks to the backend through a narrow, page-scoped set of functions (e.g.
  `authModel.js` only calls `/api/auth/*`). When/if a piece needs to become its own service
  later, the boundary is already drawn.

---

## 2. Folder structure

```
chand-frontend/
├── index.html                  → Landing page
├── login.html
├── dashboard.html               → "main page" (select / create project)
├── workspace.html                → TBD, defined later
├── ic-editor.html                → TBD, defined later
├── settings.html                  → TBD, defined later
├── contact.html
│
├── assets/
│   ├── css/
│   │   ├── tokens.css            → design tokens (colors, type, spacing) — single source of truth
│   │   ├── base.css               → resets, base element styles, typography defaults
│   │   ├── components.css          → buttons, nav, cards, forms, badges — shared UI pieces
│   │   └── pages/
│   │       ├── landing.css
│   │       ├── login.css
│   │       ├── dashboard.css
│   │       └── ...one per page, page-specific only
│   │
│   ├── js/
│   │   ├── shared/
│   │   │   ├── nav.js              → header/footer behavior shared across pages
│   │   │   └── api.js               → thin fetch wrapper (base URL, error handling)
│   │   └── pages/
│   │       ├── landing/
│   │       │   └── landing.controller.js   (landing has no real model/view split, it's static)
│   │       ├── login/
│   │       │   ├── login.model.js
│   │       │   ├── login.view.js
│   │       │   └── login.controller.js
│   │       ├── dashboard/
│   │       │   ├── dashboard.model.js
│   │       │   ├── dashboard.view.js
│   │       │   └── dashboard.controller.js
│   │       └── ...same 3-file pattern per interactive page
│   │
│   ├── fonts/                      → self-hosted font files (see §3)
│   └── img/
│       └── logo.svg
│
└── blueprint.md                    → this file
```

**Rule of thumb:** if a page is static (landing, contact), it doesn't need the full
model/view/controller split — a single `<page>.controller.js` for interactivity (nav toggle,
form validation feel) is enough. Once a page fetches/stores real data (login, dashboard,
workspace), it gets the full 3-file split.

---

## 3. Design system

Direction: **keep the existing cream-paper / circuit-blue identity**, but pull it toward
Anthropic's restraint — muted, warm neutrals, generous whitespace, one confident accent color,
no gradients-for-decoration, typography doing most of the visual work.

### 3.1 Color tokens (`tokens.css`)

| Token | Value (starting point) | Use |
|---|---|---|
| `--color-paper` | `#F5F0E6` | page background, warm cream |
| `--color-paper-raised` | `#FAF7F0` | cards, panels sitting above the page |
| `--color-ink` | `#20201C` | primary text |
| `--color-ink-soft` | `#5B5850` | secondary text, captions |
| `--color-border` | `#E3DCC9` | hairline borders, dividers |
| `--color-circuit-blue` | `#2B4C7E` | primary accent — links, CTAs, active states |
| `--color-circuit-blue-soft` | `#EAF0F8` | accent backgrounds (badges, hover) |
| `--color-signal` | `#C4622D` | single warm accent for emphasis/CTA (Anthropic-style burnt orange), used sparingly |
| `--color-danger` | `#B23A2E` | errors only |
| `--color-success` | `#3D7A4C` | success states only |

Rule: **one accent does the talking per screen.** Don't mix `--color-signal` and
`--color-circuit-blue` as competing CTAs on the same view.

### 3.2 Typography

- **Headings:** a geometric sans (what the React version used) — keep it, it reads
  confident and technical. e.g. `Space Grotesk`.
- **Body text:** a serif for long-form/marketing copy (`Source Serif 4`), sans for UI chrome
  (buttons, nav, form labels) so the interface doesn't feel like an essay.
- **Technical/monospace:** for code, HDL snippets, pin labels, badges — e.g. `JetBrains Mono`
  or `IBM Plex Mono`.
- Self-host these three under `assets/fonts/` once chosen — don't depend on a CDN for the
  design identity.

### 3.3 Spacing & layout

- 8px base spacing scale: `--space-1: 8px` through `--space-8: 64px`.
- Max content width: `1120px`, centered, with `--space-4` (32px) side padding on mobile.
- Existing responsive breakpoints carry over: nav collapses < 720px, cards stack < 860px.

### 3.4 Shared components (`components.css`)

Build these once, reuse everywhere:
- `.btn` (`.btn--primary`, `.btn--ghost`)
- `.nav` (header bar, used on every page except maybe workspace fullscreen mode)
- `.card`
- `.badge` (e.g. the "coming soon" badge)
- `.form-field` (label + input + error text pattern — needed for login, settings, contact)
- `.footer`

---

## 4. Page inventory

| # | Page | File | Status | Notes |
|---|---|---|---|---|
| 1 | Landing | `index.html` | **Next up** | Port the existing React landing 1:1 in structure — header, hero, static workspace preview, 3 feature cards, footer. Plain HTML/CSS, minimal JS (nav only). |
| 2 | Login | `login.html` | Next after landing | Simple form now; will iterate once auth storage is decided. Model layer stubs the API call so swapping in real auth later doesn't touch the view. |
| 3 | Dashboard / project select | `dashboard.html` | Defined, not detailed | Select existing project or create new. Needs a project-card component (reuses `.card`). |
| 4 | Workspace | `workspace.html` | **TBD — full spec later** | The circuit-building canvas itself. Biggest page by far; gets its own design pass. |
| 5 | IC creation/definition | `ic-editor.html` | **TBD — full spec later** | |
| 6 | Settings | `settings.html` | **TBD — contents undecided** | Placeholder page + nav entry for now. |
| 7 | Contact | `contact.html` | Simple, low priority | Portfolio-facing page; simple form, no backend dependency yet. |

Routes not yet backed by a page (`/try`, `/signup`) get created as their real pages come up —
`/try` likely becomes the dashboard or workspace depending on whether trial users skip login.

---

## 5. Build order (suggested)

1. `tokens.css` + `base.css` + `components.css` — the shared skeleton, built once against the
   landing page, then reused everywhere.
2. **Landing page** — proves out the design system with real content.
3. **Login page** — first page with real interactivity (form validation, model/view/controller
   split for real).
4. **Dashboard** — first page with a list/collection UI (project cards).
5. **Contact** — quick, reuses the form pattern from login.
6. **Settings** — placeholder shell.
7. **Workspace** and **IC editor** — scoped separately once specced out; likely need canvas/SVG
   work beyond this basic toolkit.

---

## 6. Open questions (fill in as decided)

- [ ] Font choices finalized and self-hosted?
- [ ] Auth storage approach for login (JWT in cookie? localStorage? session?) — affects
      `login.model.js` and `api.js`.
- [ ] Does workspace need its own nav-less fullscreen shell, or does it reuse the standard header?
- [ ] Settings page contents.
- [ ] Contact form: does it actually submit anywhere, or is it a static mailto/portfolio piece?
