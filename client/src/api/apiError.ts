/**
 * Typed errors for failed backend requests.
 *
 * `code` is the stable error code (see `serverError.ts`) used to show a
 * translated message; `message` keeps the raw English text for logs.
 */
export class ApiError extends Error {
    readonly status: number;
    readonly code: string | undefined;
    readonly params: Record<string, string>;

    constructor(status: number, message: string, code?: string, params: Record<string, string> = {}) {
        super(message);
        this.name = "ApiError";
        this.status = status;
        this.code = code;
        this.params = params;
    }
}

/**
 * Typed error for the backend HTTP 400 input-validation contract.
 *
 * The backend responds to invalid input with
 * `{"Error": string, "ErrorCode": string, "Fields": {"FieldName": "reason"}}`.
 *
 * `fields` is always an object. It is empty when the backend supplied no field
 * mapping, or when the response body could not be parsed as JSON. Note that
 * `Error` is a JS built-in, so use `isApiValidationError` (or `instanceof`)
 * to distinguish this from generic failures.
 */
export class ApiValidationError extends ApiError {
    readonly fields: Record<string, string>;

    constructor(
        status: number,
        message: string,
        fields: Record<string, string> = {},
        code?: string,
        params: Record<string, string> = {},
    ) {
        super(status, message, code, params);
        this.name = "ApiValidationError";
        this.fields = fields;
    }
}

export function isApiValidationError(error: unknown): error is ApiValidationError {
    return error instanceof ApiValidationError;
}
