import { afterEach, describe, expect, jest, test } from "@jest/globals";
import { ApiError, ApiValidationError, isApiValidationError } from "./apiError";
import { generalRequest } from "./request";

const originalFetch = globalThis.fetch;

function jsonResponse(status: number, body: unknown): Response {
    return {
        ok: status >= 200 && status < 300,
        status,
        json: () => Promise.resolve(body),
    } as unknown as Response;
}

function unreadableJsonResponse(status: number): Response {
    return {
        ok: status >= 200 && status < 300,
        status,
        json: () => Promise.reject(new SyntaxError("Unexpected token < in JSON")),
    } as unknown as Response;
}

function mockFetch(response: Response) {
    const fetchMock = jest.fn(() => Promise.resolve(response));
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    return fetchMock;
}

async function catchError(promise: Promise<unknown>): Promise<unknown> {
    try {
        await promise;
    } catch (error) {
        return error;
    }
    throw new Error("Expected promise to reject");
}

afterEach(() => {
    globalThis.fetch = originalFetch;
});

describe("generalRequest validation errors", () => {
    test("400 with Fields throws a typed error carrying field messages", async () => {
        mockFetch(jsonResponse(400, {
            Error: "invalid request",
            Fields: { User: "required", Password: "too long" },
        }));

        const error = await catchError(generalRequest("/api/user/register", "POST", {}));

        expect(isApiValidationError(error)).toBe(true);
        expect(error).toBeInstanceOf(ApiValidationError);
        const validationError = error as ApiValidationError;
        expect(validationError.status).toBe(400);
        expect(validationError.message).toBe("invalid request");
        expect(validationError.fields).toEqual({
            User: "required",
            Password: "too long",
        });
    });

    test("400 with malformed body falls back to a typed error with empty fields", async () => {
        mockFetch(unreadableJsonResponse(400));

        const error = await catchError(generalRequest("/api/user/register", "POST", {}));

        expect(isApiValidationError(error)).toBe(true);
        const validationError = error as ApiValidationError;
        expect(validationError.status).toBe(400);
        expect(validationError.message).toBe("HTTP error! Status: 400");
        expect(validationError.fields).toEqual({});
    });

    test("400 without a Fields object defaults to empty fields", async () => {
        mockFetch(jsonResponse(400, { Error: "invalid request", Fields: null }));

        const error = await catchError(generalRequest("/api/user/register", "POST", {}));

        expect(isApiValidationError(error)).toBe(true);
        expect((error as ApiValidationError).fields).toEqual({});
    });

    test("500 keeps the existing generic HTTP error", async () => {
        mockFetch(jsonResponse(500, { Error: "boom", Fields: {} }));

        const error = await catchError(generalRequest("/api/events", "POST"));

        expect(isApiValidationError(error)).toBe(false);
        expect(error).toBeInstanceOf(Error);
        expect((error as Error).message).toBe("HTTP error! Status: 500");
    });

    test("400 carries the error code and params", async () => {
        mockFetch(jsonResponse(400, {
            Error: "invalid request",
            ErrorCode: "invalid_request",
            ErrorParams: { min: "8", bad: 3 },
            Fields: {},
        }));

        const error = await catchError(generalRequest("/api/user/register", "POST", {})) as ApiValidationError;

        expect(error.code).toBe("invalid_request");
        expect(error.params).toEqual({ min: "8" });
    });

    test("429 carries the rate limit code", async () => {
        mockFetch(unreadableJsonResponse(429));

        const error = await catchError(generalRequest("/api/user/login", "POST", {}));

        expect(error).toBeInstanceOf(ApiError);
        expect((error as ApiError).code).toBe("rate_limited");
    });

    test("500 carries the server error code", async () => {
        mockFetch(unreadableJsonResponse(500));

        const error = await catchError(generalRequest("/api/user/login", "POST", {}));

        expect((error as ApiError).code).toBe("server_error");
    });

    test("200 returns the response unchanged", async () => {
        const response = jsonResponse(200, { ok: true });
        mockFetch(response);

        await expect(generalRequest("/api/events", "POST")).resolves.toBe(response);
    });
});
