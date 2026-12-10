import { useState, type ReactNode } from 'react';

import { useTranslation } from '../../context/useTranslation';
import { MAX_PASSWORD_LENGTH } from '../../api/inputLimits';
import { clearValidationFields, markFields } from '../../api/fieldErrors';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';
import { newPasswordFieldIds } from './fieldIds';


interface Props {
    hidden: boolean;
    /** Prefixes the input ids, so the caller can mark them on a server error. */
    idPrefix: string;
    title: string;
    /** Extra content shown between the title and the password inputs. */
    children?: ReactNode;
    cancelBtnName?: string;
    onApply: (newPassword: string)=>void;
    onCancel: ()=>void;
}

/**
 * Asks for a new password twice. An empty or mismatched pair is marked and
 * not handed on; applying hands the password to `onApply`, which does the
 * sending (or further confirmation).
 */
function NewPasswordDialog({hidden, idPrefix, title, children, cancelBtnName, onApply, onCancel}: Props) {
    const { t } = useTranslation();
    const [newPassword, setNewPassword] = useState("");
    const [newPassword2, setNewPassword2] = useState("");
    const [firstId, secondId] = newPasswordFieldIds(idPrefix);

    // Keep hidden dialogs out of the DOM so field marking only targets a
    // visible input.
    if (hidden) {
        return null;
    }

    const reset = () => {
        setNewPassword("");
        setNewPassword2("");
    };

    const handleApply = () => {
        if (newPassword === "" || newPassword !== newPassword2) {
            markFields([firstId, secondId]);
            return;
        }
        clearValidationFields([firstId, secondId]);
        reset();
        onApply(newPassword);
    };

    return(
       <ConfirmDialog
            hidden={hidden}
            confirmBtnClass='selected'
            confirmBtnName={t("common.apply")}
            cancelBtnName={cancelBtnName}
            onConfirm={handleApply}
            onCancel={ () => {
                reset();
                onCancel();
            }}
        >
            <div className='grid'>
                <h3 className='dialog-text'>{title}</h3>
                {children}
                <label htmlFor={firstId}>{t("user.new-password")}:</label>
                <input
                    type="password"
                    id={firstId}
                    autoComplete="new-password"
                    value={newPassword}
                    onChange={e => setNewPassword(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
                <label htmlFor={secondId}>{t("user.confirm-password")}:</label>
                <input
                    type="password"
                    id={secondId}
                    autoComplete="new-password"
                    value={newPassword2}
                    onChange={e => setNewPassword2(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
            </div>
        </ConfirmDialog>
    )
}

export default NewPasswordDialog;
