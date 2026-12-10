import { useState } from 'react';

import { useTranslation } from '../../context/useTranslation';
import { MAX_PASSWORD_LENGTH } from '../../api/inputLimits';

import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';


interface Props {
    hidden: boolean;
    onConfirm: (password: string)=>void;
    onCancel: ()=>void;
    userName: string;
    role: string;
}


function ConfirmRoleDialog({hidden, onConfirm, onCancel, userName, role}: Props) {
    const { t } = useTranslation();
    userName = userName ? userName : ""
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
                onCancel() ;
            }}
        >
            <div>
                <h3 className='dialog-text'>
                    {t("warning.changeing role", {name: userName, role: role})}
                </h3>
                <p className='dialog-text'>{t("warning.are you sure")}</p>
                <input
                    type="password"
                    id="confirm-role-password"
                    value={password}
                    placeholder={t("common.password")}
                    onChange={e => setPassword(e.target.value)}
                    maxLength={MAX_PASSWORD_LENGTH}
                />
            </div>
        </ConfirmDialog>
    )
}

export default ConfirmRoleDialog;
