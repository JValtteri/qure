import { useState } from 'react';

import { convertAccount } from '../../api/api';
import { handleRequestError, markFields } from '../../api/fieldErrors';
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { useTranslation } from '../../context/useTranslation';
import { accountMadePermanent, type TemporaryAccount } from '../../state/appState';
import { posixToLongDate } from '../../utils/utils';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';
import NewPasswordDialog from '../NewPasswordDialog/NewPasswordDialog';
import { newPasswordFieldIds } from '../NewPasswordDialog/fieldIds';


const idPrefix = "convert";

interface Props {
    username: string;
    temporary: TemporaryAccount;
    /** Shows a message to the user, e.g. in the account view's popup. */
    onMessage: (message: string)=>void;
}

/**
 * Tells a temporary user when their account expires and lets them make it
 * permanent. While the account still has its generated password (the
 * reservation ID) a new password is required; otherwise a confirmation is
 * enough.
 */
function MakePermanentAccount({username, temporary, onMessage}: Props) {
    const { t, language } = useTranslation();
    const [showDialog, setShowDialog] = useState(false);
    const [error, setError] = useState("");

    const close = () => {
        setError("");
        setShowDialog(false);
    };

    const succeeded = () => {
        close();
        accountMadePermanent();
        onMessage(t("user.made permanent"));
    };

    const convertWithPassword = async (newPassword: string) => {
        setError("");
        try {
            const resp = await convertAccount(username, newPassword);
            if (resp.Success) {
                succeeded();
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

    const convertWithConfirmation = async () => {
        try {
            const resp = await convertAccount(username);
            if (resp.Success) {
                succeeded();
                return;
            }
            close();
            onMessage(serverErrorText(t, resp));
        } catch (error: unknown) {
            close();
            onMessage(requestErrorText(t, error));
        }
    };

    return (
        <div className='temporary-account'>
            <p>{t("user.temporary account", { date: posixToLongDate(temporary.expiresDt, language) })}</p>
            <button id='make-permanent' onClick={ () => setShowDialog(true) }>{t("user.make permanent")}</button>

            <NewPasswordDialog
                hidden={!showDialog || !temporary.generatedPassword}
                idPrefix={idPrefix}
                title={t("user.make permanent title")}
                onApply={ (newPassword) => void convertWithPassword(newPassword) }
                onCancel={close}
            >
                <p className="dialog-text">{t("user.make permanent info")}</p>
                { error !== "" && <p className="dialog-text" role="alert">{error}</p> }
            </NewPasswordDialog>

            { showDialog && !temporary.generatedPassword &&
            <ConfirmDialog
                hidden={false}
                confirmBtnClass='selected'
                onConfirm={ () => void convertWithConfirmation() }
                onCancel={close}
            >
                <h3 className='dialog-text'>{t("user.make permanent title")}</h3>
                <p className='dialog-text'>{t("user.make permanent confirm")}</p>
            </ConfirmDialog>
            }
        </div>
    );
}

export default MakePermanentAccount;
