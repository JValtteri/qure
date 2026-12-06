import "./TimeslotEditor.css";

import { useTranslation } from "../../../context/useTranslation";
import TimeInput from "../../TimeInput/TimeInput";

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

    const addTimeslot = () => {
        const lastGroupSize = rows.length > 0 ? rows[rows.length - 1].groupSize : 0;
        onChange([...rows, { time: "", groupSize: lastGroupSize }]);
    };

    const removeTimeslot = (index: number) => {
        onChange(rows.filter((_, i) => i !== index));
    };

    const renderTimeslotRow = (row: TimeslotRow, index: number) => {
        const isLastRow = index === rows.length - 1;
        const timeInputId = `timeslot-time-${index}`;
        const displayTime = index === 0 && row.time === "" ? startTime : row.time;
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
                    min={1}
                    onChange={(e) => handleGroupSizeChange(index, Number(e.target.value))}
                    required
                />
                <button type="button" id="newline-btn" onClick={() => removeTimeslot(index)} disabled={index === 0}>
                    <b>-</b>
                </button>
                {isLastRow && (
                    <button type="button" id="newline-btn" onClick={addTimeslot}>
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
