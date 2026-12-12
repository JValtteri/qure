import { useCallback, useEffect, useRef, useState } from 'react';

import { fetchSystemSettings, updateSystemSettings } from '../../api/api';
import { clearValidationFields, handleRequestError, markFields } from '../../api/fieldErrors';
import {
    MAX_RETENTION_SECONDS, MAX_SEAT_LIMIT, MAX_TIMESLOT_INCREMENT_MINUTES,
    MIN_RETENTION_SECONDS, MIN_SEAT_LIMIT, MIN_TIMESLOT_INCREMENT_MINUTES,
} from '../../api/inputLimits';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';

const incrementField = "timeslot-increment";
const retentionField = "retention";
const seatLimitField = "seat-limit";

const unitSeconds = { hours: 60 * 60, days: 24 * 60 * 60 } as const;
type RetentionUnit = keyof typeof unitSeconds;

/** Whole days are shown in days, any other retention in hours. */
function retentionInUnits(seconds: number): { value: string, unit: RetentionUnit } {
    if (seconds > 0 && seconds % unitSeconds.days === 0) {
        return { value: String(seconds / unitSeconds.days), unit: "days" };
    }
    return { value: String(seconds / unitSeconds.hours), unit: "hours" };
}

/** The retention in seconds, or undefined when it is not a whole number in range. */
function retentionSeconds(value: string, unit: RetentionUnit): number | undefined {
    const amount = Number(value);
    const seconds = amount * unitSeconds[unit];
    if (value.trim() === "" || !Number.isInteger(amount)
        || seconds < MIN_RETENTION_SECONDS || seconds > MAX_RETENTION_SECONDS) {
        return undefined;
    }
    return seconds;
}

/** The whole number in `text` if it is within min..max, otherwise null. */
function wholeInRange(text: string, min: number, max: number): number | null {
    if (text.trim() === "") {
        return null;
    }
    const value = Number(text);
    return Number.isInteger(value) && value >= min && value <= max ? value : null;
}

interface Props {
    active: boolean;
    setShowPopup: (value: React.SetStateAction<boolean>) => void;
    setPopupMessage: (value: React.SetStateAction<string>) => void;
}

/** The System settings tab of admin tools. Shown to full administrators only. */
function SystemSettings({ active, setShowPopup, setPopupMessage }: Props) {
    const { t } = useTranslation();
    const [increment, setIncrement] = useState("");
    const [retention, setRetention] = useState("");
    const [retentionUnit, setRetentionUnit] = useState<RetentionUnit>("hours");
    const [seatLimit, setSeatLimit] = useState("");
    const generation = useRef(0);

    const showMessage = useCallback((message: string) => {
        setPopupMessage(message);
        setShowPopup(true);
    }, [setPopupMessage, setShowPopup]);

    const showRetention = (seconds: number) => {
        const shown = retentionInUnits(seconds);
        setRetention(shown.value);
        setRetentionUnit(shown.unit);
    };

    useEffect(() => {
        if (!active) {
            return;
        }
        const request = ++generation.current;
        fetchSystemSettings()
            .then(settings => {
                if (request === generation.current && !settings.ErrorCode) {
                    setIncrement(String(settings.TimeslotIncrementMinutes));
                    const shown = retentionInUnits(settings.RetentionSeconds);
                    setRetention(shown.value);
                    setRetentionUnit(shown.unit);
                    setSeatLimit(String(settings.MaxSeatsPerUser));
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, [active]);

    const handleApply = async () => {
        clearValidationFields([incrementField, retentionField, seatLimitField]);
        const minutes = wholeInRange(increment, MIN_TIMESLOT_INCREMENT_MINUTES, MAX_TIMESLOT_INCREMENT_MINUTES);
        if (minutes === null) {
            markFields([incrementField]);
            showMessage(t("error.invalid increment", {
                min: String(MIN_TIMESLOT_INCREMENT_MINUTES),
                max: String(MAX_TIMESLOT_INCREMENT_MINUTES),
            }));
            return;
        }
        const seconds = retentionSeconds(retention, retentionUnit);
        if (seconds === undefined) {
            markFields([retentionField]);
            showMessage(t("error.invalid retention", { max: String(MAX_RETENTION_SECONDS / unitSeconds.days) }));
            return;
        }
        const seats = wholeInRange(seatLimit, MIN_SEAT_LIMIT, MAX_SEAT_LIMIT);
        if (seats === null) {
            markFields([seatLimitField]);
            showMessage(t("error.invalid seat limit", {
                min: String(MIN_SEAT_LIMIT),
                max: String(MAX_SEAT_LIMIT),
            }));
            return;
        }
        try {
            const saved = await updateSystemSettings({
                TimeslotIncrementMinutes: minutes,
                RetentionSeconds: seconds,
                MaxSeatsPerUser: seats,
            });
            if (saved.ErrorCode) {
                showMessage(serverErrorText(t, saved));
                return;
            }
            ++generation.current;   // A load still in flight must not overwrite the saved value
            setIncrement(String(saved.TimeslotIncrementMinutes));
            showRetention(saved.RetentionSeconds);
            setSeatLimit(String(saved.MaxSeatsPerUser));
            showMessage(t("notification.success"));
        } catch (error: unknown) {
            handleRequestError(error, {
                TimeslotIncrementMinutes: incrementField,
                RetentionSeconds: retentionField,
                MaxSeatsPerUser: seatLimitField,
            },
                () => showMessage(requestErrorText(t, error)));
        }
    };

    return (
        <div id='system-settings' className='grid account-tab'>
            <label htmlFor={incrementField}>{t("settings.timeslot-increment")}:</label>
            <input
                type="number"
                id={incrementField}
                value={increment}
                min={MIN_TIMESLOT_INCREMENT_MINUTES}
                max={MAX_TIMESLOT_INCREMENT_MINUTES}
                onChange={e => setIncrement(e.target.value)}
                required
            />
            <label htmlFor={retentionField}>{t("settings.retention")}:</label>
            <div className='retention-input'>
                <input
                    type="number"
                    id={retentionField}
                    value={retention}
                    min={0}
                    step={1}
                    onChange={e => setRetention(e.target.value)}
                    required
                />
                <select
                    id="retention-unit"
                    aria-label={t("settings.retention-unit")}
                    value={retentionUnit}
                    onChange={e => setRetentionUnit(e.target.value as RetentionUnit)}
                >
                    <option value="hours">{t("settings.hours")}</option>
                    <option value="days">{t("settings.days")}</option>
                </select>
            </div>
            <label htmlFor={seatLimitField}>{t("settings.seat-limit")}:</label>
            <input
                type="number"
                id={seatLimitField}
                value={seatLimit}
                min={MIN_SEAT_LIMIT}
                max={MAX_SEAT_LIMIT}
                onChange={e => setSeatLimit(e.target.value)}
                required
            />
            <button
                id="apply-settings"
                className='selected'
                onClick={ () => { void handleApply(); } }
                >{t("common.apply")}</button>
        </div>
    );
}

export default SystemSettings;
