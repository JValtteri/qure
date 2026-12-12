import type { MouseEventHandler, ReactNode } from 'react';
import './Frame.css';

interface Props {
    children?: ReactNode;
    className?: string;
    reactive?: boolean;
    onClick?: MouseEventHandler;
    hidden?: boolean;
    disabled?: boolean;
}

function Frame( {children, reactive, className, onClick, hidden, disabled}: Props) {
    const frameType = reactive ? "reactive" : "frame";
    const additionalClasses = className==undefined ? "" : className;
    return (
        <div className={`${frameType} ${additionalClasses}`} onClick={onClick ?? onClick} hidden={hidden} aria-disabled={disabled || undefined}>
            {children}
        </div>
    )
}

export default Frame
