import { afterEach, describe, expect, jest, test } from "@jest/globals";
import { adminGetUserReservations, listEventReservations, listReservations } from "./api";

// The Go server encodes an empty reservation list as null. The client must
// hand callers an empty array, or the list's users throw and keep stale state.

const originalFetch = globalThis.fetch;

function mockFetchBody(body: unknown) {
    globalThis.fetch = jest.fn<typeof fetch>(() => Promise.resolve({
        ok: true,
        status: 200,
        json: () => Promise.resolve(body),
    } as unknown as Response)) as unknown as typeof fetch;
}

afterEach(() => {
    globalThis.fetch = originalFetch;
});

describe("an empty reservation list sent as null reads as []", () => {
    test("listReservations", async () => {
        mockFetchBody(null);
        expect(await listReservations()).toEqual([]);
    });

    test("listEventReservations", async () => {
        mockFetchBody(null);
        expect(await listEventReservations("1")).toEqual([]);
    });

    test("adminGetUserReservations", async () => {
        mockFetchBody(null);
        expect(await adminGetUserReservations("user@example.com", "password")).toEqual([]);
    });
});
