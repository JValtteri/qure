import "@testing-library/jest-dom/jest-globals";
import { beforeEach, expect, jest, test } from "@jest/globals";
import type { Signal } from "@preact/signals-react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

import { login } from "../../api/api";
import { TranslationProvider } from "../../context/TranslationContext";
import type { Language } from "../../context/translations";
import { loginSucceeded } from "../../state/appState";
import LoginDialog from "./Login";

jest.mock("@preact/signals-react", () => ({
    signal: (initial: unknown) => {
        let current = initial;
        return {
            get value() { return current; },
            set value(next: unknown) { current = next; },
        };
    },
}));
jest.mock("@preact/signals-react/runtime", () => ({ useSignals: () => {} }));
jest.mock("../../api/api", () => ({
    login: jest.fn(),
    registerUser: jest.fn(),
}));
jest.mock("../../state/appState", () => ({
    closeLoginDialog: jest.fn(),
    loginSucceeded: jest.fn(),
}));

const loginMock = jest.mocked(login);

function mockSignal<T>(value: T): Signal<T> {
    let current = value;
    return {
        get value() { return current; },
        set value(next: T) { current = next; },
    } as Signal<T>;
}

function throttledReply(seconds: string) {
    return {
        User: "",
        Authenticated: false,
        Role: "",
        Error: "Too many login attempts, try again later",
        ErrorCode: "too_many_attempts",
        ErrorParams: { seconds },
    };
}

function submitLogin(language: Language) {
    render(
        <TranslationProvider defaultLanguage={language}>
            <LoginDialog showLogin={mockSignal(true)} />
        </TranslationProvider>
    );
    fireEvent.change(document.getElementById("email")!, { target: { value: "user@example.com" } });
    fireEvent.change(document.getElementById("password")!, { target: { value: "correct-password" } });
    fireEvent.submit(document.querySelector("form")!);
}

beforeEach(() => {
    loginMock.mockReset();
    localStorage.clear();
});

test.each([
    ["en", "180", "Too many login attempts. Try again in 3 minutes."],
    ["en", "45", "Too many login attempts. Try again in 45 seconds."],
    ["fi", "180", "Liian monta kirjautumisyritystä. Yritä uudelleen 3 minuutin kuluttua."],
    ["sv", "180", "För många inloggningsförsök. Försök igen om 3 minuter."],
] as const)("a throttled login tells the user when to retry (%s, %s s)", async (language, seconds, message) => {
    loginMock.mockResolvedValue(throttledReply(seconds));

    submitLogin(language);

    expect(await screen.findByText(message)).toBeInTheDocument();
    expect(loginSucceeded).not.toHaveBeenCalled();
});

test("a wrong password marks the fields without a throttle message", async () => {
    loginMock.mockResolvedValue({ User: "", Authenticated: false, Role: "", Error: "" });

    submitLogin("en");

    await waitFor(() => expect(document.getElementById("email")).toHaveClass("wrong"));
    expect(screen.queryByText(/Too many login attempts/)).not.toBeInTheDocument();
});
