import "@testing-library/jest-dom/jest-globals";
import { beforeEach, expect, jest, test } from "@jest/globals";
import type { Signal } from "@preact/signals-react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

import { login } from "../../api/api";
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
jest.mock("../../context/TranslationContext", () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));
jest.mock("../../api/api", () => ({
    login: jest.fn(),
    registerUser: jest.fn(),
}));

const loginMock = jest.mocked(login);

function mockSignal<T>(value: T): Signal<T> {
    let current = value;
    return {
        get value() { return current; },
        set value(next: T) { current = next; },
    } as Signal<T>;
}

function renderLoginDialog() {
    return render(
        <LoginDialog
            showLogin={mockSignal(true)}
            user={mockSignal({ username: "", loggedIn: false, role: "" })}
        />
    );
}

beforeEach(() => {
    loginMock.mockReset();
});

test("login credentials are submitted through a native form for password managers", async () => {
    loginMock.mockResolvedValue({
        User: "user@example.com",
        Authenticated: true,
        Role: "user",
        SessionKey: "session-key",
        Error: "",
    });

    const { container } = renderLoginDialog();
    const form = container.querySelector("form");
    const email = screen.getByLabelText(/common\.email/) as HTMLInputElement;
    const password = screen.getByLabelText(/common\.password/) as HTMLInputElement;
    const loginButton = screen.getByRole("button", { name: "login.login" });

    expect(form).not.toBeNull();
    expect(form).toHaveAttribute("novalidate");
    expect(email).toHaveAttribute("type", "text");
    expect(email).toHaveAttribute("autocomplete", "username");
    expect(password).toHaveAttribute("autocomplete", "current-password");
    expect(loginButton).toHaveAttribute("type", "submit");

    fireEvent.change(email, { target: { value: "user@example.com" } });
    fireEvent.change(password, { target: { value: "hunter2" } });
    fireEvent.submit(form!);

    await waitFor(() => {
        expect(loginMock).toHaveBeenCalledWith("user@example.com", "hunter2");
    });
});

test("clicking the sign in button submits the form", async () => {
    loginMock.mockResolvedValue({
        User: "user@example.com",
        Authenticated: true,
        Role: "user",
        SessionKey: "session-key",
        Error: "",
    });

    renderLoginDialog();
    const email = screen.getByLabelText(/common\.email/) as HTMLInputElement;
    const password = screen.getByLabelText(/common\.password/) as HTMLInputElement;
    const loginButton = screen.getByRole("button", { name: "login.login" });

    fireEvent.change(email, { target: { value: "user@example.com" } });
    fireEvent.change(password, { target: { value: "hunter2" } });
    fireEvent.click(loginButton);

    await waitFor(() => {
        expect(loginMock).toHaveBeenCalledWith("user@example.com", "hunter2");
    });
});
