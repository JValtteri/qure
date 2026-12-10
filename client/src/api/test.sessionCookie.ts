import { afterEach, beforeEach, describe, expect, jest, test } from "@jest/globals";
import { editPassword, login, logout, makeReservation, registerUser } from "./api";

// The server sets and clears the HttpOnly session cookie itself. The client
// must never write a sessionKey cookie, even if a response carried one.

const originalFetch = globalThis.fetch;

function mockFetchBody(body: unknown) {
    const fetchMock = jest.fn<typeof fetch>(() => Promise.resolve({
        ok: true,
        status: 200,
        json: () => Promise.resolve(body),
    } as unknown as Response));
    globalThis.fetch = fetchMock as unknown as typeof fetch;
    return fetchMock;
}

function clearAllCookies() {
    for (const cookie of document.cookie.split(";")) {
        const name = cookie.split("=")[0].trim();
        if (name) {
            document.cookie = `${name}=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/`;
        }
    }
}

beforeEach(clearAllCookies);

afterEach(() => {
    globalThis.fetch = originalFetch;
    clearAllCookies();
});

describe("client leaves the session cookie to the server", () => {
    test("login does not write a session cookie", async () => {
        mockFetchBody({ User: "user@example.com", Authenticated: true, Role: "guest", SessionKey: "leaked", Error: "" });

        const auth = await login("user@example.com", "password");

        expect(auth?.Authenticated).toBe(true);
        expect(document.cookie).not.toContain("sessionKey");
    });

    test("login hands a refused reply's error code to the caller", async () => {
        mockFetchBody({ Authenticated: false, Error: "Too many login attempts, try again later",
            ErrorCode: "too_many_attempts", ErrorParams: { seconds: "180" } });

        const auth = await login("user@example.com", "password");

        expect(auth.Authenticated).toBe(false);
        expect(auth.ErrorCode).toBe("too_many_attempts");
        expect(auth.ErrorParams).toEqual({ seconds: "180" });
    });

    test("register does not write a session cookie", async () => {
        mockFetchBody({ Role: "guest", SessionKey: "leaked", Error: "" });

        await registerUser("user@example.com", "password");

        expect(document.cookie).not.toContain("sessionKey");
    });

    test("an anonymous reservation does not write a session cookie", async () => {
        mockFetchBody({ Id: "RES1", Error: "", Session: "leaked" });

        await makeReservation("user@example.com", 1, "EVENT1", 1100);

        expect(document.cookie).not.toContain("sessionKey");
    });

    test("a password change does not write a session cookie", async () => {
        mockFetchBody({ Success: true, SessionKey: "leaked", Error: "" });

        await editPassword("user@example.com", "password", "new-password");

        expect(document.cookie).not.toContain("sessionKey");
    });

    test("logout asks the server to end the session", async () => {
        const fetchMock = mockFetchBody({ User: "", Authenticated: false, Role: "", Error: "" });

        await logout();

        expect(fetchMock).toHaveBeenCalledWith("/api/user/logout", expect.objectContaining({ method: "POST" }));
    });
});
