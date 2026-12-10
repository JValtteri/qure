import "./Inspector.css"

import { useCallback, useEffect, useRef, useState } from "react";
import { Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import {
    adminAmendReservation,
    adminCancelReservation,
    adminRevealReservationEmail,
    listEventReservations,
    type ReservationResponse,
} from '../../api/api';
import { useTranslation } from "../../context/useTranslation";
import { requestRefresh, user } from "../../state/appState";
import { MAX_PARTY_SIZE, MIN_PARTY_SIZE } from '../../api/inputLimits';
import { clearValidationFields, handleRequestError, markFields, requestErrorMessage } from '../../api/fieldErrors';
import { requestErrorText, serverErrorText } from '../../api/serverError';

import Frame from "../common/Frame/Frame";
import GenericTable from "../common/GenericTable/GenericTable";
import ReservationCard from "../ReservationCard/ReservationCard";
import Popup from "../Popup/Popup";

const SIZE_INPUT_ID = "admin-reservation-size";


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
    const isAdmin = user.value.role === "admin";

    const [selected, setSelected] = useState<ReservationResponse | null>(null);
    const [popupMessage, setPopupMessage] = useState("");
    const [showPopup, setShowPopup] = useState(false);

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

    const showMessage = (message: string) => {
        setPopupMessage(message);
        setShowPopup(true);
    };

    const amendHandler = async (reservationID: string, _email: string, size: number) => {
        clearValidationFields([SIZE_INPUT_ID]);
        if (size < MIN_PARTY_SIZE || size > MAX_PARTY_SIZE) {
            markFields([SIZE_INPUT_ID]);
            showMessage(t("error.invalid size", { min: String(MIN_PARTY_SIZE), max: String(MAX_PARTY_SIZE) }));
            return;
        }
        try {
            const reservation = await adminAmendReservation(reservationID, size);
            if (reservation.Error != "") {
                showMessage(serverErrorText(t, reservation));
            } else {
                showMessage(t("notification.success"));
                requestRefresh();
                await updateReservationsHandler();
            }
            setSelected(null);
        } catch (error: unknown) {
            handleRequestError(error, { Size: SIZE_INPUT_ID }, () => showMessage(requestErrorText(t, error)));
        }
    };

    const cancelHandler = async (reservationID: string) => {
        try {
            const reservation = await adminCancelReservation(reservationID);
            if (reservation.Error != "") {
                showMessage(serverErrorText(t, reservation));
            } else {
                setReservations(current => current.filter(item => item.Id != reservationID));
                showMessage(t("notification.success"));
                requestRefresh();
                await updateReservationsHandler();
            }
            setSelected(null);
        } catch (error: unknown) {
            console.warn(requestErrorMessage(error));
            showMessage(requestErrorText(t, error));
        }
    };

    const revealEmailHandler = async (reservationID: string): Promise<string | null> => {
        try {
            const resp = await adminRevealReservationEmail(reservationID);
            if (resp.Error != "") {
                showMessage(serverErrorText(t, resp));
                return null;
            }
            return resp.Email;
        } catch (error: unknown) {
            console.warn(requestErrorMessage(error));
            showMessage(requestErrorText(t, error));
            return null;
        }
    };

    return (
        <Frame hidden={hidden} className={className}>
            <div className="table-container">
                <h2>{ reservations.length > 0 ? reservations[0]?.Event.Name : ""}</h2>
                <GenericTable
                    data={filterDuplicate(reservations)}
                    rowKey={'Id'}
                    columns={["Id", "Timeslot", "Size"]}
                    onRowClick={ row => { if (isAdmin) setSelected(row); } }
                    filterable={true}
                    sortable={true}
                    defaultSortColumn={'Timeslot'}
                    interpretBigNumbersAs='time'
                />
                <p className="noMatches noTopPad">
                    {show.value.eventID == "none" && t("tools.select-event")}
                </p>
            </div>
            {isAdmin && <>
                <ReservationCard
                    reservation={selected ?? ({} as ReservationResponse)}
                    email=""
                    show={selected !== null}
                    sizeInputId={SIZE_INPUT_ID}
                    onHide={ () => setSelected(null) }
                    onEdit={ (id, email, size) => void amendHandler(id, email, size) }
                    onCancel={ id => void cancelHandler(id) }
                    onRevealEmail={ revealEmailHandler }
                />
                <Popup show={showPopup} onHide={ () => setShowPopup(false) }>{popupMessage}</Popup>
            </>}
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
