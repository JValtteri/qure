import { isApiValidationError } from "./apiError";

/**
 * Maps backend validation field names to DOM element ids. A field may map to
 * one or several inputs (e.g. a new password and its confirmation).
 */
export type ValidationFieldTargets = Record<string, string | string[]>;

/**
 * Marks the inputs for every backend field error present in the request error.
 * Returns true when at least one known input was marked, so callers can fall
 * back to their existing popup/inline message when nothing could be mapped.
 */
export function markValidationFields(error: unknown, targets: ValidationFieldTargets): boolean {
    if (!isApiValidationError(error)) {
        return false;
    }
    let matched = false;
    for (const [field, target] of Object.entries(targets)) {
        if (!error.fields[field]) {
            continue;
        }
        for (const id of Array.isArray(target) ? target : [target]) {
            const element = document.getElementById(id);
            if (element) {
                element.classList.add("wrong");
                matched = true;
            }
        }
    }
    return matched;
}

/** Adds the `.wrong` style to the given input ids (client-side checks). */
export function markFields(ids: string[]): void {
    for (const id of ids) {
        document.getElementById(id)?.classList.add("wrong");
    }
}

/** Removes the `.wrong` style from the given input ids. */
export function clearValidationFields(ids: string[]): void {
    for (const id of ids) {
        document.getElementById(id)?.classList.remove("wrong");
    }
}

/**
 * Standard handling for a failed request: marks the inputs of any mapped
 * field errors and logs the message. When no input could be marked, the
 * message is passed to `fallback` (e.g. to show a popup).
 */
export function handleRequestError(
    error: unknown,
    targets: ValidationFieldTargets,
    fallback: (message: string) => void,
): void {
    const message = requestErrorMessage(error);
    console.warn(message);
    if (!markValidationFields(error, targets)) {
        fallback(message);
    }
}

/** Safe message for a failed request, whether or not it is a validation error. */
export function requestErrorMessage(error: unknown): string {
    if (error instanceof Error) {
        return error.message;
    }
    return String(error);
}
