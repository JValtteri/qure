const MINUTES_IN_DAY = 24 * 60;

export const WRONG_CLASS = "wrong";
export const TIME_INPUT_SELECTOR = "input[data-time-input]";

function pad2(value: number): string {
    return String(value).padStart(2, "0");
}

/*
 * Keeps typing close to an HH:mm mask: strips characters that cannot be part
 * of a time, allows at most one colon, and inserts the colon once four digits
 * have been typed ("0930" -> "09:30"). Shorter digit forms are left alone so
 * they can still be interpreted on blur.
 */
export function maskTimeInput(raw: string): string {
    const cleaned = raw.replace(/[^\d:]/g, "");
    const colon = cleaned.indexOf(":");
    let value = cleaned;

    if (colon !== -1) {
        value = `${cleaned.slice(0, colon + 1)}${cleaned.slice(colon + 1).replace(/:/g, "")}`;
    }
    if (value.length > 5) {
        value = value.slice(0, 5);
    }
    if (/^\d{4}$/.test(value)) {
        return `${value.slice(0, 2)}:${value.slice(2)}`;
    }

    return value;
}

/*
 * Normalizes forgiving time input into the "HH:mm" contract used by the
 * native time input and the API. Returns null when the input is not a time.
 *
 * Accepted: "9", "09", "930", "0930", "9:5", "09:05", " 9:30 "
 * Rejected: "", "24:00", "23:60", "12345", "1:2:3"
 */
export function normalizeTimeInput(raw: string): string | null {
    const value = raw.trim();
    if (value === "") {
        return null;
    }

    let hoursText: string;
    let minutesText: string;
    const colon = value.indexOf(":");

    if (colon !== -1) {
        if (value.indexOf(":", colon + 1) !== -1) {
            return null;
        }
        hoursText = value.slice(0, colon);
        minutesText = value.slice(colon + 1);
    } else {
        if (!/^\d{1,4}$/.test(value)) {
            return null;
        }
        if (value.length <= 2) {
            hoursText = value;
            minutesText = "0";
        } else {
            hoursText = value.slice(0, value.length - 2);
            minutesText = value.slice(-2);
        }
    }

    if (!/^\d{1,2}$/.test(hoursText) || !/^\d{1,2}$/.test(minutesText)) {
        return null;
    }

    const hours = Number(hoursText);
    const minutes = Number(minutesText);
    if (hours > 23 || minutes > 59) {
        return null;
    }

    return `${pad2(hours)}:${pad2(minutes)}`;
}

/*
 * Steps a time by whole minutes, wrapping around midnight. Empty or invalid
 * input is treated as midnight so arrow keys always produce a valid time.
 */
export function stepTimeInput(raw: string, deltaMinutes: number): string {
    const normalized = normalizeTimeInput(raw) ?? "00:00";
    const [hours, minutes] = normalized.split(":").map(Number);
    const total = hours * 60 + minutes + deltaMinutes;
    const wrapped = ((total % MINUTES_IN_DAY) + MINUTES_IN_DAY) % MINUTES_IN_DAY;

    return `${pad2(Math.floor(wrapped / 60))}:${pad2(wrapped % 60)}`;
}

/*
 * Marks every invalid time input under root with the app's ".wrong" class and
 * clears stale marks from valid ones. Returns true when every input is valid.
 * Used to make empty required time rows block saving, since the editor has no
 * native <form> to run constraint validation.
 */
export function markInvalidTimeInputs(root: ParentNode): boolean {
    let valid = true;

    root.querySelectorAll<HTMLInputElement>(TIME_INPUT_SELECTOR).forEach((input) => {
        if (input.disabled) {
            input.classList.remove(WRONG_CLASS);
            return;
        }

        const empty = input.value.trim() === "";
        const validValue = normalizeTimeInput(input.value) !== null;
        if (validValue || (empty && !input.required)) {
            input.classList.remove(WRONG_CLASS);
        } else {
            input.classList.add(WRONG_CLASS);
            valid = false;
        }
    });

    return valid;
}

export function clearInvalidTimeInputs(root: ParentNode): void {
    root.querySelectorAll<HTMLInputElement>(TIME_INPUT_SELECTOR).forEach((input) => {
        input.classList.remove(WRONG_CLASS);
    });
}
