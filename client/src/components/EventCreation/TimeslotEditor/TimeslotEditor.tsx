import "./TimeslotEditor.css";

import { useEffect, useState } from "react";

import { useTranslation } from "../../../context/useTranslation";
import { fetchPublicSettings } from "../../../api/api";
import {
    DEFAULT_TIMESLOT_INCREMENT_MINUTES, MAX_SLOT_SIZE, MAX_TIMESLOTS, MIN_SLOT_SIZE,
} from "../../../api/inputLimits";
import TimeInput from "../../TimeInput/TimeInput";
import { normalizeTimeInput, stepTimeInput } from "../../TimeInput/timeInput";

/*
 * The default time for a slot added after `previousTime`: `increment` minutes
 * later, wrapping past midnight. Empty when the previous time is not a valid time.
 */
function nextSlotTime(previousTime: string, increment: number): string {
    if (normalizeTimeInput(previousTime) === null) return "";
    return stepTimeInput(previousTime, increment);
}

/*
 * The timeslot increment from the system settings. It is the default while
 * the settings load, and stays the default if they cannot be read.
 */
function useTimeslotIncrement(): number {
    const [increment, setIncrement] = useState(DEFAULT_TIMESLOT_INCREMENT_MINUTES);
    useEffect(() => {
        let current = true;
        const load = async () => {
            try {
                const settings = await fetchPublicSettings();
                if (current && settings.TimeslotIncrementMinutes > 0) {
                    setIncrement(settings.TimeslotIncrementMinutes);
                }
            } catch (error: unknown) {
                console.warn(error instanceof Error ? error.message : String(error));
            }
        };
        void load();
        return () => { current = false; };
    }, []);
    return increment;
}

export interface TimeslotRow {
    time: string;
    groupSize: number;
}

interface Props {
    startTime: string;
    rows: TimeslotRow[];
    onChange: (rows: TimeslotRow[]) => void;
}

function TimeslotEditor({ startTime, rows, onChange }: Props) {
    const { t } = useTranslation();
    const increment = useTimeslotIncrement();

    const handleTimeChange = (index: number, newTime: string) => {
        onChange(rows.map((row, i) => (i === index ? { ...row, time: newTime } : row)));
    };

    const handleGroupSizeChange = (index: number, newSize: number) => {
        onChange(rows.map((row, i) => (i === index ? { ...row, groupSize: newSize } : row)));
    };

    const displayTimeOf = (row: TimeslotRow, index: number) =>
        index === 0 && row.time === "" ? startTime : row.time;

    const addTimeslot = () => {
        const lastIndex = rows.length - 1;
        const lastRow = rows[lastIndex];
        const time = lastRow ? nextSlotTime(displayTimeOf(lastRow, lastIndex), increment) : "";
        const groupSize = lastRow ? lastRow.groupSize : 0;
        onChange([...rows, { time, groupSize }]);
    };

    const removeTimeslot = (index: number) => {
        onChange(rows.filter((_, i) => i !== index));
    };

    const renderTimeslotRow = (row: TimeslotRow, index: number) => {
        const isLastRow = index === rows.length - 1;
        const timeInputId = `timeslot-time-${index}`;
        const displayTime = displayTimeOf(row, index);
        const followsStart = index === 0 && row.time === "";

        return (
            <div key={index} className="timeslot-editor-row">
                <label htmlFor={timeInputId}>{index + 1}.</label>
                <TimeInput
                    id={timeInputId}
                    value={displayTime}
                    onChange={(value) => handleTimeChange(index, value)}
                    disabled={followsStart}
                    required={!followsStart}
                />
                <label className="timeslot-label" htmlFor={`group-size-${index}`}>{t("event.group-size")}:</label>
                <input
                    id={`group-size-${index}`}
                    className="group-size"
                    type="number"
                    value={row.groupSize}
                    min={MIN_SLOT_SIZE}
                    max={MAX_SLOT_SIZE}
                    onChange={(e) => handleGroupSizeChange(index, Number(e.target.value))}
                    required
                />
                <button type="button" id="newline-btn" onClick={() => removeTimeslot(index)} disabled={index === 0}>
                    <b>-</b>
                </button>
                {isLastRow && (
                    <button
                        type="button"
                        id="newline-btn"
                        onClick={addTimeslot}
                        disabled={rows.length >= MAX_TIMESLOTS}
                    >
                        <b>+</b>
                    </button>
                )}
            </div>
        );
    };

    return (
        <>
            {rows.map((row, index) => renderTimeslotRow(row, index))}
        </>
    );
}

export default TimeslotEditor;
