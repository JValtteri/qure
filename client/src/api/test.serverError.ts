import { describe, expect, jest, test } from "@jest/globals";
import { readFileSync } from "fs";
import { join } from "path";

import en from "../locales/en.json";
import fi from "../locales/fi.json";
import sv from "../locales/sv.json";
import { ApiError, ApiValidationError } from "./apiError";
import { CLIENT_ERROR_CODES, SERVER_ERROR_CODES, requestErrorText, serverErrorText } from "./serverError";

function recordingT() {
    return jest.fn((key: string, params: Record<string, string> = {}) =>
        Object.keys(params).length ? `${key} ${JSON.stringify(params)}` : key);
}

describe("serverErrorText", () => {
    test("translates a known code with its params", () => {
        const t = recordingT();
        const text = serverErrorText(t, { ErrorCode: "password_too_short", ErrorParams: { min: "8" } });
        expect(text).toBe('server-error.password_too_short {"min":"8"}');
    });

    test("falls back to the generic message for an unknown or missing code", () => {
        const t = recordingT();
        expect(serverErrorText(t, { ErrorCode: "brand_new_code" })).toBe("server-error.unknown");
        expect(serverErrorText(t, {})).toBe("server-error.unknown");
    });
});

/** A translate function over a real locale, like TranslationProvider's. */
function localeT(locale: unknown) {
    return (key: string, params: Record<string, string> = {}) => {
        let node: unknown = locale;
        for (const part of key.split(".")) {
            node = (node as Record<string, unknown>)[part];
        }
        let text = node as string;
        for (const [name, value] of Object.entries(params)) {
            text = text.replace(`{${name}}`, value);
        }
        return text;
    };
}

describe("too many login attempts", () => {
    const tooMany = (seconds: string) => ({ ErrorCode: "too_many_attempts", ErrorParams: { seconds } });

    test.each([
        ["180", "Too many login attempts. Try again in 3 minutes."],
        ["121", "Too many login attempts. Try again in 3 minutes."],
        ["60", "Too many login attempts. Try again in 1 minute."],
        ["59", "Too many login attempts. Try again in 59 seconds."],
        ["1", "Too many login attempts. Try again in 1 second."],
    ])("%s seconds reads as whole minutes, or seconds under a minute", (seconds, expected) => {
        expect(serverErrorText(localeT(en), tooMany(seconds))).toBe(expected);
    });

    test("fi and sv show the wait too", () => {
        expect(serverErrorText(localeT(fi), tooMany("180"))).toBe("Liian monta kirjautumisyritystä. Yritä uudelleen 3 minuutin kuluttua.");
        expect(serverErrorText(localeT(sv), tooMany("180"))).toBe("För många inloggningsförsök. Försök igen om 3 minuter.");
        expect(serverErrorText(localeT(fi), tooMany("1"))).toBe("Liian monta kirjautumisyritystä. Yritä uudelleen 1 sekunnin kuluttua.");
        expect(serverErrorText(localeT(sv), tooMany("1"))).toBe("För många inloggningsförsök. Försök igen om 1 sekund.");
    });

    test("a missing retry time still says to wait", () => {
        expect(serverErrorText(localeT(en), { ErrorCode: "too_many_attempts" })).toBe(en["server-error"]["rate_limited"]);
    });
});

describe("requestErrorText", () => {
    test("translates the code of a failed request", () => {
        const t = recordingT();
        expect(requestErrorText(t, new ApiError(429, "HTTP error! Status: 429", "rate_limited"))).toBe("server-error.rate_limited");
        expect(requestErrorText(t, new ApiValidationError(400, "invalid request", {}, "invalid_request"))).toBe("server-error.invalid_request");
    });

    test("reports a network failure", () => {
        expect(requestErrorText(recordingT(), new TypeError("Failed to fetch"))).toBe("server-error.network_error");
    });

    test("falls back to the generic message for anything else", () => {
        const t = recordingT();
        expect(requestErrorText(t, new Error("boom"))).toBe("server-error.unknown");
        expect(requestErrorText(t, "boom")).toBe("server-error.unknown");
    });
});

describe("error code catalogue", () => {
    test("the client knows every code the server defines", () => {
        const source = readFileSync(join(__dirname, "../../../server/internal/errcode/errcode.go"), "utf8");
        const serverCodes = [...source.matchAll(/^\s*\w+\s*=\s*"([a-z_]+)"/gm)].map(match => match[1]);
        expect(serverCodes.length).toBeGreaterThan(0);
        expect([...SERVER_ERROR_CODES].sort()).toEqual(serverCodes.sort());
    });

    test.each([["en", en], ["fi", fi], ["sv", sv]])("%s translates every code", (_, locale) => {
        const messages = (locale as Record<string, unknown>)["server-error"] as Record<string, string>;
        for (const code of [...SERVER_ERROR_CODES, ...CLIENT_ERROR_CODES, "unknown"]) {
            expect(typeof messages[code]).toBe("string");
        }
        expect(messages["username_too_short"]).toContain("{min}");
        expect(messages["password_too_short"]).toContain("{min}");
        expect(messages["too_many_attempts"]).toContain("{wait}");
    });
});

describe("account privacy texts", () => {
    const locales = [["en", en], ["fi", fi], ["sv", sv]] as const;

    test.each(locales)("%s has neutral account failure messages", (_, locale) => {
        const messages = locale as unknown as Record<string, Record<string, string>>;
        expect(messages["server-error"]["registration_failed"]).toEqual(expect.any(String));
        expect(messages["server-error"]["delete_failed"]).toEqual(expect.any(String));
        expect(messages["error"]["reservation failed anonymous"]).toEqual(expect.any(String));
    });

    test("the neutral messages suggest logging in", () => {
        expect(en["server-error"]["registration_failed"]).toMatch(/log in/i);
        expect(en.error["reservation failed anonymous"]).toMatch(/log in/i);
        expect(fi["server-error"]["registration_failed"]).toMatch(/kirjaudu/i);
        expect(fi.error["reservation failed anonymous"]).toMatch(/kirjaudu/i);
        expect(sv["server-error"]["registration_failed"]).toMatch(/logga in/i);
        expect(sv.error["reservation failed anonymous"]).toMatch(/logga in/i);
    });

    test.each(locales)("%s never says an email is taken", (_, locale) => {
        const text = JSON.stringify(locale);
        expect(text).not.toContain("email_taken");
        expect(text).not.toMatch(/already registered|redan registrerad|jo rekisteröity|email is taken/i);
    });
});
