import "@testing-library/jest-dom/jest-globals";
import { beforeEach, expect, jest, test } from "@jest/globals";
import type { Signal } from "@preact/signals-react";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

import { login, registerUser } from "../../api/api";
import { ApiValidationError } from "../../api/apiError";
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
jest.mock("../../context/useTranslation", () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));
jest.mock("../../api/api", () => ({
    login: jest.fn(),
    registerUser: jest.fn(),
}));

const loginMock = jest.mocked(login);
const registerMock = jest.mocked(registerUser);

function mockSignal<T>(value: T): Signal<T> {
    let current = value;
    return {
        get value() { return current; },
        set value(next: T) { current = next; },
    } as Signal<T>;
}

function renderLoginDialog() {
    return render(
        <LoginDialog showLogin={mockSignal(true)} />
    );
}

function fillLogin(email: string, password: string) {
    fireEvent.change(screen.getByLabelText(/common\.email/), { target: { value: email } });
    fireEvent.change(screen.getByLabelText(/^common\.password/), { target: { value: password } });
}

function submitForm(container: HTMLElement) {
    const form = container.querySelector("form");
    expect(form).not.toBeNull();
    fireEvent.submit(form!);
}

function fillRegistration(email: string, password: string, confirm: string) {
    fireEvent.change(screen.getByLabelText(/common\.email/), { target: { value: email } });
    fireEvent.change(screen.getByLabelText(/^common\.password/), { target: { value: password } });
    fireEvent.change(screen.getByLabelText(/user\.confirm-password/), { target: { value: confirm } });
    fireEvent.click(screen.getByLabelText(/login\.policy/));
}

beforeEach(() => {
    loginMock.mockReset();
    registerMock.mockReset();
});

test("auth inputs enforce client-side length caps", () => {
    const { container } = renderLoginDialog();

    expect(screen.getByLabelText(/common\.email/)).toHaveAttribute("maxlength", "254");
    expect(screen.getByLabelText(/^common\.password/)).toHaveAttribute("maxlength", "128");
    expect(container.querySelector("#password-confirm")).toHaveAttribute("maxlength", "128");
});

test("login maps backend field errors to the matching inputs", async () => {
    loginMock.mockRejectedValue(new ApiValidationError(400, "invalid request", {
        User: "too long",
    }));

    const { container } = renderLoginDialog();
    const email = screen.getByLabelText(/common\.email/);
    const password = screen.getByLabelText(/^common\.password/);
    fillLogin("user@example.com", "hunter2");
    submitForm(container);

    await waitFor(() => expect(email).toHaveClass("wrong"));
    expect(password).not.toHaveClass("wrong");
});

test("login marks both credentials when the backend maps both fields", async () => {
    loginMock.mockRejectedValue(new ApiValidationError(400, "invalid request", {
        User: "too long",
        Password: "required",
    }));

    const { container } = renderLoginDialog();
    const email = screen.getByLabelText(/common\.email/);
    const password = screen.getByLabelText(/^common\.password/);
    fillLogin("user@example.com", "hunter2");
    submitForm(container);

    await waitFor(() => expect(email).toHaveClass("wrong"));
    expect(password).toHaveClass("wrong");
});

test("login falls back to marking both credentials when no field maps", async () => {
    loginMock.mockRejectedValue(new Error("boom"));

    const { container } = renderLoginDialog();
    const email = screen.getByLabelText(/common\.email/);
    const password = screen.getByLabelText(/^common\.password/);
    fillLogin("user@example.com", "hunter2");
    submitForm(container);

    await waitFor(() => expect(email).toHaveClass("wrong"));
    expect(password).toHaveClass("wrong");
});

test("registration maps backend field errors to email and password inputs", async () => {
    registerMock.mockRejectedValue(new ApiValidationError(400, "invalid request", {
        User: "too long",
        Password: "too short",
    }));

    const { container } = renderLoginDialog();
    fireEvent.click(screen.getByLabelText(/login\.new account/));
    fillRegistration("user@example.com", "hunter2", "hunter2");
    submitForm(container);

    await waitFor(() => expect(screen.getByLabelText(/common\.email/)).toHaveClass("wrong"));
    expect(screen.getByLabelText(/^common\.password/)).toHaveClass("wrong");
    expect(screen.getByLabelText(/user\.confirm-password/)).toHaveClass("wrong");
});

test("registration falls back to the inline error when no field maps", async () => {
    registerMock.mockRejectedValue(new Error("boom"));

    const { container } = renderLoginDialog();
    fireEvent.click(screen.getByLabelText(/login\.new account/));
    fillRegistration("user@example.com", "hunter2", "hunter2");
    submitForm(container);

    expect(await screen.findByText("server-error.unknown")).toBeInTheDocument();
    expect(container.querySelector("#register-error")).toHaveTextContent("server-error.unknown");
});

test("a failed registration shows the neutral message", async () => {
    registerMock.mockResolvedValue({
        Error: "Couldn't create the account",
        ErrorCode: "registration_failed",
    });

    const { container } = renderLoginDialog();
    fireEvent.click(screen.getByLabelText(/login\.new account/));
    fillRegistration("user@example.com", "hunter2", "hunter2");
    submitForm(container);

    expect(await screen.findByText("server-error.registration_failed")).toBeInTheDocument();
});

test.each([
    ["login", false],
    ["registration", true],
])("%s marks the email field for a malformed email", async (_, register) => {
    const rejection = new ApiValidationError(400, "invalid request", { User: "invalid email" });
    loginMock.mockRejectedValue(rejection);
    registerMock.mockRejectedValue(rejection);

    const { container } = renderLoginDialog();
    if (register) {
        fireEvent.click(screen.getByLabelText(/login\.new account/));
        fillRegistration("user@example", "hunter2", "hunter2");
    } else {
        fillLogin("user@example", "hunter2");
    }
    submitForm(container);

    await waitFor(() => expect(screen.getByLabelText(/common\.email/)).toHaveClass("wrong"));
    expect(screen.getByLabelText(/^common\.password/)).not.toHaveClass("wrong");
});

test("registration shows the translated server error code", async () => {
    registerMock.mockResolvedValue({
        Error: "Password length must be at least 8 characters",
        ErrorCode: "password_too_short",
        ErrorParams: { min: "8" },
    });

    const { container } = renderLoginDialog();
    fireEvent.click(screen.getByLabelText(/login\.new account/));
    fillRegistration("user@example.com", "hunter2", "hunter2");
    submitForm(container);

    expect(await screen.findByText("server-error.password_too_short")).toBeInTheDocument();
    expect(screen.queryByText(/Password length must be/)).not.toBeInTheDocument();
});
