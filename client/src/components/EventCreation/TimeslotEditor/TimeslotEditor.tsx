import "./TimeslotEditor.css";

import { useTranslation } from "../../../context/useTranslation";
import { MAX_SLOT_SIZE, MAX_TIMESLOTS, MIN_SLOT_SIZE } from "../../../api/inputLimits";
import TimeInput from "../../TimeInput/TimeInput";
import { normalizeTimeInput } from "../../TimeInput/timeInput";

const NEW_SLOT_OFFSET_MINUTES = 20;

/*
 * The default time for a slot added after `previousTime`: 20 minutes later.
 * Empty when the previous time is not a valid time or the result would roll
 * past midnight, since all slots share the event's date.
 */
function nextSlotTime(previousTime: string): string {
    const normalized = normalizeTimeInput(previousTime);
    if (normalized === null) return "";

    const [hours, minutes] = normalized.split(":").map(Number);
    const total = hours * 60 + minutes + NEW_SLOT_OFFSET_MINUTES;
    if (total >= 24 * 60) return "";

    const pad = (value: number) => String(value).padStart(2, "0");
    return `${pad(Math.floor(total / 60))}:${pad(total % 60)}`;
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
        const time = lastRow ? nextSlotTime(displayTimeOf(lastRow, lastIndex)) : "";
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
