/**
 * Typed error for the backend HTTP 400 input-validation contract.
 *
 * The backend responds to invalid input with
 * `{"Error": string, "Fields": {"FieldName": "reason"}}`.
 *
 * `fields` is always an object. It is empty when the backend supplied no field
 * mapping, or when the response body could not be parsed as JSON. Note that
 * `Error` is a JS built-in, so use `isApiValidationError` (or `instanceof`)
 * to distinguish this from generic failures.
 */
export class ApiValidationError extends Error {
    readonly status: number;
    readonly fields: Record<string, string>;

    constructor(status: number, message: string, fields: Record<string, string> = {}) {
        super(message);
        this.name = "ApiValidationError";
        this.status = status;
        this.fields = fields;
    }
}

export function isApiValidationError(error: unknown): error is ApiValidationError {
    return error instanceof ApiValidationError;
}
