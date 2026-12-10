import "./EventCreation.css";

import { useCallback, useEffect, useRef, useState } from "react";
import { useSignals } from "@preact/signals-react/runtime";
import { type Signal } from "@preact/signals-react";

import { dateAndTimeToPosix, cycleDay, posixToTime, posixToDate } from "../../utils/utils";
import type { EventResponse } from "../../api/api";
import { fetchEvent, makeEvent, editEvent } from "../../api/api";
import { clearValidationFields, markFields, markValidationFields, requestErrorMessage } from "../../api/fieldErrors";
import {
    MAX_EVENT_NAME_LENGTH, MAX_LONG_DESC_LENGTH, MAX_SHORT_DESC_LENGTH, MAX_SLOT_SIZE, MAX_TIMESLOTS, MIN_SLOT_SIZE,
} from "../../api/inputLimits";
import { useTranslation } from "../../context/useTranslation";
import { closeView, type AppView } from "../../state/appState";

import Frame from "../common/Frame/Frame";
import Popup from "../Popup/Popup";
import TimeInput from "../TimeInput/TimeInput";
import { clearInvalidTimeInputs, markInvalidTimeInputs } from "../TimeInput/timeInput";
import TimeslotEditor, { type TimeslotRow } from "./TimeslotEditor/TimeslotEditor";

interface Props {
    show: Signal<AppView>;
    update: () => Promise<void>;
    requestedUpdate?: Signal<boolean>;
}

function rowsFromTimeslots(timeslots: EventResponse["Timeslots"] | undefined): TimeslotRow[] {
    if (!timeslots) return [{ time: "", groupSize: 0 }];
    const entries = Object.entries(timeslots)
        .map(([k, v]) => [Number(k), v.Size] as const)
        .sort((a, b) => a[0] - b[0]);
    if (entries.length === 0) return [{ time: "", groupSize: 0 }];
    return entries.map(([time, size]) => ({
        time: posixToTime(time),
        groupSize: size,
    }));
}

function buildTimeslotPayload(
    rows: TimeslotRow[],
    date: string,
    startTime: string
): Map<number, { Size: number }> {
    const start = dateAndTimeToPosix(date, startTime);
    const payload = new Map<number, { Size: number }>();
    rows.forEach((row, index) => {
        // Back-compat: a fresh form's first row has no explicit time and follows start time.
        const sourceTime = index === 0 && row.time === "" ? startTime : row.time;
        let posixTime = dateAndTimeToPosix(date, sourceTime);
        if (index !== 0 && posixTime < start) {
            posixTime = cycleDay(posixTime);
        }
        payload.set(posixTime, { Size: row.groupSize });
    });
    return payload;
}

function EventCreation({ show, update, requestedUpdate }: Props) {
    useSignals();
    const { t } = useTranslation();

    // Input state information
    const [eventName, setEventName] = useState("");
    const [startDate, setStartDate] = useState("");
    const [startTime, setStartTime] = useState("");
    const [endTime, setEndTime] = useState("");
    const [shortDesc, setShortDesc] = useState("");
    const [longDesc, setLongDesc] = useState("");
    const [timeInputResetKey, setTimeInputResetKey] = useState(0);
    const [timeslotRows, setTimeslotRows] = useState<TimeslotRow[]>([{ time: "", groupSize: 0 }]);

    // State info for editing event
    const [eventDetails, setEventDetails] = useState({
        Name: "<undefined>",
        ShortDescription: "<undefined>",
        LongDescription: "<undefined>",
        DtStart: 0,
        DtEnd: 0,
        Timeslots: {},
    } as EventResponse); // Makes sure no field is of undefined type
    const detailsGeneration = useRef(0);

    // Dialog state information
    const [dialogText, setDialogText] = useState("---nothing---");
    const [confiramtionDialogVisible, setConfirmationDialogVisible] = useState(false);

    // Named input elements
    const dateInput = document.getElementById("date");
    const startInput = document.getElementById("start-time");
    const endInput = document.getElementById("end-time");

    const eventId = show.value.eventID;
    const refreshToken = requestedUpdate?.value ?? false;

    const loadDetails = useCallback(() => {
        if (eventId === "none") {
            return;
        }
        const request = ++detailsGeneration.current;
        return fetchEvent(eventId)
            .then((details) => {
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
                setTimeslotRows(rowsFromTimeslots(details.Timeslots));
            })
            .catch((error: unknown) => {
                const message = error instanceof Error ? error.message : String(error);
                console.warn(message);
            });
    }, [eventId]);

    useEffect(() => {
        void loadDetails();
    }, [loadDetails, refreshToken]);

    const handleSaveError = (error: unknown) => {
        markValidationFields(error, {
            Name: "event-name",
            ShortDescription: "short-desctiption",
            LongDescription: "event-desctiption",
            Timeslots: timeslotRows.map((_, index) => `group-size-${index}`),
        });
        const message = requestErrorMessage(error);
        console.warn(message);
        setDialogText(`${message}\n`);
        setConfirmationDialogVisible(true);
    };

    const handleSaveEvent = (draft: boolean) => {
        clearValidationFields([
            "event-name",
            "short-desctiption",
            "event-desctiption",
            ...timeslotRows.map((_, index) => `group-size-${index}`),
        ]);

        if (timeslotRows.length > MAX_TIMESLOTS) {
            setDialogText(`Too many timeslots. Maximum is ${MAX_TIMESLOTS}.\n`);
            setConfirmationDialogVisible(true);
            return;
        }

        // Saving is a button click, not a form submit, so the inputs' own
        // required/min/max constraints never block it; check them here.
        const invalidFields = [
            ...(eventName.trim() === "" ? ["event-name"] : []),
            ...timeslotRows.flatMap((row, index) =>
                row.groupSize < MIN_SLOT_SIZE || row.groupSize > MAX_SLOT_SIZE ? [`group-size-${index}`] : []
            ),
        ];
        if (invalidFields.length > 0) {
            markFields(invalidFields);
            return;
        }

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

            const timeslots = buildTimeslotPayload(timeslotRows, startDate, startTime);
            if (eventId == "none") {
                makeEvent(eventName, shortDesc, longDesc, startTT, endTT, draft, 0, timeslots)
                    .then((value) => {
                        removeWrongLabelFromInputs(dateInput, startInput, endInput);
                        clearInvalidTimeInputs(document);
                        setDialogText(`Event created.\nEvent ID: ${value.EventID}\n${value.Error}`);
                        clearForm();
                        closeView();
                        void update();
                    })
                    .catch(handleSaveError);
            } else {
                editEvent(eventId, eventName, shortDesc, longDesc, startTT, endTT, draft, 0, timeslots)
                    .then((value) => {
                        removeWrongLabelFromInputs(dateInput, startInput, endInput);
                        clearInvalidTimeInputs(document);
                        setDialogText(`Event created.\nEvent ID: ${value.EventID}\n${value.Error}`);
                        clearForm();
                        closeView();
                        void update();
                    })
                    .catch(handleSaveError);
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
        setTimeslotRows([{ time: "", groupSize: 0 }]);
        setTimeInputResetKey((key) => key + 1);
    };

    return (
        <>
            <Frame className="EventForm" hidden={show.value.view != "editor"}>
                {eventId != "none" && `${t("event.editing")} #${eventId} ${eventDetails.Draft ? `- (${t("event.draft")})` : ""}`}
                <div className="header">
                    <input
                        id="event-name"
                        value={eventName}
                        onChange={(e) => setEventName(e.target.value)}
                        placeholder={t("event.name")}
                        maxLength={MAX_EVENT_NAME_LENGTH}
                        required
                    ></input>
                    <div id="close-box">
                        <button id="close" onClick={closeView}>{t("common.close")}</button>
                    </div>
                </div>

                <label className="form-label" htmlFor="date">{t("event.date")}</label>
                <input id="date" type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} required></input>

                <label className="form-label" htmlFor="start-time">{t("event.start")}</label>
                <TimeInput key={`start-time-${timeInputResetKey}`} id="start-time" value={startTime} onChange={setStartTime} required />

                <label className="form-label" htmlFor="end-time">{t("event.end")}</label>
                <TimeInput key={`end-time-${timeInputResetKey}`} id="end-time" value={endTime} onChange={setEndTime} required />

                <label className="form-label" htmlFor="short-description">{t("event.short name")}</label>
                <input id="short-desctiption" value={shortDesc} onChange={(e) => setShortDesc(e.target.value)} maxLength={MAX_SHORT_DESC_LENGTH} required></input>

                <label className="form-label" htmlFor="event-description">{t("event.desc")}</label>
                <textarea id="event-desctiption" value={longDesc} onChange={(e) => setLongDesc(e.target.value)} maxLength={MAX_LONG_DESC_LENGTH} required></textarea>

                <label className="form-label" htmlFor="timerslots">{t("event.timeslots")}:</label>
                <div className="timeslots">
                    <TimeslotEditor startTime={startTime} rows={timeslotRows} onChange={setTimeslotRows} />
                </div>
                <div className="buttons editor-buttons">
                    <button id="publish" className="selected" onClick={() => handleSaveEvent(false)}>{t("event.publish")}</button>
                    <button id="save" className="yellow" onClick={() => handleSaveEvent(true)}>{t("event.save-draft")}</button>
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
