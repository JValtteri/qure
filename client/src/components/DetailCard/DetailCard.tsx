import './DetailCard.css';

import { useCallback, useEffect, useRef, useState } from "react";
import { Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import {
    deleteEvent,
    fetchEvent,
    listReservations,
    staffCancel,
    staffSignup,
    type EventResponse,
    type ReservationResponse,
    type Timeslot,
} from "../../api/api";
import { requestErrorText, serverErrorText } from '../../api/serverError';
import { countSlots, freeCountClass, posixToDateAndTime, staffCountClass } from '../../utils/utils';
import { useTranslation } from '../../context/useTranslation';
import {
    closeEvent,
    requestRefresh,
    setView,
    type AppView,
} from '../../state/appState';

import Frame from "../common/Frame/Frame";
import ReservationForm from '../ReservationForm/ReservationForm';
import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';
import MarkdownRenderer from '../MarkdownRenderer/MarkdownRenderer';



interface Props {
    show: Signal<AppView>;
    user: Signal<{username: string, loggedIn: boolean, role: string}>;
    requestedUpdate: Signal<boolean>;
}

function DetailCard( {show, user, requestedUpdate}: Props ) {
    useSignals();
    const { t } = useTranslation();
    const [eventDetails, setEventDetails]         = useState({} as EventResponse)
    const [showDeleteDialog, setShowDeleteDialog] = useState(false);
    const [showReservationDialog, setShowReservationDialog] = useState(false);
    const [staffPending, setStaffPending] = useState(false);
    // The error is kept with its event so it is not shown on another event.
    const [staffError, setStaffError] = useState({eventID: "", message: ""});
    const detailsGeneration = useRef(0);
    // The user's own reservations in this event and the seats they hold in all
    // events, kept with the event and identity they were loaded for.
    const [ownReservations, setOwnReservations] = useState({key: "", reservations: [] as ReservationResponse[], heldSeats: 0});
    const reservationsGeneration = useRef(0);

    const eventID = show.value.eventID;
    const refreshToken = requestedUpdate.value;

    const openReservationDialog = () => {
        setShowReservationDialog(true);
    };

    const closeReservationDialog = () => {
        setShowReservationDialog(false);
    };

    const loadDetails = useCallback(() => {
        if (eventID === "none") {
            return;
        }
        const request = ++detailsGeneration.current;
        return fetchEvent(eventID)
            .then(details => {
                if (request === detailsGeneration.current) {
                    setEventDetails(details);
                }
            })
            .catch((error: unknown) => {
                const message = error instanceof Error ? error.message : String(error);
                console.warn(message);
            });
    }, [eventID]);

    useEffect(() => {
        void loadDetails();
    }, [loadDetails, refreshToken]);

    const loggedIn = user.value.loggedIn;
    const username = user.value.username;
    const reservationsKey = `${eventID}:${loggedIn}:${username}`;

    useEffect(() => {
        const request = ++reservationsGeneration.current;
        if (eventID === "none" || !loggedIn) {
            return;
        }
        listReservations()
            .then(list => {
                if (request === reservationsGeneration.current) {
                    const forEvent = list.filter(item => String(item.EventID) === eventID);
                    const heldSeats = list.reduce((sum, item) => sum + item.Size, 0);
                    setOwnReservations({key: reservationsKey, reservations: forEvent, heldSeats});
                }
            })
            .catch((error: unknown) => {
                const message = error instanceof Error ? error.message : String(error);
                console.warn(message);
            });
    }, [eventID, loggedIn, username, reservationsKey, refreshToken]);

    const loaded = loggedIn && ownReservations.key === reservationsKey;
    const eventReservations = loaded ? ownReservations.reservations : [];
    const heldSeats = loaded ? ownReservations.heldSeats : 0;
    const modifying = eventReservations.length > 0;

    const handleClose = () => closeEvent();

    const handleDeleteEvent = async () => {
        try {
            await deleteEvent(eventID);
            handleClose();
            requestRefresh();
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : String(error);
            console.warn(message);
        }
    };

    const role = user.value.role;
    const canStaff = role === "admin" || role === "staff";
    const staffSignedUp = eventDetails.StaffSignedUp === true;

    const toggleStaffSignup = async () => {
        const requestEventID = eventID;
        setStaffPending(true);
        setStaffError({eventID: "", message: ""});
        try {
            const response = staffSignedUp
                ? await staffCancel(requestEventID)
                : await staffSignup(requestEventID);
            if (!response.Success) {
                setStaffError({eventID: requestEventID, message: serverErrorText(t, response)});
            }
        } catch (error: unknown) {
            setStaffError({eventID: requestEventID, message: requestErrorText(t, error)});
        } finally {
            setStaffPending(false);
        }
        await loadDetails();
    };

    let totalSlots = 0;
    let totalReservedSlots = 0;
    let timeslots = new Map<number, Timeslot>();
    try {
        timeslots = new Map(Object.entries(eventDetails.Timeslots).map(([k, v]) => [Number(k), v]));
        const slots = countSlots(timeslots);
        totalSlots = slots.totalSlots;
        totalReservedSlots = slots.totalReservedSlots;
    } catch {
        // Ignore errors
    }

    return (
        <Frame
            className={ eventDetails.Draft ? "details yellow" : "details" }
            hidden={ show.value.eventID === "none" || show.value.view in ["editor", "inspect"]}
        >
            <div className={"header-container"}>
                <h3>{ `${eventDetails.Name} ${eventDetails.Draft ? `- (${t("event.draft")})` : ""} ` }</h3>
                <button onClick={ handleClose }>{t("common.close")}</button>
                <div className="detail-time">
                    <div>
                        {t("event.start-label")}:
                    </div>
                    <div>
                        { posixToDateAndTime(eventDetails.DtStart) }
                    </div>
                    <div>
                        {t("event.end-label")}:
                    </div>
                    <div>
                        { posixToDateAndTime(eventDetails.DtEnd) }
                    </div>
                </div>
            </div>
            <div id="detail-description">
                <MarkdownRenderer content={eventDetails.LongDescription} />
            </div>
            <hr />
            <div className="detail-footer">
                <button className='selected' onClick={ openReservationDialog } >
                    {modifying ? t("event.modify reservation") : t("event.reserve")}
                </button>
                <div className="footer-text">
                    {t("event.free")}:
                </div>
                <div className={`footer-text ${freeCountClass(totalSlots, totalSlots - totalReservedSlots) ?? ""}`}>
                    { totalSlots - totalReservedSlots } / { totalSlots }
                </div>
            </div>
            <div className={`detail-footer`} hidden={!canStaff}>
                <button
                    className={staffSignedUp ? "red-button" : undefined}
                    onClick={ () => void toggleStaffSignup() }
                    disabled={staffPending}
                >
                    {staffSignedUp ? t("event.cancel-signup") : t("event.signup")}
                </button>
                <div className="footer-text">
                    {t("event.staff")}:
                </div>
                <div className={`footer-text ${staffCountClass(eventDetails.Staff) ?? ""}`}>
                    { eventDetails.Staff } / { eventDetails.StaffSlots }
                </div>
            </div>
            { canStaff && staffError.message !== "" && staffError.eventID === eventID &&
                <div className="staff-error" role="alert">{staffError.message}</div>
            }
            <hr hidden={user.value.role != "admin"} />
            <div className="buttons" hidden={user.value.role != "admin"}>
                <button onClick={ () => setView("editor") }>{t("event.edit event")}</button>
                <button onClick={ () => setShowDeleteDialog(true) } className="red-button" >{t("event.delete event")}</button>
            </div>
            <br></br>
            <ReservationForm
                showDialog={showReservationDialog}
                eventID={eventID}
                timeslots={timeslots}
                reservations={eventReservations}
                heldSeats={heldSeats}
                user={user}
                onClose={closeReservationDialog}
            />

            <ConfirmDialog
                    hidden={!showDeleteDialog}
                    className='error'
                    confirmBtnName={t("event.confirm delete event")}
                    confirmBtnClass='red-button'
                    onConfirm={ handleDeleteEvent }
                    onCancel={ ()=>setShowDeleteDialog(false) }
                >
                    <div>
                        <h2 className='dialog-text'>{t("warning.deleting event")}: <i>"{eventDetails.Name}"</i></h2>
                        {eventID}
                        <p className='dialog-text'>{t("warning.confirm-delete-event")}</p>
                        <p className='dialog-text'><b>{t("warning.no-takebacks")}</b></p>
                    </div>
                </ConfirmDialog>

        </Frame>
    )
}

export default DetailCard;
