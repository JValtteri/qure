import "./Inspector.css"

import { useCallback, useEffect, useRef, useState } from "react";
import { Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import { listEventReservations, type ReservationResponse } from '../../api/api';
import { useTranslation } from "../../context/useTranslation";

import Frame from "../common/Frame/Frame";
import GenericTable from "../common/GenericTable/GenericTable";


interface Props {
    show: Signal<{eventID: string, view: string}>;
    className?: string;
    hidden: boolean;
}

function Inspector({show, className, hidden}: Props) {
    useSignals();
    const {t} = useTranslation();

    const [reservations, setReservations] = useState(new Array<ReservationResponse>());
    const reservationsGeneration = useRef(0);
    const eventID = show.value.eventID;
    const view = show.value.view;

    const updateReservationsHandler = useCallback(() => {
        if (eventID === "none") {
            return Promise.resolve();
        }
        const request = ++reservationsGeneration.current;
        return listEventReservations(eventID)
            .then(value => {
                if (request === reservationsGeneration.current) {
                    // The server encodes an empty reservation list as null.
                    setReservations(value ?? []);
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, [eventID]);

    useEffect(() => {
        if (view === "inspect") {
            void updateReservationsHandler();
        }
    }, [view, updateReservationsHandler]);

    return (
        <Frame hidden={hidden} className={className}>
            <div className="table-container">
                <h2>{ reservations.length > 0 ? reservations[0]?.Event.Name : ""}</h2>
                <GenericTable
                    data={filterDuplicate(reservations)}
                    rowKey={'Id'}
                    columns={["Id", "Timeslot", "Size"]}
                    onRowClick={ ()=>{} }
                    filterable={true}
                    sortable={true}
                    defaultSortColumn={'Timeslot'}
                    interpretBigNumbersAs='time'
                />
                <p className="noMatches noTopPad">
                    {show.value.eventID == "none" && t("tools.select-event")}
                </p>
            </div>
        </Frame>
    )
}


function filterDuplicate(data: ReservationResponse[]) {
    const seenIds = new Set<number | string>();
    const uniqueData = data.filter((row) => {   // Filter duplicate rows
        if (seenIds.has(row.Id)) {
            return false;
        }
        seenIds.add(row.Id);
        return true;
    });
    return uniqueData;
}

/*
// Snippet of the old code. This is how the highlighting was done:
function populateLines(data: ReservationResponse[]): ReactNode {
    const firstTimeslot = data.at(0)?.Timeslot;
    const uniqueData = filterDuplicate(data);
    return uniqueData.map((row) => (
        <tr key={row.Id} className={row.Timeslot == firstTimeslot ? "first-in-queue" : ""}>
            <td>#{row.Id}</td>
            <td>{posixToTime(row.Timeslot)}</td>
            <td>{row.Size}</td>
        </tr>
    ));
}
*/

export default Inspector
