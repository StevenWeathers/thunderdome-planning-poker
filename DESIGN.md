---
version: alpha
name: Thunderdome
description: >-
  Open source agile collaboration app (Planning Poker, retrospectives, story mapping, check-ins).
  Friendly, utilitarian and high-contrast, with equal-weight light and dark themes.
colors:
  # Brand
  primary: '#4f46e5' # indigo-600: links, active nav (light)
  primary-dark: '#818cf8' # indigo-400: links (dark)
  accent: '#ffdd57' # "yellow-thunder": active nav, hover and highlights (dark), brand marks
  focus: '#a855f7' # purple-500 input focus ring (light); purple-400 #c084fc in dark
  # Surfaces: light
  background: '#f3f4f6' # gray-100
  surface: '#ffffff'
  surface-muted: '#f9fafb' # gray-50
  surface-sunken: '#e5e7eb' # gray-200
  # Surfaces: dark
  background-dark: '#111827' # gray-900
  surface-dark: '#1f2937' # gray-800
  surface-raised-dark: '#374151' # gray-700 inputs, nested cards
  # Text
  text: '#111827' # gray-900
  text-secondary: '#374151' # gray-700
  text-muted: '#6b7280' # gray-500
  text-dark: '#ffffff'
  text-secondary-dark: '#d1d5db' # gray-300
  text-muted-dark: '#9ca3af' # gray-400
  # Semantic actions: light / dark pairs
  success: '#22c55e' # green-500
  success-dark: '#84cc16' # lime-500
  info: '#3b82f6' # blue-500
  info-dark: '#38bdf8' # sky-400
  danger: '#ef4444' # red-500
  danger-dark: '#f87171' # red-400
  neutral: '#9ca3af' # gray-400
  on-action-light: '#ffffff'
  on-action-dark: '#1f2937' # gray-800
typography:
  display:
    fontFamily: Rajdhani
    fontSize: 2.25rem
    fontWeight: 500
    lineHeight: 2.5rem
  headline:
    fontFamily: Rajdhani
    fontSize: 1.875rem
    fontWeight: 500
    lineHeight: 2.25rem
  title:
    fontFamily: Rajdhani
    fontSize: 1.5rem
    fontWeight: 500
    lineHeight: 2rem
  body-lg:
    fontFamily: system-ui
    fontSize: 1.125rem
    fontWeight: 400
    lineHeight: 1.75rem
  body:
    fontFamily: system-ui
    fontSize: 0.875rem
    fontWeight: 400
    lineHeight: 1.25rem
  label:
    fontFamily: system-ui
    fontSize: 0.875rem
    fontWeight: 600
    lineHeight: 1.25rem
  caption:
    fontFamily: system-ui
    fontSize: 0.75rem
    fontWeight: 400
    lineHeight: 1rem
rounded:
  sm: 0.25rem
  md: 0.375rem
  lg: 0.5rem
  xl: 0.75rem
  2xl: 1rem
  full: 9999px
spacing:
  xs: 0.25rem
  sm: 0.5rem
  md: 1rem
  lg: 1.5rem
  xl: 2rem
components:
  button-primary:
    backgroundColor: '{colors.success}'
    textColor: '{colors.on-action-light}'
    typography: '{typography.label}'
    rounded: '{rounded.lg}'
    padding: 8px 16px
  button-primary-dark:
    backgroundColor: '{colors.success-dark}'
    textColor: '{colors.on-action-dark}'
    rounded: '{rounded.lg}'
    padding: 8px 16px
  button-secondary:
    backgroundColor: '{colors.neutral}'
    textColor: '{colors.on-action-light}'
    rounded: '{rounded.lg}'
    padding: 8px 16px
  button-danger:
    backgroundColor: '{colors.danger}'
    textColor: '{colors.on-action-light}'
    rounded: '{rounded.lg}'
    padding: 8px 16px
  text-input:
    backgroundColor: '{colors.background}'
    textColor: '{colors.text}'
    typography: '{typography.body-lg}'
    rounded: '{rounded.lg}'
    padding: 12px 20px
  text-input-dark:
    backgroundColor: '{colors.surface-raised-dark}'
    textColor: '{colors.text-dark}'
    rounded: '{rounded.lg}'
    padding: 12px 20px
  modal:
    backgroundColor: '{colors.surface}'
    textColor: '{colors.text}'
    rounded: '{rounded.lg}'
    padding: 24px
  modal-dark:
    backgroundColor: '{colors.surface-dark}'
    textColor: '{colors.text-dark}'
    rounded: '{rounded.lg}'
    padding: 24px
  card:
    backgroundColor: '{colors.surface}'
    textColor: '{colors.text}'
    rounded: '{rounded.xl}'
    padding: 24px
  nav-link-active:
    textColor: '{colors.primary}'
    typography: '{typography.label}'
    padding: 12px 16px
  badge:
    backgroundColor: '{colors.surface-sunken}'
    textColor: '{colors.text-secondary}'
    typography: '{typography.caption}'
    rounded: '{rounded.full}'
    padding: 2px 10px
---

# Thunderdome Design System

## Overview

Thunderdome is a collaboration tool that people use live, together, in meetings: voting on stories, writing retro
cards, moving story-map items. The interface is therefore **clear, calm and fast to read**, with generous contrast,
large tap targets and very little decoration. The personality comes from two places: the condensed, techy
**Rajdhani** display face, and a single electric **yellow-thunder** (`#ffdd57`) accent that appears on the dark theme
and in brand moments (hero check marks, section title rules).

Light and dark themes are both first class (Tailwind `dark:` class strategy, user-selectable and defaulting to the OS
preference). Every surface, text and action color has a dark counterpart; design both together. The UI is also
fully localized (including right-to-left Persian), so layouts use logical properties (`ps-`, `pe-`, `start-`, `end-`,
`border-s-`) and never assume text length.

## Colors

The neutral scale is Tailwind **gray**; it carries almost all of the UI.

- **Light theme:** page background `gray-100`, cards and modals `white`, inputs `gray-100`, body text `gray-700` to
  `gray-900`, secondary text `gray-500` to `gray-600`.
- **Dark theme:** page background `gray-900`, cards and modals `gray-800`, inputs and nested panels `gray-700`,
  body text `white` to `gray-300`, secondary text `gray-400`.
- **Primary / navigation:** `indigo-600` (light) and `indigo-400` (dark) for links. The active navigation item uses
  indigo in light and **yellow-thunder** in dark, with a 4px underline (horizontal nav) or start border (mobile).
  Hover on links in the dark theme goes to yellow-thunder.
- **Focus:** text inputs show a 2px `purple-500` ring (`purple-400` in dark). Buttons use a 4px ring in a lighter
  tint of their own color.
- **Semantic actions** change *shade* between themes rather than staying fixed. In light, solid `500` fill with
  **white** text. In dark, a lighter fill with **gray-800** text, which keeps contrast on dark surfaces:

  | Action  | Light       | Dark       |
  | ------- | ----------- | ---------- |
  | Success | green-500   | lime-500   |
  | Info    | blue-500    | sky-400    |
  | Danger  | red-500     | red-400    |
  | Neutral | gray-400    | gray-400   |
  | Accent  | purple-500, teal-500 and others as the same pattern |

- **Status tints:** badges and alerts use `*-100` backgrounds with `*-800` text in light, and `*-900` backgrounds with
  `*-300` text in dark.

## Typography

- **Display and headings:** `Rajdhani` (served by the app from `ui/src/fonts.css`, weight 500, fallback `Arial Narrow`, `sans-serif`) via the
  `font-rajdhani` utility. Used for page titles, hero text and section headings, typically `text-2xl` to `text-4xl`
  and often bold.
- **Body and UI:** the Tailwind default system sans stack. `text-sm` is the workhorse (labels, tables, menus),
  `text-lg` for form inputs, `text-xs` for captions and metadata.
- **Weights:** `font-semibold` for labels, buttons and active states; `font-bold` for headings; `font-medium` for
  nav links and buttons.
- Keep line lengths short in dense views (tables, cards); allow wrapping everywhere for translations.

## Layout

- Standard Tailwind 4px spacing scale. Card and modal padding is `p-4`, growing to `xl:p-6`; form fields use
  `px-5 py-3`; buttons `px-4 py-2`.
- Responsive breakpoints are Tailwind defaults. The header collapses to a mobile menu below `lg`. Modals are
  `w-full` with `mx-4` on mobile and `md:w-2/3 lg:w-3/5 xl:w-1/3` on larger screens.
- Pages are a centered column on a `gray-100` / `gray-900` canvas; app areas (teams, organizations, projects) add a
  side navigation. Real-time boards (poker, retro, storyboard) use the full viewport width.
- Use `gap-*` over margins between siblings. Use logical (RTL-safe) spacing utilities.

## Elevation & Depth

Depth is subtle and mostly tonal: lighter or darker gray steps separate page, card and input. Shadows are soft and
reserved for things that float.

- Cards and tables: `shadow`, `shadow-sm` or `shadow-md`.
- Menus, popovers and modal panels: `shadow-lg` or `shadow-xl`.
- Modal scrim: `gray-900` at 75% opacity over the page.
- Transitions are `300ms` (`transition-all duration-300`) for hovers, nav underlines and input focus.

## Shapes

Rounded, friendly corners throughout; no sharp rectangles.

- `rounded-lg` (8px): buttons, inputs, modals, menus. The default.
- `rounded-xl` / `rounded-2xl` (12 / 16px): feature cards, hero panels and large containers.
- `rounded` / `rounded-md`: small chips, code blocks, table elements.
- `rounded-full`: avatars, pill badges, icon buttons and toggles.
- Checklist boxes use `0.25rem`.

Icons are line icons from a Lucide-style set (e.g. `X`, `Check`), sized `w-4 h-4` inline and `w-5 h-5` to `size 24`
in controls. Icons never carry meaning alone: pair them with a label or `aria-label` (and `sr-only` text).

## Components

- **Buttons** (`SolidButton`, `HollowButton`): inline-flex, centered, `rounded-lg`, `px-4 py-2`, `font-medium`,
  4px focus ring, no outline. Color is chosen by a `color` prop (green is the default primary action). Disabled is
  `opacity-50` with `cursor-not-allowed`. `HollowButton` is the outlined, lower-emphasis variant.
- **Text inputs** (`forms/TextInput`): filled, borderless, `rounded-lg`, `px-5 py-3`, `text-lg`, `gray-100` fill
  (`gray-700` dark), 2px purple focus ring, `transition-all duration-300`. Optional start/end icon with 48px padding
  (`ps-12` / `pe-12`) on that side.
- **Modal:** fixed full-screen scrim, centered white (`gray-800` dark) panel with `rounded-lg shadow-xl`, a close
  `X` button at the top end corner (`gray-400`, hover `gray-200` fill).
- **Header and navigation:** top bar with underline-style active indicators (4px, rounded top corners); the active
  item is indigo / yellow-thunder, others `gray-700` / `gray-300`. A side navigation serves in-app areas.
- **Cards:** white / `gray-800` surfaces, `rounded-lg` to `rounded-xl`, `shadow`, padding `p-4` to `p-6`. Poker
  point cards and user cards are the signature tiles: compact, high-contrast and tappable.
- **Badges:** small pills, `text-xs`, tinted background with matching dark text.
- **Tables** (`table/`): `text-sm`, row separation by tone, actions in a trailing `ActionsMenu`.
- **Notifications:** transient toasts through the `notifications` prop; success and error use the semantic colors.
- **Banners:** full-width strips for new version and subscription prompts; use the info or accent colors.

## Do's and Don'ts

**Do**

- Design every screen in light and dark, and pick the dark-theme action shade (lime, sky, red-400) with gray-800
  text, not the light fill.
- Use yellow-thunder sparingly: active/hover states on dark and brand moments only.
- Keep focus visible (rings on inputs and buttons) and keep `aria-label`s on icon-only controls.
- Use logical properties so layouts mirror correctly for right-to-left languages. Symmetric utilities (`px-`, `py-`,
  `mx-`, `gap-`) are safe. Replace one-sided ones: `pl/pr` with `ps/pe`, `ml/mr` with `ms/me`, `left/right` with
  `start/end`, `border-l/r` with `border-s/e`, `text-left/right` with `text-start/end`.
- Prefer `rounded-lg`, `text-sm` and the existing gray surface steps over new values.

**Don't**

- Don't use pure black or arbitrary hex values; stay on the Tailwind gray scale plus the named accents.
- Don't put white text on the light dark-theme action fills (lime, sky, red-400); they fail contrast.
- Don't hardcode user-facing text or assume English string lengths.
- Don't rely on color alone for state (votes, status, errors); add text or an icon.
- Don't add heavy shadows, gradients or decorative motion to working screens.
