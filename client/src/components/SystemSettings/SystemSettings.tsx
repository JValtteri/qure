import { useCallback, useEffect, useRef, useState } from 'react';

import { fetchSystemSettings, updateSystemSettings } from '../../api/api';
import { clearValidationFields, handleRequestError, markFields } from '../../api/fieldErrors';
import {
    MAX_RETENTION_SECONDS, MAX_TIMESLOT_INCREMENT_MINUTES, MIN_RETENTION_SECONDS, MIN_TIMESLOT_INCREMENT_MINUTES,
} from '../../api/inputLimits';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';

const incrementField = "timeslot-increment";
const retentionField = "retention";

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
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, [active]);

    const handleApply = async () => {
        clearValidationFields([incrementField, retentionField]);
        const minutes = Number(increment);
        if (!Number.isInteger(minutes)
            || minutes < MIN_TIMESLOT_INCREMENT_MINUTES
            || minutes > MAX_TIMESLOT_INCREMENT_MINUTES) {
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
        try {
            const saved = await updateSystemSettings({ TimeslotIncrementMinutes: minutes, RetentionSeconds: seconds });
            if (saved.ErrorCode) {
                showMessage(serverErrorText(t, saved));
                return;
            }
            ++generation.current;   // A load still in flight must not overwrite the saved value
            setIncrement(String(saved.TimeslotIncrementMinutes));
            showRetention(saved.RetentionSeconds);
            showMessage(t("notification.success"));
        } catch (error: unknown) {
            handleRequestError(error, { TimeslotIncrementMinutes: incrementField, RetentionSeconds: retentionField },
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
            <button
                id="apply-settings"
                className='selected'
                onClick={ () => { void handleApply(); } }
                >{t("common.apply")}</button>
        </div>
    );
}

export default SystemSettings;
