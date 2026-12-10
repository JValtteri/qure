import './EventList.css';

import type { ReactNode } from 'react';
import { Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import Frame from '../common/Frame/Frame';
import ListCard from '../common/ListCard/ListCard';
import AddCard from '../AddCard/AddCard';

import type { EventResponse } from '../../api/api';
import { countSlots, posixToDateAndTime } from '../../utils/utils';
import { useTranslation } from '../../context/useTranslation';
import { selectEvent, type AppView } from '../../state/appState';


interface Props {
    items: EventResponse[];
    show: Signal<AppView>;
    user: Signal<{username: string, loggedIn: boolean, role: string}>;
    update: ()=>Promise<void>
}

function EventList({items, show, user, update}: Props) {
    useSignals();
    const { t } = useTranslation();

    const sortedItems = [...items].sort( (a, b) => a.DtStart - b.DtStart );
    const children: ReactNode[] = (
        sortedItems.map( (item: EventResponse) => {
            return makeListElement(item, show, update, t("event.free"));
        })
    );
    return (
        <Frame reactive={false} className='list-body'>
            {sortedItems.length === 0 && <p>{t("tools.no-matches")}</p>}
            {children}
            <AddCard
                onClick={ () => selectEvent("none", "editor") }
                hidden={user.value.role != "admin"} />
        </Frame>
    )
}

export default EventList;


function makeListElement(
    item: EventResponse,
    show: Signal<AppView>,
    update: ()=>Promise<void>,
    freeLabel: string
) {
    const timeslots = new Map(Object.entries(item.Timeslots).map(([k, v]) => [Number(k), v]));
    try {
        const { totalSlots, totalReservedSlots } = countSlots(timeslots);
        return makeCard(item, totalSlots, totalSlots - totalReservedSlots, show, update, freeLabel);
    } catch {
        return makeCard(item, -1, -1, show, update, freeLabel);
    }
};

const makeCard = (
    event: EventResponse,
    slots: number,
    free: number,
    show: Signal<AppView>,
    update: ()=>Promise<void>,
    freeLabel: string
) => (
    <ListCard
        title={event.Name}
        startTime={posixToDateAndTime(event.DtStart)}
        desc={event.ShortDescription}
        slots={slots}
        occupied={free}
        countLabel={`${freeLabel}:`}
        countClassName={freeCountClass(slots, free)}
        key={event.ID}
        onClick={ () => {
            selectEvent(String(event.ID), show.value.view == "inspect" ? "inspect" : "");
            void update();
        } }
        selected={ show.value.eventID == String(event.ID) }
        className={ event.Draft ? "event-list-card yellow" : "event-list-card" }
    />
)

function freeCountClass(slots: number, free: number): string | undefined {
    if (slots <= 0) return undefined;
    if (free <= 0) return "free-count-none";
    if (free * 2 > slots) return "free-count-plenty";
    return undefined;
}
