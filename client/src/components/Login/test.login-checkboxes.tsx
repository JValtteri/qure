import { expect, jest, test } from "@jest/globals";
import type { Signal } from "@preact/signals-react";
import { fireEvent, render, screen } from "@testing-library/react";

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

test("policy consent label is associated with a real checkbox", () => {
    renderLoginDialog();

    const policyCheckbox = screen.getByLabelText(/login\.policy/);

    expect(policyCheckbox.id).toBe("gdpr-accept");
    expect((policyCheckbox as HTMLInputElement).type).toBe("checkbox");
});

test("both account-creation checkboxes toggle when their labels are tapped", () => {
    renderLoginDialog();

    const newAccountLabel = screen.getByText(/login\.new account/).closest("label")!;
    const newAccount = screen.getByLabelText(/login\.new account/) as HTMLInputElement;
    fireEvent.click(newAccountLabel);

    expect(newAccount.checked).toBe(true);

    const policyLabel = screen.getByText("login.policy").closest("label")!;
    const policyCheckbox = screen.getByLabelText(/login\.policy/) as HTMLInputElement;
    fireEvent.click(policyLabel);

    expect(policyCheckbox.checked).toBe(true);
});

test("policy details stay outside the consent label", () => {
    renderLoginDialog();

    const policyLabel = screen.getByText("login.policy").closest("label")!;

    expect(policyLabel.querySelector(".tooltip")).toBeNull();
    expect(policyLabel.parentElement?.id).toBe("policy-accept");
});

test("policy checkbox toggles through onChange", () => {
    renderLoginDialog();

    const newAccount = screen.getByLabelText(/login\.new account/) as HTMLInputElement;
    fireEvent.click(newAccount);

    const policyCheckbox = screen.getByLabelText(/login\.policy/) as HTMLInputElement;
    expect(policyCheckbox.checked).toBe(false);
    fireEvent.click(policyCheckbox);
    expect(policyCheckbox.checked).toBe(true);
});
