import './ConfirmDialog.css'

import type { ReactNode } from "react";

import { useTranslation } from '../../../context/useTranslation';
import Dialog from "../Dialog/Dialog";


interface Props {
    hidden:             boolean,
    className?:         string,
    children:           ReactNode,
    onCancel:           ()=>void,
    onConfirm:          ()=>void,
    confirmBtnName?:    string,
    confirmBtnClass?:   string,
    cancelBtnName?:     string
}

function ConfirmDialog({hidden, className, children, onCancel, onConfirm, confirmBtnName, confirmBtnClass, cancelBtnName}: Props) {
    const {t} = useTranslation()
    return (
        <Dialog hidden={hidden} className={className} onEscape={onCancel}>
            {children}
            <div className='grid confirm-buttons'>
                <button className={confirmBtnClass} onClick={ onConfirm }>{confirmBtnName ? confirmBtnName : t("common.confirm") }</button>
                <button onClick={ onCancel }>{cancelBtnName ? cancelBtnName : t("common.cancel")}</button>
            </div>
        </Dialog>
    )
}

export default ConfirmDialog;
