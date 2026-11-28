import './DetailCard.css';

import { useState, useEffect } from "react";
import { signal, Signal } from "@preact/signals-react";
import { useSignals } from "@preact/signals-react/runtime";

import { deleteEvent, type EventResponse, type Timeslot } from "../../api/api";
import { countSlots, posixToDateAndTime } from '../../utils/utils';
import { loadDetails } from '../common/utils';
import { useTranslation } from '../../context/TranslationContext';

import Frame from "../common/Frame/Frame";
import ReservationForm from '../ReservationForm/ReservationForm';
import ConfirmDialog from '../common/ConfirmDialog/ConfirmDialog';
import MarkdownRenderer from '../MarkdownRenderer/MarkdownRenderer';



const showReservationDialog = signal(false);
const loadingEvents = signal(false);

interface Props {
    show: Signal<{eventID: string, view: string}>;
    user: Signal<{username: string, loggedIn: boolean, role: string}>;
    requestedUpdate: Signal<boolean>;
}

function DetailCard( {show, user, requestedUpdate}: Props ) {
    useSignals();
    const { t } = useTranslation();
    const [eventDetails, setEventDetails]         = useState({} as EventResponse)
    const [showDeleteDialog, setShowDeleteDialog] = useState(false);

    const handleClose = () => show.value={eventID: "none", view: show.value.view};
    const requestUpdate = ()  => requestedUpdate.value = !requestedUpdate.value; // Request update of slot information

    const loadDetailsHandler = loadDetails(show, loadingEvents, setEventDetails);

    const handleDeleteEvent = () => {
        try {
            deleteEvent(show.value.eventID)
                .then( () => {
                    handleClose();
                    requestUpdate();
                });
        } catch (error: any) {
            console.warn(error.message);
        }
    }

    useEffect(() => {
        loadDetailsHandler();
    }, [show.value.eventID, requestedUpdate.value]);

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
                <button className='selected' onClick={ () => showReservationDialog.value=true } >{t("event.reserve")}</button>
                <div className="footer-text">
                    {t("event.slots")}:
                </div>
                <div className="footer-text">
                    { totalReservedSlots } / { (totalSlots) }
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
                <button onClick={ () => show.value={eventID: show.value.eventID, view: "editor" }}>{t("event.edit event")}</button>
                <button onClick={ () => setShowDeleteDialog(true) } className="red-button" >{t("event.delete event")}</button>
            </div>
            <br></br>
            <ReservationForm
                showDialog={showReservationDialog}
                eventID={show.value.eventID}
                timeslots={timeslots}
                requestedUpdate={requestedUpdate} user={user}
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
                        {show.value.eventID}
                        <p className='dialog-text'>{t("warning.confirm-delete-event")}</p>
                        <p className='dialog-text'><b>{t("warning.no-takebacks")}</b></p>
                    </div>
                </ConfirmDialog>

        </Frame>
    )
}

export default DetailCard;

