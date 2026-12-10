import { useState } from 'react';

import { useTranslation } from '../../context/useTranslation';
import { MAX_PASSWORD_LENGTH } from '../../api/inputLimits';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';


interface Props {
    hidden: boolean;
    onConfirmDelete: (password: string)=>void;
    onCancel: ()=>void;
    userName: string;
}


function ConfirmDeleteDialog({hidden, onConfirmDelete, onCancel, userName}: Props) {
    userName = userName ? userName : ""
    const {t} = useTranslation();
    const [password, setPassword] = useState("");

    // Keep hidden dialogs out of the DOM so their input cannot be confused with
    // another visible ConfirmDeleteDialog's input (both share the same id).
    if (hidden) {
        return null;
    }

    return(
       <ConfirmDialog
            hidden={hidden}
            className='error'
            confirmBtnName={t("user.confirm delete account")}
            confirmBtnClass='red-button'
            onConfirm={ () => {
                setPassword("");
                onConfirmDelete(password);
            } }
            onCancel={ () => {
                setPassword("");
                onCancel() ;
            }}
        >
            <div>
                <h2 className='dialog-text'>
                    {t("warning.confirm-delete-account", {name: userName.split('@')[0].toUpperCase()})}
                </h2>
                <p className='dialog-text'>{t("warning.confirm-delete-account", {name: userName})}</p>
                <p className='dialog-text'><b>{t("warning.no-takebacks")}</b></p>
                <input
                    type="password"
                    id="confirm-delete-password"
                    value={password}
                    placeholder={t("common.password")}
                    onChange={e => setPassword(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
            </div>
        </ConfirmDialog>
    )
}

export default ConfirmDeleteDialog;
