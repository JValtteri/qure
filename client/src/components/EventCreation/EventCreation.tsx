import "./EventCreation.css";

import { useCallback, useEffect, useLayoutEffect, useRef, useState } from "react";
import { useSignals } from "@preact/signals-react/runtime";
import { signal, type Signal } from "@preact/signals-react";

import { dateAndTimeToPosix, cycleDay, posixToTime, posixToDate } from "../../utils/utils";
import type { EventResponse } from "../../api/api";
import { fetchEvent, makeEvent, editEvent } from "../../api/api";
import { useTranslation } from "../../context/useTranslation";
import { closeView, type AppView } from "../../state/appState";

import Frame from "../common/Frame/Frame";
import Popup from "../Popup/Popup";
import TimeInput from "../TimeInput/TimeInput";
import { clearInvalidTimeInputs, markInvalidTimeInputs } from "../TimeInput/timeInput";
import TimeslotEditor from "./TimeslotEditor/TimeslotEditor";


const timeslotSignal = signal<Map<number, {"Size": number}>>(new Map());

interface Props {
    show: Signal<AppView>;
    update: ()=>Promise<void>
    requestedUpdate?: Signal<boolean>;
}

function EventCreation ({show, update, requestedUpdate}: Props) {
    useSignals();
    const {t} = useTranslation();

    // Input state information
    const [eventName, setEventName] = useState("");
    const [startDate, setStartDate] = useState("");
    const [startTime, setStartTime] = useState("");
    const [endTime,   setEndTime]   = useState("");
    const [shortDesc, setShortDesc] = useState("");
    const [longDesc, setLongDesc]   = useState("");
    const [timeInputResetKey, setTimeInputResetKey] = useState(0);

    // State info for editing event
    const [eventDetails, setEventDetails] = useState({
        Name: "<undefined>",
        ShortDescription: "<undefined>",
        LongDescription: "<undefined>",
        DtStart: 0,
        DtEnd: 0,
        Timeslots: {

        }
    } as EventResponse); // Makes sure no field is of undefined type
    const detailsGeneration = useRef(0);

    // Dialog state information
    const [dialogText, setDialogText] = useState("---nothing---");
    const [confiramtionDialogVisible, setConfirmationDialogVisible] = useState(false);

    // Named input elements
    const dateInput  = document.getElementById("date");
    const startInput = document.getElementById("start-time");
    const endInput   = document.getElementById("end-time");

    const eventId = show.value.eventID;
    const refreshToken = requestedUpdate?.value ?? false;

    const loadDetails = useCallback(() => {
        if (eventId === "none") {
            return;
        }
        const request = ++detailsGeneration.current;
        return fetchEvent(eventId)
            .then(details => {
                if (request !== detailsGeneration.current) {
                    return;
                }
                setEventDetails(details);
                setEventName(details.Name);
                setShortDesc(details.ShortDescription);
                setLongDesc(details.LongDescription);
                setStartDate(posixToDate(details.DtStart));
                setStartTime(posixToTime(details.DtStart));
                setEndTime(posixToTime(details.DtEnd));
                timeslotSignal.value = new Map(
                    Object.entries(details.Timeslots ?? {})
                        .map( ([k, v]) => [Number(k), {Size: v.Size}] )
                );
            })
            .catch((error: unknown) => {
                const message = error instanceof Error ? error.message : String(error);
                console.warn(message);
            });
    }, [eventId]);

    // Reset the shared timeslot signal before the editor reads it when a fresh
    // event is created. The layout effect runs before the editor's passive effect.
    useLayoutEffect(() => {
        if (eventId === "none") {
            timeslotSignal.value = new Map();
        }
    }, [eventId]);

    useEffect(() => {
        void loadDetails();
    }, [loadDetails, refreshToken]);

    const handleSaveEvent = (draft: boolean) => {
        try {
            const startTT = dateAndTimeToPosix(startDate, startTime);
            let endTT = dateAndTimeToPosix(startDate, endTime);
            if (endTT <= startTT) {
                endTT = cycleDay(endTT);
            }

            const timeslotInputs = document.querySelector(".timeslots");
            if (timeslotInputs && !markInvalidTimeInputs(timeslotInputs)) {
                return;
            }

            const timeslots = timeslotSignal.value;
            if (eventId == "none") {
                try {
                    makeEvent(eventName, shortDesc, longDesc, startTT, endTT, draft, 0, timeslots)
                        .then( (value ) => {
                            removeWrongLabelFromInputs(dateInput, startInput, endInput);
                            clearInvalidTimeInputs(document);
                            setDialogText(`Event created.\nEvent ID: ${value.EventID}\n${value.Error}`);
                            clearForm();
                            closeView();
                            update();
                    });
                } catch (error: unknown) {
                    const message = error instanceof Error ? error.message : String(error);
                    setDialogText( `${message}\n`);
                    console.warn(message);
                }
            } else {
                try {
                    editEvent(eventId, eventName, shortDesc, longDesc, startTT, endTT, draft, 0, timeslots)
                        .then( (value ) => {
                            removeWrongLabelFromInputs(dateInput, startInput, endInput);
                            clearInvalidTimeInputs(document);
                            setDialogText(`Event created.\nEvent ID: ${value.EventID}\n${value.Error}`);
                            clearForm();
                            closeView();
                            update();
                    });
                } catch (error: unknown) {
                    const message = error instanceof Error ? error.message : String(error);
                    setDialogText( `${message}\n`);
                    console.warn(message);
                }
                setConfirmationDialogVisible(true);
            }

        } catch (error) {
            console.error(error);
            console.error(`Failed to create timestamp from: '${startDate}', '${startTime}', '${endTime}'`);
            labelInputsAsWrong(dateInput, startInput, endInput);
        }
    };

    const clearForm = () => {
        setEventName("");
        setShortDesc("");
        setLongDesc("");
        setStartDate("");
        setStartTime("");
        setEndTime("");
        timeslotSignal.value = new Map()
        setTimeInputResetKey(key => key + 1);
    };

    return (
        <>
            <Frame className="EventForm" hidden={show.value.view != "editor"}>
                {eventId != "none" && `${t("event.editing")} #${eventId} ${eventDetails.Draft ? `- (${t("event.draft")})` : ""}`}
                <div className="header">
                    <input
                        id="event-name"
                        value={eventName}
                        onChange={e => setEventName(e.target.value)}
                        placeholder={t("event.name")} required>
                    </input>
                    <div id="close-box">
                        <button id="close" onClick={ closeView }>{t("common.close")}</button>
                    </div>
                </div>

                <label className="form-label" htmlFor="date">{t("event.date")}</label>
                <input id="date" type="date" value={startDate} onChange={e => setStartDate(e.target.value)} required></input>

                <label className="form-label" htmlFor="start-time">{t("event.start")}</label>
                <TimeInput key={`start-time-${timeInputResetKey}`} id="start-time" value={startTime} onChange={setStartTime} required />

                <label className="form-label" htmlFor="end-time">{t("event.end")}</label>
                <TimeInput key={`end-time-${timeInputResetKey}`} id="end-time" value={endTime} onChange={setEndTime} required />

                <label className="form-label" htmlFor="short-description">{t("event.short name")}</label>
                <input id="short-desctiption" value={shortDesc} onChange={e => setShortDesc(e.target.value)} required></input>

                <label className="form-label" htmlFor="event-description">{t("event.desc")}</label>
                <textarea id="event-desctiption" value={longDesc} onChange={e => setLongDesc(e.target.value)} required></textarea>

                <label className="form-label" htmlFor="timerslots">{t("event.timeslots")}:</label>
                <div className="timeslots">
                    <TimeslotEditor startTime={startTime} date={startDate} timeslot={timeslotSignal} />
                </div>
                <div className="buttons editor-buttons">
                    <button id="publish" className="selected"  onClick={ () => handleSaveEvent(false) }>{t("event.publish")}</button>
                    <button id="save" className="yellow" onClick={ () => handleSaveEvent(true) }>{t("event.save-draft")}</button>
                </div>
            </Frame>
            <Popup show={confiramtionDialogVisible} onHide={() => setConfirmationDialogVisible(false)}>
                {dialogText}
            </Popup>
        </>
    );
}

export default EventCreation;


function labelInputsAsWrong(dateInput: HTMLElement | null, startInput: HTMLElement | null, endInput: HTMLElement | null) {
    dateInput?.classList.add("wrong");
    startInput?.classList.add("wrong");
    endInput?.classList.add("wrong");
}

function removeWrongLabelFromInputs(dateInput: HTMLElement | null, startInput: HTMLElement | null, endInput: HTMLElement | null) {
    dateInput?.classList.remove("wrong");
    startInput?.classList.remove("wrong");
    endInput?.classList.remove("wrong");
}
