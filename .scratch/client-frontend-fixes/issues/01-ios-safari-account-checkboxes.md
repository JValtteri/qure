# 01: Make account-creation checkboxes visible on iOS Safari

**What to build:** The "New account" and GDPR consent checkboxes render as visible, tappable native controls on iOS Safari without changing their appearance in other browsers.

**Blocked by:** None.

**Status:** resolved

Type: task

- [x] Global `input` rules in `client/src/index.css:164-174` no longer set text-input background, border, border-radius, height or font on checkboxes or radios.
- [x] Native checkboxes have explicit size, tap target, `accent-color` and `color-scheme` so WebKit paints the checked state with enough contrast on the dark background.
- [x] `client/src/components/PolicyAccept/PolicyAccept.tsx:18-20` has an input with `id="gdpr-accept"` matching the label's `htmlFor`; the grid id remains on the outer element and no block-level `PrivacyPolicy` content sits inside the `<label>`.
- [x] The `PolicyAccept.css` class is either imported/used or removed so there is no dead styling left behind.
- [x] A component test asserts both account-creation checkboxes render and that the policy label targets a real input.
- [ ] Manual iOS Safari check confirms both checkboxes are visible and toggle by tap; Chrome/Firefox appearance is unchanged.

## Comments

Native `<input type="checkbox">` elements are used at `Login.tsx:114`, `PolicyAccept.tsx:19` and `UserForm.tsx:218/224/231`. The unscoped `index.css` rules were added in commit `a51e497` for cross-browser consistency of text inputs, but they also apply to checkboxes. WebKit/iOS is the browser most likely to ignore or reinterpret those properties, producing blank squares or low-contrast controls. `color-scheme: light dark` at `index.css:23` adds another OS-dependent variable.

`PolicyAccept.tsx` currently sets `htmlFor="gdpr-accept"` on a label whose nested input has no id, and nests `PrivacyPolicy`'s `<div>`/`<p>` content inside the label. This is invalid label content and makes touch activation unreliable. The "New account" checkbox must work first because the policy checkbox is hidden until it is checked (`Login.tsx:112-116`, `index.css:212-214`).

## Answer

Merged `client-fixes/01-checkboxes` into `client-frontend-fixes-integration`. Scoped global text-input CSS away from checkboxes/radios, added explicit checkbox sizing/accent/color-scheme, and moved the GDPR checkbox out of the block-content label with a real `gdpr-accept` id while keeping the grid container id. Added component/CSS regression tests. Verification: `cd client && npm test -- --runInBand` passed on integration; `npm run build` passed on integration; `npm run lint` still fails due pre-existing baseline errors unrelated to this change. Manual iOS Safari verification remains outstanding.
