import "./TimeInput.css";

import { useEffect, useRef, useState, useSyncExternalStore, type KeyboardEvent } from "react";

import { maskTimeInput, normalizeTimeInput, stepTimeInput, WRONG_CLASS } from "./timeInput";

const DESKTOP_QUERY = "(min-width: 741px)";

export interface TimeInputProps {
    id?: string;
    value: string;
    onChange: (value: string) => void;
    disabled?: boolean;
    required?: boolean;
}

function hasMatchMedia(): boolean {
    return typeof window !== "undefined" && typeof window.matchMedia === "function";
}

function subscribeToDesktopQuery(onChange: () => void): () => void {
    if (!hasMatchMedia()) return () => {};

    const query = window.matchMedia(DESKTOP_QUERY);
    query.addEventListener("change", onChange);
    return () => query.removeEventListener("change", onChange);
}

function isDesktopSnapshot(): boolean {
    return hasMatchMedia() && window.matchMedia(DESKTOP_QUERY).matches;
}

function useIsDesktop(): boolean {
    return useSyncExternalStore(subscribeToDesktopQuery, isDesktopSnapshot, () => false);
}

/*
 * Native time inputs are good touch pickers but follow the OS locale, which
 * cannot be forced to 24 hours. Desktop gets a 24-hour text field instead.
 */
function TimeInput(props: TimeInputProps) {
    const isDesktop = useIsDesktop();

    if (!isDesktop) {
        return <NativeTimeInput {...props} />;
    }

    return <DesktopTimeInput {...props} />;
}

function NativeTimeInput({ id, value, onChange, disabled, required }: TimeInputProps) {
    return (
        <input
            id={id}
            className="time-input"
            data-time-input
            type="time"
            value={value}
            onChange={(event) => onChange(event.target.value)}
            disabled={disabled}
            required={required}
        />
    );
}

function DesktopTimeInput({ id, value, onChange, disabled, required }: TimeInputProps) {
    const [draft, setDraft] = useState(value);
    const inputRef = useRef<HTMLInputElement>(null);
    const lastEmitted = useRef(value);

    // Follow value changes that come from outside (e.g. loading an event),
    // but never overwrite what the user is currently typing.
    useEffect(() => {
        if (value !== lastEmitted.current) {
            lastEmitted.current = value;
            setDraft(value);
        }
    }, [value]);

    const emit = (next: string) => {
        lastEmitted.current = next;
        onChange(next);
    };

    const markInvalid = () => inputRef.current?.classList.add(WRONG_CLASS);
    const markValid = () => inputRef.current?.classList.remove(WRONG_CLASS);

    const handleChange = (raw: string) => {
        const masked = maskTimeInput(raw);
        setDraft(masked);
        const normalized = normalizeTimeInput(masked);
        if (normalized === null) {
            // Keep the parent in sync so an invalid or half-typed value can
            // never be silently saved as an older valid time.
            emit("");
            return;
        }
        markValid();
        emit(normalized);
    };

    const handleBlur = () => {
        if (draft.trim() === "" && !required) {
            markValid();
            return;
        }

        const normalized = normalizeTimeInput(draft);
        if (normalized === null) {
            markInvalid();
            return;
        }

        setDraft(normalized);
        emit(normalized);
        markValid();
    };

    const handleKeyDown = (event: KeyboardEvent<HTMLInputElement>) => {
        if (event.key !== "ArrowUp" && event.key !== "ArrowDown") return;

        event.preventDefault();
        const next = stepTimeInput(draft, event.key === "ArrowUp" ? 1 : -1);
        setDraft(next);
        emit(next);
        markValid();
    };

    return (
        <input
            ref={inputRef}
            id={id}
            className="time-input"
            data-time-input
            type="text"
            inputMode="numeric"
            autoComplete="off"
            placeholder="HH:mm"
            maxLength={5}
            value={draft}
            onChange={(event) => handleChange(event.target.value)}
            onBlur={handleBlur}
            onKeyDown={handleKeyDown}
            disabled={disabled}
            required={required}
        />
    );
}

export default TimeInput;
