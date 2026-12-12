import type { ReactNode } from "react";
import { useSignals } from "@preact/signals-react/runtime";
import { useTranslation } from "../../context/useTranslation";
import Dialog from "../common/Dialog/Dialog";
import "./Popup.css"


interface Props {
    children?: ReactNode;
    className?: string;
    show: boolean;
    onHide: ()=>void;
}

function Popup({children, className, show, onHide}: Props) {
    useSignals();
    const {t} = useTranslation();
    return (
        <Dialog hidden={!show} className={className} onEscape={onHide}>
            <div className="main-text">
                {children}
            </div>
            <div className="buttons-center">
                <button id="ok" onClick={ () => onHide() }>{t("common.ok")}</button>
            </div>
        </Dialog>
    )
}

export default Popup
