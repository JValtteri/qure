import { useState } from 'react';

import { editPassword } from '../../api/api';
import { handleRequestError, markFields } from '../../api/fieldErrors';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';
import { passwordChosen } from '../../state/appState';

import NewPasswordDialog from '../NewPasswordDialog/NewPasswordDialog';
import { newPasswordFieldIds } from '../NewPasswordDialog/fieldIds';


const idPrefix = "booker";

interface Props {
    hidden: boolean;
    email: string;
    reservationID: string;
    /** Called when the dialog closes; `passwordSet` is false when skipped. */
    onClose: (passwordSet: boolean)=>void;
}

/**
 * Offered after an anonymous booking. The booking's temporary account uses
 * the reservation ID as its password; this lets the booker choose their own
 * through the usual password change, with the reservation ID as the current
 * password. Skipping keeps the reservation ID.
 */
function BookerPasswordDialog({hidden, email, reservationID, onClose}: Props) {
    const { t } = useTranslation();
    const [error, setError] = useState("");

    const close = (passwordSet: boolean) => {
        setError("");
        onClose(passwordSet);
    };

    const handleApply = async (newPassword: string) => {
        setError("");
        try {
            const resp = await editPassword(email, reservationID, newPassword);
            if (resp.Success) {
                passwordChosen();
                close(true);
                return;
            }
            markFields(newPasswordFieldIds(idPrefix));
            setError(serverErrorText(t, resp));
        } catch (error: unknown) {
            handleRequestError(error, { NewPassword: newPasswordFieldIds(idPrefix) }, () => {
                setError(requestErrorText(t, error));
            });
        }
    };

    return (
        <NewPasswordDialog
            hidden={hidden}
            idPrefix={idPrefix}
            title={t("user.set password title")}
            cancelBtnName={t("user.skip")}
            onApply={ (newPassword) => void handleApply(newPassword) }
            onCancel={ () => close(false) }
        >
            <label className="small-label">{t("notification.your id")}:</label>
            <p className="centered reservation-code">{reservationID}</p>
            <p className="dialog-text">{t("user.set password info")}</p>
            { error !== "" && <p className="dialog-text" role="alert">{error}</p> }
        </NewPasswordDialog>
    );
}

export default BookerPasswordDialog;
