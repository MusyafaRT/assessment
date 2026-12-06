# Expense Tracker Design System

Version 1.2. Source of truth for tokens: `tokens.css`. Read the rules in this file before changing any color.

## Changelog

**1.2** (responsiveness review)

- Added `xs` breakpoint at 360px; removed the unlisted 360px special cases (8A.1, 8A.3, 8A.4).
- Display size is now three tokens (32, 28, 24) in `rem`, chosen by fit-to-width (8A.3).
- Bottom padding for the floating button is derived from the button size and safe area (8A.5).
- Added left/right safe areas and `viewport-fit=cover` (8A.5).
- Added transaction list layout for md and lg, page padding for md, and sheet width at sm (8A.1, 8A.2, 8A.7).
- Mobile default for category breakdown changed from table to horizontal bars with values (8A.6).
- Added virtual keyboard rules (8A.7) and a navigation note (8A.10).
- Test matrix corrected and extended with boundary widths, 1440px, 200% font, landscape notch, keyboard (8A.9).
- Fixed contrast inconsistencies: link color, neutral-500 on tinted surfaces, chart fills (sections 3, 4, 10).
- Listed the dark theme tokens that are still missing (section 3).

Items marked **[verify]** are estimates and must be measured before this version is treated as final.

## 1. Product context

A personal expense tracker used daily, mostly on phones, to log spending quickly and understand where money goes. The primary job is to make the balance and the spending pattern readable at a glance. Currency is Indonesian Rupiah (IDR).

Design implications:

- Numbers are the content. They must be legible, aligned, and easy to compare.
- Income and expense must be distinguishable without relying on color alone.
- The interface should feel calm and trustworthy, not like a finance terminal and not like a game.

## 2. What changed from the original palette

The original palette (`#cde8e5`, `#eef7ff`, `#7ab2b2`, `#4d869c`, `#ffa1a1`) has a good identity: a soft teal family. It has four problems:

| Problem                                             | Evidence             | Fix                                                                                  |
| --------------------------------------------------- | -------------------- | ------------------------------------------------------------------------------------ |
| The accent `#7ab2b2` fails as text on white         | 2.38:1 (needs 4.5:1) | Text and buttons use a darker teal ramp (`brand-600` and up)                         |
| `#ffa1a1` fails as text or icon on white            | 1.93:1               | Expense uses a deeper red (`#b83a33`, 5.69:1) and a pale tint for backgrounds only   |
| `#eef7ff` is nearly indistinguishable from white    | 1.08:1 against white | Kept only as a subtle surface tint with a visible border                             |
| No neutrals, no semantic income color, no dark mode | Missing roles        | Added a teal-tinted neutral ramp, income green, warning amber, and a full dark theme |

The original hues are kept. `#cde8e5` becomes `brand-100`, `#7ab2b2` becomes `brand-300`, `#4d869c` becomes `brand-500`. The brand stays recognizable.

## 3. Palette

### Brand (teal)

| Token     | Hex     | Use                                                                                                                |
| --------- | ------- | ------------------------------------------------------------------------------------------------------------------ |
| brand-50  | #F2F9F8 | Subtle tinted background                                                                                           |
| brand-100 | #CDE8E5 | Selected rows, chip fills (original primary)                                                                       |
| brand-200 | #A9D6D2 | Chart secondary fill (decorative only, see section 4 chart rules)                                                  |
| brand-300 | #7AB2B2 | Decorative accents (original accent). Chart fill only with direct labels, see section 4                            |
| brand-500 | #4D869C | Icons, focus rings, chart primary fill. **Not for text or links** (about 4.0:1 on white **[verify]**, below 4.5:1) |
| brand-600 | #2F6B7F | Primary button background (white text 5.95:1)                                                                      |
| brand-700 | #245667 | Link text, primary button hover, pressed                                                                           |
| brand-800 | #1B4250 | Text on brand-100 (8.38:1)                                                                                         |

### Neutral (teal-tinted slate)

| Token       | Hex     | Use                                                                                                                                   |
| ----------- | ------- | ------------------------------------------------------------------------------------------------------------------------------------- |
| neutral-0   | #FFFFFF | Page surface (light)                                                                                                                  |
| neutral-50  | #F5F9FA | Page background (light)                                                                                                               |
| neutral-100 | #E6EEF0 | Dividers, subtle borders                                                                                                              |
| neutral-200 | #CFDDE1 | Input borders, card borders                                                                                                           |
| neutral-500 | #64767D | Placeholder and disabled text, **only on neutral-0** (4.74:1). On neutral-50 it is about 4.5:1 **[verify]**, so do not place it there |
| neutral-600 | #52646B | Secondary text (5.84:1 on neutral-50)                                                                                                 |
| neutral-900 | #15262D | Primary text (15.59:1 on white)                                                                                                       |

### Semantic

| Token   | Light                     | Light background                | Use                                               |
| ------- | ------------------------- | ------------------------------- | ------------------------------------------------- |
| expense | #B83A33 (5.69:1 on white) | #FDE9E7 (4.87:1 for text on it) | Expense amounts, over-budget, destructive actions |
| income  | #23704F (6.00:1 on white) | #E2F3EA (5.21:1)                | Income amounts, positive balance, under-budget    |
| warning | #94590F (5.68:1 on white) | #FBF0DC                         | Near budget limit, sync pending                   |

### Dark theme

| Token              | Hex                   | Contrast |
| ------------------ | --------------------- | -------- |
| surface-page       | #0F1B20               | base     |
| surface-raised     | #172830               | base     |
| text primary       | #E6F0F2               | 15.12:1  |
| text muted         | #9FB3BA               | 8.04:1   |
| brand-300 (accent) | #7FC0BB               | 8.48:1   |
| primary button bg  | #7FC0BB, text #0F1B20 | 8.48:1   |
| expense            | #FF8A80               | 7.68:1   |
| income             | #6FCF9F               | 9.27:1   |

Note: the dark theme does not reuse light values. Expense and income are re-tuned for dark backgrounds.

**Dark theme tokens still to define (required before dark theme is complete, with contrast results per rule 2 in section 11):**

- border and divider (equivalents of neutral-100 and neutral-200)
- warning text and its background tint
- expense and income background tints
- selected row (equivalent of brand-100) and the text on it
- focus ring color
- chart series colors
- placeholder and disabled text

## 4. Color roles

- **Primary action**: brand-600 background, white text. One primary action per screen.
- **Links and focus**: brand-500 for focus rings only; links use brand-700 for text.
- **Money amounts**: text-primary by default. Expense amounts use expense color with a "−" sign. Income amounts use income color with a "+" sign. Totals stay neutral.
- **Charts**:
  - Non-text chart elements need at least 3:1 against their surface. Primary fill is brand-500, not brand-300. brand-300 and brand-200 are allowed only when the segment also has a direct label or a 2px surface-colored gap and an adjacent value.
  - Categorical order: brand-500, brand-800, brand-300, neutral-500.
  - At most 4 categories are drawn individually. Show the top 4 and group the rest as "Other". The full list stays available in the text alternative.
  - Expense categories use the expense family only when comparing against spending limits.
  - Never use red and green as the only way to tell two series apart.
- **Forbidden**: expense red for decoration, income green for buttons, the pale expense tint as text color.

## 5. Typography

- **Family**: Geist Variable for all UI text. Use JetBrains Mono only for code or identifiers if they appear, not for money. Reason: a mono font for every amount looks technical; the tabular figures in Geist achieve alignment with less visual noise.
- **Numerals**: all money and numeric columns use `font-variant-numeric: tabular-nums`. This is non-optional.
- **Units**: sizes are specified in px for reference and implemented in `rem` (1rem = 16px) so they respect the user's system font size.
- **Scale** (px / line-height / weight):
  - display: 32 / 40 / 600 (balance on home). Fit-to-width steps in section 8A.3.
  - display-sm: 28 / 36 / 600 (fit step)
  - display-xs: 24 / 32 / 600 (fit step)
  - title: 20 / 28 / 600 (screen titles)
  - body: 16 / 24 / 400 (default, list items)
  - label: 14 / 20 / 500 (form labels, secondary info)
  - caption: 12 / 16 / 500 (dates, helper text; never below 12)
- **Line length**: keep body text under 70 characters in web views.
- **Rule**: no all-caps labels, no single-word accent in headings, no decorative eyebrow labels.

## 6. Money formatting

- Currency: IDR, shown as `Rp 1.250.000` (period as thousands separator, no decimals unless the transaction has them).
- Sign: expense shows `−Rp 45.000`, income shows `+Rp 3.000.000`. Use the true minus sign (U+2212), not a hyphen.
- Negative balances use expense color and the sign, never parentheses.
- Keep the amount on one line. Truncate the description, never the amount.

## 7. Shape, space, elevation

- **Radius**: 6px (inputs, chips), 12px (cards, sheets), 9999px (pills, avatars). Do not apply 12px to everything.
- **Spacing**: 4px base. Use 4, 8, 12, 16, 24, 32, 48. No other values. The only exception is a value derived by `calc()` from tokens and a platform inset, as in section 8A.5.
- **Elevation**: flat by default. Use a border (neutral-200) for cards. One shadow level, used only for floating elements such as menus and the add-expense sheet.
- **Icons**: 20px in lists, 24px in navigation, stroke weight consistent throughout.

## 8. Layout and components

- Mobile-first. Breakpoints and layout rules are defined in section 8A. Do not add breakpoints outside those values.
- Primary add-expense action is a floating button in the thumb zone on mobile, a header button on desktop.
- Transaction rows: category icon, description and date on the left, amount right-aligned. Height at least 56px.
- Empty states state the next action: "Add your first expense" with the primary button.
- Errors name the field and the fix: "Enter an amount greater than 0", not "Invalid input".

## 8A. Responsiveness

### 8A.1 Breakpoints

| Name | Range         | Layout                                                                                                                                               |
| ---- | ------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| base | 320–359px     | Single column. Floating add button. Page padding 16px.                                                                                               |
| xs   | 360–639px     | Same layout as base. Differs only in display size and transaction row (8A.3, 8A.4).                                                                  |
| sm   | 640–767px     | Single column, content max-width 640px, centered. Page padding 24px.                                                                                 |
| md   | 768–1023px    | Two columns for summary and chart. Transaction list below, max-width 640px, centered. Header add button replaces floating button. Page padding 24px. |
| lg   | 1024px and up | Two columns, content max-width 1120px, page padding 32px. Transaction list as in md.                                                                 |

Design targets are 320px wide (smallest supported) and up. Below 320px is not supported.

Rules:

- Use `min-width` media queries only. Do not write `max-width` queries.
- Breakpoints are the only widths at which layout may change. All thresholds in this section are **viewport** widths. Component-level changes inside a breakpoint use container width, not viewport.
- Layout changes at breakpoints happen by rearranging existing components, never by hiding content. Anything hidden on mobile must remain reachable.
- Required viewport meta: `width=device-width, initial-scale=1, viewport-fit=cover, interactive-widget=resizes-content`. Without `viewport-fit=cover`, `env(safe-area-inset-*)` returns 0.

### 8A.2 Spacing and padding by breakpoint

| Item                  | base | xs  | sm  | md  | lg  |
| --------------------- | ---- | --- | --- | --- | --- |
| Page padding          | 16   | 16  | 24  | 24  | 32  |
| Gap between cards     | 12   | 12  | 16  | 16  | 16  |
| Card internal padding | 16   | 16  | 24  | 24  | 24  |

- All values come from the 4px scale in section 7.
- Page padding is the value above plus the matching `env(safe-area-inset-left/right)` on the horizontal axis.
- Do not introduce values outside the 4px scale to tune spacing per breakpoint.

### 8A.3 Display size: fit to width

Display size is chosen by whether the amount fits, not by a fixed breakpoint rule.

- Default: `display` (32px).
- Initial size by viewport: base (320–359px) starts at `display-sm` (28px); xs and up start at `display` (32px).
- If the amount does not fit on one line in its container at the current size, step down: 32 → 28 → 24. Measure with a container query or `ResizeObserver`; do not guess from digit count.
- At `display-xs` (24px), if the amount still does not fit, do not wrap or truncate. Log the case (event name `display_overflow`, with the length of the formatted string) and treat it as a bug to resolve.
- All sizes are in `rem`. The user's system font size scale applies.
- All other scale steps stay the same at every width.

Reference estimate: at 320px with 16px page padding and a card, the content width is 256px or less. `−Rp 1.234.567.890` at 28px semibold is roughly 250px wide **[verify with Geist at 28px]**, so a 10-digit negative balance at 320px may need `display-xs`. Measure and record the real thresholds here once known.

### 8A.4 Transaction rows

- Minimum height 56px. Rows grow with content; they do not have a fixed height.
- base (320–359px): category icon left; description with the date underneath it; amount right-aligned.
- xs and up (360px and up): category icon left; description and date on the same line, date after the description in `caption`, `white-space: nowrap`; amount right-aligned. The description is the part that truncates.
- The amount stays right-aligned, on one line, with `white-space: nowrap`.
- The description truncates with an ellipsis after one line at base and xs width, and after two lines at sm and up.
- At md and up the transaction list is constrained to a max-width of 640px and centered under the summary and chart. Reason: wider rows put the description and amount too far apart to follow across, which defeats comparing numbers.

### 8A.5 Floating add button and safe areas

- Floating button size: 56px (`--fab-size`).
- Base through sm: floating button, fixed, `right: calc(16px + env(safe-area-inset-right))`, `bottom: calc(16px + env(safe-area-inset-bottom))`.
- The scroll container gets bottom padding `calc(var(--fab-size) + 32px + env(safe-area-inset-bottom))` when the button is present. This is 88px plus the inset, enough that the button never covers the last row, including on devices with a home indicator. The value is derived, so it is allowed outside the 4px list.
- md and lg: the add button moves to the header. The floating button does not render, and the extra bottom padding is removed.
- Do not use `100vh` for full-height sheets on mobile. Use `100dvh` with a `100vh` fallback, because mobile browser toolbars change the visible height.
- Landscape (for example 640px phone landscape): the left and right safe-area insets apply to page padding and to the floating button offset, as above.

### 8A.6 Charts and summary

- Charts resize to their container width. Set a minimum height of 200px and a maximum height of 320px.
- Below md, summary cards and chart stack in one column, summary first, chart second.
- At md and up, summary and chart sit side by side with equal widths.
- Every chart still has the text or table alternative required in section 10.
- **Category breakdown on base, xs, and sm**: the default view is a list of categories, each with its name, a horizontal bar proportional to its share, and its amount right-aligned at the end of the row. This reads at a glance and is itself the text alternative. The full chart is available through a toggle.
- Any table alternative at base width has at most 2 columns (label and amount). More data is stacked into rows, never scrolled sideways.
- At md and up the chart is the default and the list is the alternative.

### 8A.7 Forms and sheets

- Add-expense sheet: bottom sheet at base, xs, and sm, centered dialog at md and up.
- Sheet width: full width at base and xs; at sm, max-width 640px and centered (matches the content width); at md and up, max-width 480px.
- Input font size is at least 16px. Smaller fonts make mobile browsers zoom on focus.
- **Virtual keyboard**:
  - The amount field uses `inputmode="numeric"` and is focused when the sheet opens.
  - The primary action and the field being edited must stay visible when the keyboard is open. With `interactive-widget=resizes-content`, size the sheet with `dvh`. On iOS Safari, where this is not honored, use `window.visualViewport` to reposition the sheet and scroll the focused field into view.
  - The save button must not be hidden behind the keyboard.

### 8A.8 Touch and pointer

- Touch targets remain 44×44px at every breakpoint, including desktop. Do not shrink targets for desktop layouts.
- Hover states are enhancements only. Every hover state must have a matching focus-visible state.
- Use `@media (pointer: coarse)` only to increase spacing between targets, never to hide controls.

### 8A.9 Testing matrix

Every PR that changes layout must be checked at these widths, in both light and dark themes.

| Width  | Device reference           | What to verify                                                                                                     |
| ------ | -------------------------- | ------------------------------------------------------------------------------------------------------------------ |
| 320px  | Small Android              | Starts at display-sm; 10+ digit total fits (stepping down if needed); no horizontal scroll; date under description |
| 359px  | Boundary, below xs         | Same as 320px; date still under description                                                                        |
| 360px  | Common Android (xs starts) | Display starts at 32px; date on the same line as description; no layout change otherwise                           |
| 390px  | iPhone 14 / 15             | Floating button clears the last row including home indicator inset; sheet uses full width                          |
| 639px  | Boundary, below sm         | Still base/xs layout; padding 16px                                                                                 |
| 640px  | Large phone, landscape     | sm layout; padding 24px plus left/right safe-area insets; sheet max-width 640px                                    |
| 767px  | Boundary, below md         | Still sm layout; floating button present                                                                           |
| 768px  | Tablet portrait            | Two-column summary and chart; header add button replaces floating; list max-width 640px; padding 24px              |
| 1023px | Boundary, below lg         | Still md layout                                                                                                    |
| 1024px | Tablet landscape / laptop  | lg layout; padding 32px; content 960px wide (max-width not yet reached)                                            |
| 1440px | Desktop                    | Content max-width 1120px is reached and centered; no stretched text lines                                          |

Test cases that must pass at every width:

- A 10-digit expense amount does not wrap or truncate.
- A 120-character description truncates with an ellipsis and does not push the amount.
- The page does not scroll horizontally.
- Keyboard focus is visible after resizing the window across a breakpoint.

Additional required tests:

- 320px with system font size at 200%: balances and amounts still do not wrap or truncate, no horizontal scroll.
- Add-expense sheet with the virtual keyboard open at 360px and 390px (real device or accurate emulation): the amount field and the save button stay visible.
- Landscape phone with a notch: the floating button and page content are clear of the left and right insets.
- Category breakdown at 320px: no horizontal scroll, amounts right-aligned and not truncated.

### 8A.10 Navigation (not yet defined)

This system does not define a navigation bar. If a bottom navigation bar is added, update this section first: the floating button offset and the scroll container bottom padding in 8A.5 must include the navigation bar height, and the testing matrix must cover the combination.

## 9. Motion

- Motion answers an action only: sheet opening, amount confirming after save, budget bar filling on first render.
- Duration 150–250ms, ease-out. Disabled under `prefers-reduced-motion`.
- No looping animations.

## 10. Accessibility floor

- All text pairs meet the contrast values in section 3.
- Non-text elements (chart fills, icons, focus rings, input borders) meet 3:1 against their surface.
- Expense and income always carry a sign or icon.
- Focus ring: 2px brand-500 with 2px offset.
- Touch targets at least 44×44px.
- Every chart has a text or table alternative with the same numbers.
- Text and amounts respect the user's system font size (sizes in `rem`).

## 11. Rules for contributors

1. Use tokens, never raw values in components.
2. Adding a color requires contrast results for every pair it will appear in.
3. Changing a semantic color (expense, income) requires review, since users learn these meanings.
4. Dark theme changes must be made in the same PR as light theme changes.
5. Do not add breakpoints or per-component media queries without updating section 8A. Do not add a size change at any width that is not listed in the 8A.1 table.
6. Any change to the display type size at any width requires a screenshot at 320px and 360px in the PR.
7. Values marked **[verify]** must be replaced with measured values before a release that depends on them.
