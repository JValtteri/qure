import { ApiError, ApiValidationError } from "./apiError";

type ValidationErrorBody = {
    Error?: unknown;
    ErrorCode?: unknown;
    ErrorParams?: unknown;
    Fields?: unknown;
};

/** Client-side error code for a failure that carries no readable body. */
function statusErrorCode(status: number): string | undefined {
    if (status === 429) {
        return "rate_limited";
    }
    if (status >= 500) {
        return "server_error";
    }
    return undefined;
}

/**
 * Keep only string values (field reasons, error params); anything malformed is dropped so callers can
 * rely on `fields` being a plain `Record<string, string>`.
 */
function parseStringRecord(value: unknown): Record<string, string> {
    if (typeof value !== "object" || value === null || Array.isArray(value)) {
        return {};
    }
    const fields: Record<string, string> = {};
    for (const [key, reason] of Object.entries(value)) {
        if (typeof reason === "string") {
            fields[key] = reason;
        }
    }
    return fields;
}

/**
 * Read a 400 response body and throw a typed validation error.
 *
 * A 400 whose body is missing or not valid JSON is still surfaced as an
 * `ApiValidationError` (with empty `fields`) so call sites only need one code
 * path for validation failures. This is a deliberate choice over falling back
 * to the generic `HTTP error! Status: 400`, which would hide the fact that the
 * backend rejected the request as invalid input.
 */
async function throwValidationError(response: Response): Promise<never> {
    let body: ValidationErrorBody = {};
    try {
        const parsed: unknown = await response.json();
        if (typeof parsed === "object" && parsed !== null) {
            body = parsed as ValidationErrorBody;
        }
    } catch {
        // Unreadable/malformed body: keep the fallback message and empty fields.
    }
    const message = typeof body.Error === "string" && body.Error.length > 0
        ? body.Error
        : `HTTP error! Status: ${response.status}`;
    const code = typeof body.ErrorCode === "string" && body.ErrorCode.length > 0 ? body.ErrorCode : undefined;
    throw new ApiValidationError(
        response.status,
        message,
        parseStringRecord(body.Fields),
        code,
        parseStringRecord(body.ErrorParams),
    );
}

export async function generalRequest(
    url: string,
    method: 'GET' | 'POST' | 'PUT' | 'DELETE',
    payload?: unknown
): Promise<Response> {
    const rq: RequestInit = {
        method: method,
        headers: {
            "Content-type": "application/json; charset=UTF-8"
        }
    }
    if (method != 'GET') {
        rq["body"] = payload ? JSON.stringify(payload) : undefined
    }
    const response = await fetch(url, rq);
    if (!response.ok) {
        // The new validation contract is the only non-2xx response we read a
        // body from; all other failures keep their existing generic behavior.
        if (response.status === 400) {
            return throwValidationError(response);
        }
        throw new ApiError(response.status, `HTTP error! Status: ${response.status}`, statusErrorCode(response.status));
    }
    return response;
}
