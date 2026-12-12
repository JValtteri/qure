import './ListCard.css';

import Frame from "../Frame/Frame";


interface Props {
    startTime?: string;
    desc?: string;
    title: string;
    slots: number;
    occupied: number;
    countLabel?: string;
    countClassName?: string;
    onClick: ()=>void;
    selected: boolean;
    className?: string;
    disabled?: boolean;
}

function ListCard({startTime, desc, title, slots, occupied, countLabel, countClassName, onClick, selected, className, disabled}: Props) {
    const baseClasses = selected ? "list-card selected" : "list-card";
    const additionalClasses = className==undefined ? "" : className;
    return(
        <Frame
            reactive={!disabled}
            className={`${ baseClasses } ${ additionalClasses }`}
            onClick={disabled ? undefined : onClick}
            disabled={disabled}
        >
            <div className="list-card-title">{title}</div>
            <div className="list-card-meta list-card-right">{startTime ?? ""}</div>
            <div className="list-card-meta">{desc}</div>
            <div className="list-card-meta list-card-right">
                {countLabel && `${countLabel} `}
                <span className={countClassName}>{`${occupied}/${slots}`}</span>
            </div>
        </Frame>
    )
}

export default ListCard;
