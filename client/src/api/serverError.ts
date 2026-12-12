/**
 * Translated text for backend errors.
 *
 * The server sends a stable `ErrorCode` (and `ErrorParams` for values such as
 * a minimum length) next to its English `Error` text. Show the translation of
 * the code, never the raw text: it is English and may carry internal detail.
 * The codes mirror `server/internal/errcode/errcode.go`; a test keeps the two
 * lists in step.
 */
import { ApiError } from "./apiError";

export type Translate = (key: string, params?: Record<string, string>) => string;

/** The error fields of a backend response body. */
export interface ServerErrorFields {
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
}

/** Server code for a reservation that could not be made, e.g. a temporary
 * account could not be created for an anonymous booking. */
export const RESERVATION_FAILED = "reservation_failed";

/** Server code for a login refused by the login throttle; ErrorParams
 * "seconds" holds the wait before the next attempt. */
export const TOO_MANY_ATTEMPTS = "too_many_attempts";

export const SERVER_ERROR_CODES: ReadonlySet<string> = new Set([
    "invalid_request",
    "auth_failed",
    "session_invalid",
    "user_not_found",
    "username_too_short",
    "password_too_short",
    "registration_failed",
    "delete_failed",
    "event_not_found",
    "reservation_not_found",
    "invalid_size",
    "no_change",
    RESERVATION_FAILED,
    "timeslot_closed",
    "seat_limit",
    "server_error",
    TOO_MANY_ATTEMPTS,
    "server_busy",
    "not_temporary",
]);

/** Codes the client assigns itself, for failures without a server code. */
export const CLIENT_ERROR_CODES: ReadonlySet<string> = new Set([
    "rate_limited",
    "network_error",
]);

/** The wait in whole minutes, rounded up, or in seconds under a minute. */
function waitText(t: Translate, seconds: number): string {
    if (seconds < 60) {
        const count = Math.max(Math.ceil(seconds), 1);
        return count === 1 ? t("server-error.wait.second") : t("server-error.wait.seconds", { count: String(count) });
    }
    const minutes = Math.ceil(seconds / 60);
    return minutes === 1 ? t("server-error.wait.minute") : t("server-error.wait.minutes", { count: String(minutes) });
}

function tooManyAttemptsText(t: Translate, params: Record<string, string>): string {
    const seconds = Number(params.seconds);
    if (params.seconds === undefined || !Number.isFinite(seconds)) {
        return t("server-error.rate_limited");
    }
    return t(`server-error.${TOO_MANY_ATTEMPTS}`, { wait: waitText(t, seconds) });
}

function codeText(t: Translate, code: string | undefined, params: Record<string, string> = {}): string {
    if (code === TOO_MANY_ATTEMPTS) {
        return tooManyAttemptsText(t, params);
    }
    if (code && (SERVER_ERROR_CODES.has(code) || CLIENT_ERROR_CODES.has(code))) {
        return t(`server-error.${code}`, params);
    }
    return t("server-error.unknown");
}

/** Translated message for a response body that reports an error. */
export function serverErrorText(t: Translate, response: ServerErrorFields): string {
    return codeText(t, response.ErrorCode, response.ErrorParams);
}

/** Translated message for a request that threw. */
export function requestErrorText(t: Translate, error: unknown): string {
    if (error instanceof ApiError) {
        return codeText(t, error.code, error.params);
    }
    // fetch rejects with a TypeError when the server can't be reached.
    if (error instanceof TypeError) {
        return codeText(t, "network_error");
    }
    return codeText(t, undefined);
}
