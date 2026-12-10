import { useState } from 'react';

import { useTranslation } from '../../context/useTranslation';
import { MAX_PASSWORD_LENGTH } from '../../api/inputLimits';
import { clearValidationFields, markFields } from '../../api/fieldErrors';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';


const passwordFields = ["admin-new-password", "admin-new-password2"];

interface Props {
    hidden: boolean;
    onApply: (newPassword: string)=>void;
    onCancel: ()=>void;
    userName: string;
}

/**
 * Asks an admin for a user's new password twice. Applying hands the password
 * on for the admin's confirmation; nothing is sent from here.
 */
function AdminPasswordDialog({hidden, onApply, onCancel, userName}: Props) {
    const { t } = useTranslation();
    const [newPassword, setNewPassword] = useState("");
    const [newPassword2, setNewPassword2] = useState("");

    if (hidden) {
        return null;
    }

    const reset = () => {
        setNewPassword("");
        setNewPassword2("");
    };

    const handleApply = () => {
        if (newPassword === "" || newPassword !== newPassword2) {
            markFields(passwordFields);
            return;
        }
        clearValidationFields(passwordFields);
        reset();
        onApply(newPassword);
    };

    return(
       <ConfirmDialog
            hidden={hidden}
            confirmBtnClass='selected'
            confirmBtnName={t("common.apply")}
            onConfirm={handleApply}
            onCancel={ () => {
                reset();
                onCancel();
            }}
        >
            <div className='grid'>
                <h3 className='dialog-text'>{t("user.change password for", {name: userName})}</h3>
                <label htmlFor="admin-new-password">{t("user.new-password")}:</label>
                <input
                    type="password"
                    id="admin-new-password"
                    autoComplete="new-password"
                    value={newPassword}
                    onChange={e => setNewPassword(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
                <label htmlFor="admin-new-password2">{t("user.confirm-password")}:</label>
                <input
                    type="password"
                    id="admin-new-password2"
                    autoComplete="new-password"
                    value={newPassword2}
                    onChange={e => setNewPassword2(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
            </div>
        </ConfirmDialog>
    )
}

export default AdminPasswordDialog;
