import { useState } from 'react';

import { useTranslation } from '../../context/useTranslation';
import { MAX_PASSWORD_LENGTH } from '../../api/inputLimits';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';


interface Props {
    hidden: boolean;
    onConfirm: (adminPassword: string)=>void;
    onCancel: ()=>void;
    userName: string;
}

/** Asks the admin for their own password to confirm a user's password change. */
function ConfirmPasswordChangeDialog({hidden, onConfirm, onCancel, userName}: Props) {
    const { t } = useTranslation();
    const [password, setPassword] = useState("");

    // Keep hidden dialogs out of the DOM so field marking only targets a
    // visible input; otherwise fall back to the popup message.
    if (hidden) {
        return null;
    }

    return(
       <ConfirmDialog
            hidden={hidden}
            confirmBtnClass='selected'
            onConfirm={ () => {
                setPassword("");
                onConfirm(password);
            } }
            onCancel={ () => {
                setPassword("");
                onCancel();
            }}
        >
            <div>
                <h3 className='dialog-text'>{t("warning.changing password", {name: userName})}</h3>
                <p className='dialog-text'>{t("warning.are you sure")}</p>
                <input
                    type="password"
                    id="confirm-password-change-password"
                    autoComplete="current-password"
                    value={password}
                    placeholder={t("tools.admin password")}
                    onChange={e => setPassword(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
            </div>
        </ConfirmDialog>
    )
}

export default ConfirmPasswordChangeDialog;
