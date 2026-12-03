import { describe, expect, test } from '@jest/globals';

import {
    clearInvalidTimeInputs,
    markInvalidTimeInputs,
    maskTimeInput,
    normalizeTimeInput,
    stepTimeInput,
} from './timeInput';

describe("maskTimeInput", () => {
    test.each([
        ["0930", "09:30"],
        ["930", "930"],
        ["9:5", "9:5"],
        ["ab09:30cd", "09:30"],
        ["09:30:00", "09:30"],
        ["12:345", "12:34"],
        ["", ""],
    ])("masks %s as %s", (input, expected) => {
        expect(maskTimeInput(input)).toBe(expected);
    });
});

describe("normalizeTimeInput", () => {
    test.each([
        ["0", "00:00"],
        ["9", "09:00"],
        ["09", "09:00"],
        ["930", "09:30"],
        ["0930", "09:30"],
        ["1230", "12:30"],
        ["9:5", "09:05"],
        ["09:05", "09:05"],
        [" 9:30 ", "09:30"],
        ["23:59", "23:59"],
        ["0:0", "00:00"],
    ])("normalizes %s to %s", (input, expected) => {
        expect(normalizeTimeInput(input)).toBe(expected);
    });

    test.each([
        "",
        " ",
        "24:00",
        "23:60",
        "12345",
        "12:345",
        "ab",
        "1:2:3",
        "-1:00",
        "9:",
        ":30",
    ])("rejects %s", (input) => {
        expect(normalizeTimeInput(input)).toBeNull();
    });
});

describe("stepTimeInput", () => {
    test.each([
        ["09:30", 1, "09:31"],
        ["09:30", -1, "09:29"],
        ["23:59", 1, "00:00"],
        ["00:00", -1, "23:59"],
        ["09:30", 90, "11:00"],
        ["", 1, "00:01"],
        ["nonsense", -1, "23:59"],
    ])("steps %s by %i to %s", (input, delta, expected) => {
        expect(stepTimeInput(input, delta)).toBe(expected);
    });
});

describe("markInvalidTimeInputs", () => {
    test("marks only invalid inputs and reports invalid", () => {
        const root = document.createElement("div");
        const valid = document.createElement("input");
        valid.setAttribute("data-time-input", "");
        valid.value = "09:30";
        const invalid = document.createElement("input");
        invalid.setAttribute("data-time-input", "");
        invalid.value = "25:00";
        root.append(valid, invalid);

        expect(markInvalidTimeInputs(root)).toBe(false);
        expect(valid.classList.contains("wrong")).toBe(false);
        expect(invalid.classList.contains("wrong")).toBe(true);
    });

    test("reports valid and clears old error marks", () => {
        const root = document.createElement("div");
        const input = document.createElement("input");
        input.setAttribute("data-time-input", "");
        input.value = "09:30";
        input.classList.add("wrong");
        root.append(input);

        expect(markInvalidTimeInputs(root)).toBe(true);
        expect(input.classList.contains("wrong")).toBe(false);
    });

    test("treats an empty required input as invalid", () => {
        const root = document.createElement("div");
        const input = document.createElement("input");
        input.setAttribute("data-time-input", "");
        input.required = true;
        input.value = "";
        root.append(input);

        expect(markInvalidTimeInputs(root)).toBe(false);
        expect(input.classList.contains("wrong")).toBe(true);
    });

    test("allows an empty optional input", () => {
        const root = document.createElement("div");
        const input = document.createElement("input");
        input.setAttribute("data-time-input", "");
        input.value = "";
        root.append(input);

        expect(markInvalidTimeInputs(root)).toBe(true);
        expect(input.classList.contains("wrong")).toBe(false);
    });

    test("ignores disabled inputs", () => {
        const root = document.createElement("div");
        const input = document.createElement("input");
        input.setAttribute("data-time-input", "");
        input.disabled = true;
        input.required = true;
        input.value = "";
        input.classList.add("wrong");
        root.append(input);

        expect(markInvalidTimeInputs(root)).toBe(true);
        expect(input.classList.contains("wrong")).toBe(false);
    });
});

describe("clearInvalidTimeInputs", () => {
    test("removes error marks from time inputs", () => {
        const root = document.createElement("div");
        const input = document.createElement("input");
        input.setAttribute("data-time-input", "");
        input.classList.add("wrong");
        root.append(input);

        clearInvalidTimeInputs(root);

        expect(input.classList.contains("wrong")).toBe(false);
    });
});
