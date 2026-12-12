import { useCallback, useEffect, useRef, useState } from 'react';

import { fetchSystemSettings, updateSystemSettings } from '../../api/api';
import { clearValidationFields, handleRequestError, markFields } from '../../api/fieldErrors';
import { MAX_TIMESLOT_INCREMENT_MINUTES, MIN_TIMESLOT_INCREMENT_MINUTES } from '../../api/inputLimits';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';

const incrementField = "timeslot-increment";

interface Props {
    active: boolean;
    setShowPopup: (value: React.SetStateAction<boolean>) => void;
    setPopupMessage: (value: React.SetStateAction<string>) => void;
}

/** The System settings tab of admin tools. Shown to full administrators only. */
function SystemSettings({ active, setShowPopup, setPopupMessage }: Props) {
    const { t } = useTranslation();
    const [increment, setIncrement] = useState("");
    const generation = useRef(0);

    const showMessage = useCallback((message: string) => {
        setPopupMessage(message);
        setShowPopup(true);
    }, [setPopupMessage, setShowPopup]);

    useEffect(() => {
        if (!active) {
            return;
        }
        const request = ++generation.current;
        fetchSystemSettings()
            .then(settings => {
                if (request === generation.current && !settings.ErrorCode) {
                    setIncrement(String(settings.TimeslotIncrementMinutes));
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, [active]);

    const handleApply = async () => {
        clearValidationFields([incrementField]);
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
        try {
            const saved = await updateSystemSettings(minutes);
            if (saved.ErrorCode) {
                showMessage(serverErrorText(t, saved));
                return;
            }
            ++generation.current;   // A load still in flight must not overwrite the saved value
            setIncrement(String(saved.TimeslotIncrementMinutes));
            showMessage(t("notification.success"));
        } catch (error: unknown) {
            handleRequestError(error, { TimeslotIncrementMinutes: incrementField },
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
            <button
                id="apply-settings"
                className='selected'
                onClick={ () => { void handleApply(); } }
                >{t("common.apply")}</button>
        </div>
    );
}

export default SystemSettings;
