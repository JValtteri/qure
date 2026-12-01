import './EventList.css';

import type { ReactNode } from 'react';
import { Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import Frame from '../common/Frame/Frame';
import ListCard from '../common/ListCard/ListCard';
import AddCard from '../AddCard/AddCard';

import type { EventResponse } from '../../api/api';
import { countSlots, posixToDateAndTime } from '../../utils/utils';
import { useTranslation } from '../../context/TranslationContext';


interface Props {
    items: EventResponse[];
    show: Signal<{eventID: string, view: string}>;
    user: Signal<{username: string, loggedIn: boolean, role: string}>;
    update: ()=>Promise<void>
}

function EventList({items, show, user, update}: Props) {
    useSignals();
    const { t } = useTranslation();

    const sortedItems = [...items].sort( (a, b) => a.DtStart - b.DtStart );
    const children: ReactNode[] = (
        sortedItems.map( (item: EventResponse) => {
            return makeListElement(item, show, update);
        })
    );
    return (
        <Frame reactive={false} className='list-body'>
            {sortedItems.length === 0 && <p>{t("tools.no-matches")}</p>}
            {children}
            <AddCard
                onClick={ () => {
                    // eslint-disable-next-line react-hooks/immutability -- preact signal
                    show.value = showEditor();
                } }
                hidden={user.value.role != "admin"} />
        </Frame>
    )
}

export default EventList;


const showEditor = () => ({eventID: "none", view: "editor"});

function makeListElement(
    item: EventResponse,
    show: Signal<{eventID: string, view: string}>,
    update: ()=>Promise<void>
) {
    const timeslots = new Map(Object.entries(item.Timeslots).map(([k, v]) => [Number(k), v]));
    try {
        const { totalSlots, totalReservedSlots } = countSlots(timeslots);
        return makeCard(item, totalSlots, totalReservedSlots, show, update);
    } catch {
        return makeCard(item, -1, -1, show, update);
    }
};

const makeCard = (event: EventResponse, slots: number, reserved: number, show: Signal, update: ()=>Promise<void> ) => (
    <ListCard
        title={event.Name}
        startTime={posixToDateAndTime(event.DtStart)}
        desc={event.ShortDescription}
        slots={slots}
        occupied={reserved}
        key={event.ID}
        onClick={ () => {
            show.value = showIndex(event.ID, show)
            update();
        } }
        selected={ show.value.eventID == event.ID }
        className={ event.Draft ? "event-list-card yellow" : "event-list-card" }
    />
)

const showIndex = (id: number, show: Signal) => ({eventID: id, view: show.value.view == "inspect" ? "inspect" : ""});
