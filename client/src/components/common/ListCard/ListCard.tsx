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
}

function ListCard({startTime, desc, title, slots, occupied, countLabel, countClassName, onClick, selected, className}: Props) {
    const baseClasses = selected ? "list-card selected" : "list-card";
    const additionalClasses = className==undefined ? "" : className;
    return(
        <Frame reactive={true} className={`${ baseClasses } ${ additionalClasses }`} onClick={onClick}>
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
