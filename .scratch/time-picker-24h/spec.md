# 24-hour desktop time input

Status: resolved

## Problem Statement

The app uses the native `<input type="time">` control. Its display format is
chosen by the browser/OS locale and cannot be forced to 24-hour clock through
markup or a React prop. On desktop this can disagree with the rest of the UI,
which already prints 24-hour times via `posixToTime`. Mobile native pickers are
good touch UI, so they should remain.

The original request also mentioned an option for the English locale. Grilling
settled this as: 24-hour everywhere for now, with no 12h/24h toggle and no new
persisted preference.

## Solution

Add one `TimeInput` component with two visual modes:

- At width <= 740px, render the native `<input type="time">`.
- At width >= 741px, render a masked 24-hour text field with forgiving input.
- Render exactly one control at a time and switch live on viewport changes.

Use the component for event start, event end, and every timeslot row. Keep the
existing `HH:mm` value contract, local-time parsing, overnight semantics, ids
and the disabled first timeslot row.

Time fields are required, including timeslot rows. Since the editor has no
`<form>`, mark empty/invalid time inputs with the existing `.wrong` class and
block saving before the API call.

## Decisions

- 24-hour format everywhere, including English; no toggle or preference storage
  in this change.
- Desktop input accepts `930`, `9:5`, `09:30`; normalizes to `HH:mm` on blur;
  Up/Down arrows step one minute; arbitrary minutes are preserved.
- Native control stays on mobile because it is the better touch picker.
- Switch on the app's existing mobile boundary (`max-width: 740px`), not pointer
  capability, to match the rest of the layout.
- `id="start-time"` and `id="end-time"` stay on the real control so existing
  `.wrong` styling and DOM lookups keep working.
- Empty optional inputs are allowed by the validation helper; empty required
  inputs are not. Disabled inputs do not block saving.
- No `min`/`max` on time inputs: overnight events and timeslots are intentional.
- `TimeInput` resets its draft when the editor is cleared via a reset key, so an
  abandoned invalid draft does not leak into the next event.

## Verification

- Unit tests cover masking, normalization, rejecting invalid times, minute
  stepping and the required/optional/disabled validation rules.
- Component tests cover native-vs-desktop rendering, live viewport switching,
  masking, forgiving typing, blur normalization, arrow stepping, invalid state
  and external value changes.
- An EventCreation integration test covers an empty timeslot row marking itself
  `.wrong` and blocking the API call, then saving once the row is filled.
- `npm run build` and `npm test -- --runInBand` pass.
