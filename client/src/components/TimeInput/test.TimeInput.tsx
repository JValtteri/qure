/* eslint-disable react-refresh/only-export-components */
import "@testing-library/jest-dom/jest-globals";
import { afterEach, describe, expect, jest, test } from "@jest/globals";
import { act, fireEvent, render, screen } from "@testing-library/react";
import { useState } from "react";

import TimeInput from "./TimeInput";

const originalMatchMedia = window.matchMedia;
let desktopMatches = false;
let matchMediaListeners: Array<(event: MediaQueryListEvent) => void> = [];

function setDesktop(isDesktop: boolean) {
    desktopMatches = isDesktop;
    matchMediaListeners = [];
    const matchMedia = (query: string) => ({
        get matches() {
            return desktopMatches;
        },
        media: query,
        onchange: null,
        addEventListener: (_: string, listener: (event: MediaQueryListEvent) => void) => {
            matchMediaListeners.push(listener);
        },
        removeEventListener: jest.fn(),
        addListener: jest.fn(),
        removeListener: jest.fn(),
        dispatchEvent: jest.fn(),
    });
    window.matchMedia = jest.fn(matchMedia) as unknown as typeof window.matchMedia;
}

function switchViewport(isDesktop: boolean) {
    desktopMatches = isDesktop;
    act(() => {
        matchMediaListeners.forEach((listener) => {
            listener({ matches: isDesktop } as MediaQueryListEvent);
        });
    });
}

function Controlled({ initial = "" }: { initial?: string }) {
    const [value, setValue] = useState(initial);
    return (
        <>
            <TimeInput value={value} onChange={setValue} />
            <output data-testid="value">{value}</output>
        </>
    );
}

function renderDesktop(initial = "") {
    setDesktop(true);
    return render(<Controlled initial={initial} />);
}

function timeInput(): HTMLInputElement {
    return screen.getByPlaceholderText("HH:mm") as HTMLInputElement;
}

afterEach(() => {
    if (originalMatchMedia) {
        window.matchMedia = originalMatchMedia;
    } else {
        delete (window as unknown as { matchMedia?: typeof window.matchMedia }).matchMedia;
    }
});

describe("native mobile control", () => {
    test("renders a native time input below the desktop breakpoint", () => {
        setDesktop(false);
        const onChange = jest.fn();
        const { container } = render(
            <TimeInput id="start-time" value="09:30" onChange={onChange} required />
        );
        const input = container.querySelector("input") as HTMLInputElement;

        expect(input).toHaveAttribute("type", "time");
        expect(input).toHaveAttribute("id", "start-time");
        expect(input).toBeRequired();

        fireEvent.change(input, { target: { value: "10:15" } });
        expect(onChange).toHaveBeenCalledWith("10:15");
    });
});

describe("desktop control", () => {
    test("renders a single 24-hour text input", () => {
        renderDesktop("09:30");

        expect(timeInput()).toHaveAttribute("type", "text");
        expect(timeInput()).toHaveAttribute("inputmode", "numeric");
        expect(timeInput()).toHaveAttribute("placeholder", "HH:mm");
        expect(timeInput()).toHaveValue("09:30");
        expect(screen.getAllByRole("textbox")).toHaveLength(1);
    });

    test("masks a four-digit time while typing", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "0930" } });
        expect(timeInput()).toHaveValue("09:30");
        expect(screen.getByTestId("value")).toHaveTextContent("09:30");
    });

    test("ignores characters that cannot be part of a time", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "ab" } });
        expect(timeInput()).toHaveValue("");
        expect(screen.getByTestId("value")).toHaveTextContent("");
    });

    test("accepts forgiving input and normalizes on blur", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "930" } });
        expect(timeInput()).toHaveValue("930");
        expect(screen.getByTestId("value")).toHaveTextContent("09:30");

        fireEvent.blur(timeInput());
        expect(timeInput()).toHaveValue("09:30");
    });

    test("normalizes a short minute value", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "9:5" } });
        expect(screen.getByTestId("value")).toHaveTextContent("09:05");

        fireEvent.blur(timeInput());
        expect(timeInput()).toHaveValue("09:05");
    });

    test("steps minutes with arrow keys and wraps at midnight", () => {
        renderDesktop("23:59");

        fireEvent.keyDown(timeInput(), { key: "ArrowUp" });
        expect(timeInput()).toHaveValue("00:00");
        expect(screen.getByTestId("value")).toHaveTextContent("00:00");

        fireEvent.keyDown(timeInput(), { key: "ArrowDown" });
        expect(timeInput()).toHaveValue("23:59");
    });

    test("marks invalid input on blur and keeps the committed value empty", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "25:00" } });
        expect(screen.getByTestId("value")).toHaveTextContent("");

        fireEvent.blur(timeInput());
        expect(timeInput()).toHaveClass("wrong");
        expect(screen.getByTestId("value")).toHaveTextContent("");
    });

    test("clears the error mark once the value is valid", () => {
        renderDesktop("");

        fireEvent.change(timeInput(), { target: { value: "25:00" } });
        fireEvent.blur(timeInput());
        expect(timeInput()).toHaveClass("wrong");

        fireEvent.change(timeInput(), { target: { value: "09:30" } });
        expect(timeInput()).not.toHaveClass("wrong");
    });

    test("accepts external value changes without reformatting the draft", () => {
        setDesktop(true);
        const onChange = jest.fn();
        const { rerender } = render(<TimeInput value="09:30" onChange={onChange} />);

        expect(timeInput()).toHaveValue("09:30");

        rerender(<TimeInput value="11:00" onChange={onChange} />);
        expect(timeInput()).toHaveValue("11:00");
    });

    test("honours disabled and required", () => {
        setDesktop(true);
        render(<TimeInput value="09:30" onChange={() => {}} disabled required />);

        expect(timeInput()).toBeDisabled();
        expect(timeInput()).toBeRequired();
    });

    test("switches back to the native input when the viewport shrinks", () => {
        setDesktop(true);
        const { container } = render(<TimeInput value="09:30" onChange={() => {}} />);

        expect(container.querySelector("input")).toHaveAttribute("type", "text");

        switchViewport(false);
        expect(container.querySelector("input")).toHaveAttribute("type", "time");
    });
});
