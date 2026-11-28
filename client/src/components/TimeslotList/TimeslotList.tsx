import './TimeslotList.css';

import { type ReactNode } from 'react';
import { type Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import ListCard from '../common/ListCard/ListCard';

import type { Timeslot } from "../../api/api";
import { posixToDateAndTime, posixToTime } from '../../utils/utils';
import { useTranslation } from '../../context/TranslationContext';

interface Props {
    timeslots:     Map<number, Timeslot>;
    selectedSlot:  Signal<number>;
    requestUpdate: Signal<boolean>;
}

function TimeslotList({timeslots, selectedSlot, requestUpdate}: Props) {
    useSignals();
    const { t } = useTranslation();
    const children = makeChildren(timeslots, selectedSlot, requestUpdate);
    return (
        <div>
            {timeslots.size === 0 && <p>{t("tools.no-matches")}</p>}
            {children}
        </div>
    )
}

export default TimeslotList;


function makeChildren(timeslots: Map<number, Timeslot>, selectedSlot: Signal<number>, requestUpdate: Signal<boolean>): ReactNode[] {
    const children: ReactNode[] = [];
    for (const [time, timeslot] of timeslots) {
        children.push(makeListElement(timeslot, time.valueOf(), selectedSlot, requestUpdate));
    }
    return children;
}

function makeListElement(
    timeslot:       Timeslot,
    index:          number,
    selectedSlot:   Signal<number>,
    requestUpdate:  Signal<boolean>
) {
    try {
        return makeCard(index, timeslot.Size, timeslot.Reserved, selectedSlot, requestUpdate);
    } catch {
        return makeCard(index, -1, -1, selectedSlot, requestUpdate);
    }
};

const makeCard = (time: number, slots: number, reserved: number, selectedSlot: Signal<number>, requestUpdate: Signal<boolean>) => (
    <ListCard
        title={posixToTime(time)}
        startTime={""}
        desc={posixToDateAndTime(time)}
        slots={slots}
        occupied={reserved}
        key={time}
        onClick={ () => {
            selectedSlot.value = time;
            requestUpdate.value = !requestUpdate.value;
        } }
        selected={ selectedSlot.value == time }
        className="timeslot-list-card"
    />
)
