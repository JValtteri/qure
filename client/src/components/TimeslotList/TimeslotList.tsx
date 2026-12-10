import './TimeslotList.css';

import { type ReactNode } from 'react';
import { type Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import ListCard from '../common/ListCard/ListCard';

import type { Timeslot } from "../../api/api";
import { freeCountClass, posixToDateAndTime, posixToTime } from '../../utils/utils';
import { useTranslation } from '../../context/useTranslation';

interface Props {
    timeslots:     Map<number, Timeslot>;
    selectedSlot:  Signal<number>;
}

function TimeslotList({timeslots, selectedSlot}: Props) {
    useSignals();
    const { t } = useTranslation();
    const children = makeChildren(timeslots, selectedSlot, t("event.free"));
    return (
        <div>
            {timeslots.size === 0 && <p>{t("tools.no-matches")}</p>}
            {children}
        </div>
    )
}

export default TimeslotList;


function makeChildren(timeslots: Map<number, Timeslot>, selectedSlot: Signal<number>, freeLabel: string): ReactNode[] {
    const children: ReactNode[] = [];
    for (const [time, timeslot] of timeslots) {
        children.push(makeListElement(timeslot, time.valueOf(), selectedSlot, freeLabel));
    }
    return children;
}

function makeListElement(
    timeslot:       Timeslot,
    index:          number,
    selectedSlot:   Signal<number>,
    freeLabel:      string,
) {
    try {
        return makeCard(index, timeslot.Size, timeslot.Size - timeslot.Reserved, selectedSlot, freeLabel);
    } catch {
        return makeCard(index, -1, -1, selectedSlot, freeLabel);
    }
};

const makeCard = (time: number, slots: number, free: number, selectedSlot: Signal<number>, freeLabel: string) => (
    <ListCard
        title={posixToTime(time)}
        startTime={""}
        desc={posixToDateAndTime(time)}
        slots={slots}
        occupied={free}
        countLabel={`${freeLabel}:`}
        countClassName={freeCountClass(slots, free)}
        key={time}
        onClick={ () => {
            selectedSlot.value = time;
        } }
        selected={ selectedSlot.value == time }
        className="timeslot-list-card"
    />
)
