import '@testing-library/jest-dom/jest-globals';
import { afterEach, describe, expect, test } from "@jest/globals";

import { ApiValidationError } from "./apiError";
import { clearValidationFields, markValidationFields, requestErrorMessage } from "./fieldErrors";

function input(id: string): HTMLInputElement {
    const element = document.createElement("input");
    element.id = id;
    document.body.appendChild(element);
    return element;
}

describe("fieldErrors", () => {
    afterEach(() => {
        document.body.innerHTML = "";
    });

    test("marks mapped inputs and reports a match", () => {
        const user = input("user-input");
        const password = input("password-input");
        const error = new ApiValidationError(400, "invalid request", {
            User: "too long",
            Password: "required",
        });

        const matched = markValidationFields(error, {
            User: "user-input",
            Password: ["password-input"],
        });

        expect(matched).toBe(true);
        expect(user).toHaveClass("wrong");
        expect(password).toHaveClass("wrong");
    });

    test("ignores fields that are not in the error or not in the DOM", () => {
        const matched = markValidationFields(
            new ApiValidationError(400, "invalid request", { User: "required" }),
            { Password: "missing-input" },
        );

        expect(matched).toBe(false);
    });

    test("returns false for generic errors", () => {
        expect(markValidationFields(new Error("boom"), { User: "user-input" })).toBe(false);
    });

    test("clears mapped inputs", () => {
        const user = input("user-input");
        user.classList.add("wrong");

        clearValidationFields(["user-input"]);

        expect(user).not.toHaveClass("wrong");
    });

    test("requestErrorMessage falls back to string conversion", () => {
        expect(requestErrorMessage(new Error("boom"))).toBe("boom");
        expect(requestErrorMessage("boom")).toBe("boom");
    });
});
