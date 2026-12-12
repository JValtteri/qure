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
    // Timeslots that hold one of the user's own reservations.
    ownSlots?:     ReadonlySet<number>;
    onSelect?:     (time: number) => void;
}

interface CardOptions {
    selectedSlot:  Signal<number>;
    freeLabel:     string;
    closedLabel:   string;
    ownLabel:      string;
    ownSlots:      ReadonlySet<number>;
    onSelect?:     (time: number) => void;
}

const NO_SLOTS: ReadonlySet<number> = new Set();

function TimeslotList({timeslots, selectedSlot, ownSlots = NO_SLOTS, onSelect}: Props) {
    useSignals();
    const { t } = useTranslation();
    const children = makeChildren(timeslots, {
        selectedSlot,
        freeLabel: t("event.free"),
        closedLabel: t("event.closed"),
        ownLabel: t("event.your reservation"),
        ownSlots,
        onSelect,
    });
    return (
        <div>
            {timeslots.size === 0 && <p>{t("tools.no-matches")}</p>}
            {children}
        </div>
    )
}

export default TimeslotList;


function makeChildren(timeslots: Map<number, Timeslot>, options: CardOptions): ReactNode[] {
    const children: ReactNode[] = [];
    for (const [time, timeslot] of timeslots) {
        children.push(makeListElement(timeslot, time.valueOf(), options));
    }
    return children;
}

function makeListElement(timeslot: Timeslot, index: number, options: CardOptions) {
    try {
        // A slot lowered below its bookings keeps them but has no free places.
        const free = Math.max(0, timeslot.Size - timeslot.Reserved);
        return makeCard(index, timeslot.Size, free, options);
    } catch {
        return makeCard(index, -1, -1, options);
    }
};

/**
 * A timeslot with 0 seats is closed: it is shown greyed out and cannot be
 * selected. A closed slot that holds the user's own reservation stays
 * selectable, so that reservation can still be reduced or cancelled.
 */
const makeCard = (time: number, slots: number, free: number, options: CardOptions) => {
    const own = options.ownSlots.has(time);
    const closed = slots === 0;
    const disabled = closed && !own;
    const classes = ["timeslot-list-card"];
    if (own) classes.push("own-reservation");
    if (disabled) classes.push("timeslot-closed");
    return (
        <ListCard
            title={posixToTime(time)}
            startTime={own ? options.ownLabel : closed ? options.closedLabel : ""}
            desc={posixToDateAndTime(time)}
            slots={slots}
            occupied={free}
            countLabel={`${options.freeLabel}:`}
            countClassName={freeCountClass(slots, free)}
            key={time}
            onClick={ () => {
                options.selectedSlot.value = time;
                options.onSelect?.(time);
            } }
            selected={ !disabled && options.selectedSlot.value == time }
            disabled={disabled}
            className={classes.join(" ")}
        />
    );
};
