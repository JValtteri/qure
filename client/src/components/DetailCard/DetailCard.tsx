import './DetailCard.css';

import { useCallback, useEffect, useRef, useState } from "react";
import { Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import { deleteEvent, fetchEvent, type EventResponse, type Timeslot } from "../../api/api";
import { countSlots, freeCountClass, posixToDateAndTime } from '../../utils/utils';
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
    const detailsGeneration = useRef(0);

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
                <button className='selected' onClick={ openReservationDialog } >{t("event.reserve")}</button>
                <div className="footer-text">
                    {t("event.free")}:
                </div>
                <div className={`footer-text ${freeCountClass(totalSlots, totalSlots - totalReservedSlots) ?? ""}`}>
                    { totalSlots - totalReservedSlots } / { totalSlots }
                </div>
            </div>
            <div className={`detail-footer`} hidden={user.value.role != "admin"}>
                <button>{t("event.signup")}</button>
                <div className="footer-text">
                    {t("event.staff")}:
                </div>
                <div className="footer-text">
                    { eventDetails.Staff } / { eventDetails.StaffSlots }
                </div>
            </div>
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
