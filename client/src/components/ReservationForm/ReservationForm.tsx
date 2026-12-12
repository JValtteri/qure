import './ReservationForm.css';

import { useEffect, useMemo, useRef, useState } from 'react';
import { signal, Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import { amendReservation, cancelReservation, fetchPublicSettings, makeReservation, type ReservationResponse, type Timeslot } from '../../api/api';
import { validEmail } from '../../utils/utils';
import { requestRefresh, type AuthState } from '../../state/appState';
import { clearValidationFields, handleRequestError, markFields } from '../../api/fieldErrors';
import { RESERVATION_FAILED, requestErrorText, serverErrorText } from '../../api/serverError';

import Dialog from '../common/Dialog/Dialog';
import TimeslotList from '../TimeslotList/TimeslotList';
import Popup from '../Popup/Popup';
import ReserveFailed from '../Popup/templates/ReserveFailed/ReserveFailed';
import ReservePartial from '../Popup/templates/ReservePartial/ReservePartial';
import ReserveSuccess from '../Popup/templates/ReserveSuccess/ReserveSuccess';
import PolicyAccept from '../PolicyAccept/PolicyAccept';
import PrivacyPolicy from '../PrivacyPolicy/PrivacyPolicy';
import { resumeSession } from '../common/utils';
import { useTranslation } from '../../context/useTranslation';
import { MAX_EMAIL_LENGTH, MAX_PARTY_SIZE, MIN_PARTY_SIZE } from '../../api/inputLimits';
import MarkdownRenderer from '../MarkdownRenderer/MarkdownRenderer';
import BookerPasswordDialog from '../BookerPasswordDialog/BookerPasswordDialog';


const selectedSlot = signal(-1);

interface AnonymousBooking {
    email: string;
    reservationID: string;
}

const NO_RESERVATIONS: ReservationResponse[] = [];

/*
 * The most seats one user may hold, read from the system settings each time
 * the form opens. 0 (unlimited) while loading or if the settings can't be read;
 * the server enforces the limit either way.
 */
function useSeatLimit(open: boolean): number {
    const [limit, setLimit] = useState(0);
    useEffect(() => {
        if (!open) {
            return;
        }
        let current = true;
        const load = async () => {
            try {
                const settings = await fetchPublicSettings();
                if (current) {
                    setLimit(settings.MaxSeatsPerUser > 0 ? settings.MaxSeatsPerUser : 0);
                }
            } catch (error: unknown) {
                console.warn(error instanceof Error ? error.message : String(error));
            }
        };
        void load();
        return () => { current = false; };
    }, [open]);
    return limit;
}

interface Props {
    showDialog:       boolean;
    eventID:          string;
    timeslots:        Map<number, Timeslot>;
    // The user's own reservations in this event. Any of them switches the form to modify mode.
    reservations?:    ReservationResponse[];
    // The seats the user holds over all their reservations, in every event.
    heldSeats?:       number;
    user:             Signal<AuthState>;
    onClose:          () => void;
}

function ReservationForm({showDialog, eventID, timeslots, reservations = NO_RESERVATIONS, heldSeats = 0, user, onClose}: Props) {
    useSignals();
    const { t } = useTranslation();
    const emailInput = useRef<HTMLInputElement>(null);
    const closeButton = useRef<HTMLButtonElement>(null);
    const [groupSize, setGroupSize] = useState(0);
    const [reservationConfirmationVisible, setReservationConfirmationVisible] = useState(false);
    const [reservationConfiramtion, setReservationConfiramtion] = useState<React.ReactNode>(null);
    const [policyAccepted, setPolicyAccepted] = useState(false);
    // An anonymous booking is offered a password once its confirmation closes.
    const [anonymousBooking, setAnonymousBooking] = useState<AnonymousBooking | null>(null);
    const [showBookerPassword, setShowBookerPassword] = useState(false);
    const seatLimit = useSeatLimit(showDialog);

    // The reservation being modified, or null for a new booking. In modify mode
    // a slot without one of the user's reservations takes a new booking.
    const [editingID, setEditingID] = useState<string | null>(null);
    const prefilled = useRef(false);
    // The reservation just made or changed; the form stays on it once the
    // refreshed reservations arrive.
    const lastBooked = useRef<string | null>(null);

    const authKey = `${user.value.loggedIn}:${user.value.username}`;
    const editing = reservations.find(item => item.Id === editingID) ?? null;
    // The most seats this booking may have: the user's seat allowance less the
    // seats held in their other reservations. The server enforces the limit too.
    const maxSize = seatLimit > 0
        ? Math.max(0, Math.min(MAX_PARTY_SIZE, seatLimit - (heldSeats - (editing?.Size ?? 0))))
        : MAX_PARTY_SIZE;
    const ownSlots = useMemo(() => new Set(reservations.map(item => item.Timeslot)), [reservations]);
    const reservationsKey = reservations.map(item => `${item.Id}:${item.Timeslot}:${item.Size}`).join(",");

    useEffect(() => {
        selectedSlot.value = -1;
    }, [eventID]);

    // Opening the form in modify mode starts from the first reservation, or
    // from the one just booked. Leaving modify mode (the reservation was
    // cancelled) starts a fresh booking.
    useEffect(() => {
        if (!showDialog) {
            return;
        }
        const first = reservations[0];
        if (first === undefined) {
            if (prefilled.current) {
                prefilled.current = false;
                setEditingID(null);
                selectedSlot.value = -1;
                setGroupSize(0);
            }
            return;
        }
        const target = reservations.find(item => item.Id === lastBooked.current) ?? first;
        prefilled.current = true;
        setEditingID(target.Id);
        selectedSlot.value = target.Timeslot;
        setGroupSize(target.Size);
        // reservationsKey stands for the reservations' content.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [showDialog, reservationsKey]);

    // Picking one of the user's own slots switches the form to that reservation.
    // Picking another slot starts a new booking there, beside the existing ones.
    const selectSlot = (time: number) => {
        const picked = reservations.find(item => item.Timeslot === time) ?? null;
        if (picked?.Id === editing?.Id) {
            return;
        }
        clearValidationFields(["group-size"]);
        setEditingID(picked?.Id ?? null);
        setGroupSize(picked?.Size ?? 0);
    };

    // Focus the dialog's first control when it opens, so it is announced and on screen.
    useEffect(() => {
        if (showDialog) {
            closeButton.current?.focus();
        }
    }, [showDialog]);

    const showConfirmation = (content: React.ReactNode) => {
        setReservationConfiramtion(content);
        setReservationConfirmationVisible(true);
    };

    const hideConfirmation = () => {
        setReservationConfirmationVisible(false);
        if (anonymousBooking !== null) {
            setShowBookerPassword(true);
        }
    };

    const closeBookerPassword = (passwordSet: boolean) => {
        setShowBookerPassword(false);
        setAnonymousBooking(null);
        if (passwordSet) {
            showConfirmation(<p className='centered'>{t("user.password set")}</p>);
        }
    };

    const reserveHandler = async () => {
        const email = emailInput.current?.value ?? "";
        const anonymous = !user.value.loggedIn;
        clearValidationFields(["reserve-email", "group-size"]);
        if ( policyAccepted === false && user.value.loggedIn === false ) {
            showConfirmation(<>
                {t("error.concent.accept")} <PrivacyPolicy /> {t("error.concent.again")}.
            </>);
            return;
        } else if ( selectedSlot.value === -1 ) {
            showConfirmation(<>
                <MarkdownRenderer content={t("error.missing group")} />
            </>);
            return;
        } else if ( groupSize < MIN_PARTY_SIZE || groupSize > MAX_PARTY_SIZE ) {
            markFields(["group-size"]);
            showConfirmation(<>
                <MarkdownRenderer content={t("error.missing size")} />
            </>);
            return;
        } else if ( groupSize > maxSize && groupSize > (editing?.Size ?? 0) ) {
            markFields(["group-size"]);
            showConfirmation(<ReserveFailed message={t("event.seat limit", { max: String(seatLimit) })} />);
            return;
        } else if ( !validEmail(email) ) {
            markFields(["reserve-email"]);
            showConfirmation(<>
                <MarkdownRenderer content={t("error.missing email")} />
            </>);
            return;
        }

        const modified = editing !== null;
        try {
            const reservation = editing !== null
                ? await amendReservation(editing.Id, email, groupSize, eventID, selectedSlot.value)
                : await makeReservation(email, groupSize, eventID, selectedSlot.value);
            if (reservation.Error === "" && anonymous) {
                setAnonymousBooking({ email, reservationID: reservation.Id });
            }
            if (reservation.Error !== "" ) {
                // The server doesn't say whether the email has an account, so
                // a visitor gets a neutral hint to log in if they have one.
                const message = anonymous && reservation.ErrorCode === RESERVATION_FAILED
                    ? t("error.reservation failed anonymous")
                    : serverErrorText(t, reservation);
                showConfirmation(<ReserveFailed message={message} />);
            } else if ( reservation.Confirmed < reservation.Size ) {
                showConfirmation(<ReservePartial
                    confirmed={reservation.Confirmed}
                    size={reservation.Size}
                    time={reservation.Timeslot}
                    code={reservation.Id}
                    modified={modified}
                />);
                lastBooked.current = reservation.Id;
                requestRefresh();
            } else {
                showConfirmation(<ReserveSuccess
                    size={reservation.Size}
                    time={reservation.Timeslot}
                    code={reservation.Id}
                    modified={modified}
                />);
                lastBooked.current = reservation.Id;
                requestRefresh();
            }
            if (anonymous) {
                resumeSession();
            }
        } catch (error: unknown) {
            handleRequestError(error, { User: "reserve-email", Size: "group-size" }, () => {
                showConfirmation(<ReserveFailed message={requestErrorText(t, error)} />);
            });
        }
    };

    const cancelHandler = async () => {
        if (editing === null) {
            return;
        }
        try {
            const reservation = await cancelReservation(editing.Id, user.value.username, eventID, editing.Timeslot);
            if (reservation.Error !== "") {
                showConfirmation(<ReserveFailed message={serverErrorText(t, reservation)} />);
                return;
            }
            setEditingID(null);
            setGroupSize(0);
            selectedSlot.value = -1;
            showConfirmation(<p className='centered'>{t("notification.reservation cancelled")}</p>);
            requestRefresh();
        } catch (error: unknown) {
            showConfirmation(<ReserveFailed message={requestErrorText(t, error)} />);
        }
    };

    const handleClose = () => {
        lastBooked.current = null;
        onClose();
        requestRefresh();
    }

    return(
        <>
            <Dialog className='reservation' hidden={ !showDialog } onEscape={ handleClose }>
                <div className="header-container">
                    <h3>{editing !== null ? t("event.modify reservation") : t("event.reservation")}</h3>
                    <button ref={closeButton} onClick={ handleClose }>{t("common.close")}</button>
                </div>
                <div></div>

                <label>{t("event.select timeslot")}</label>
                <TimeslotList timeslots={timeslots} selectedSlot={selectedSlot} ownSlots={ownSlots} onSelect={selectSlot} />

                <label className="form-label" htmlFor="reserve-email">{t("user.email")}</label>
                <input
                    key={authKey}
                    ref={emailInput}
                    id="reserve-email"
                    type="email"
                    defaultValue={user.value.loggedIn ? user.value.username : ""}
                    placeholder='example@email.com'
                    maxLength={MAX_EMAIL_LENGTH}
                    required
                    disabled={user.value.loggedIn}
                    onChange={() => clearValidationFields(["reserve-email"])}
                />
                <label className="form-label" htmlFor="group-size">{t("event.reservation size")}</label>
                <input
                    id="group-size"
                    type="number"
                    value={groupSize}
                    min={MIN_PARTY_SIZE}
                    max={maxSize}
                    onChange={e => {
                        clearValidationFields(["group-size"]);
                        setGroupSize(Number(e.target.value));
                    }}
                    required
                />
                {seatLimit > 0 && (
                    <p className="small-label reservation-note">{t("event.seat limit", { max: String(seatLimit) })}</p>
                )}
                <PolicyAccept className="form-label" hidden={user.value.loggedIn} onChange={setPolicyAccepted} />

                <hr></hr>
                <div className='reservation-buttons'>
                    {editing !== null && (
                        <button className='red-button' onClick={ () => void cancelHandler() }>
                            {t("event.cancel reservation")}
                        </button>
                    )}
                    <button className='selected' onClick={ reserveHandler }>
                        {editing !== null ? t("event.confirm changes") : t("event.reserve")}
                    </button>
                </div>
            </Dialog>
            <Popup show={reservationConfirmationVisible} onHide={hideConfirmation}>
                {reservationConfiramtion}
            </Popup>
            <BookerPasswordDialog
                hidden={!showBookerPassword || anonymousBooking === null}
                email={anonymousBooking?.email ?? ""}
                reservationID={anonymousBooking?.reservationID ?? ""}
                onClose={closeBookerPassword}
            />
        </>
    );
}

export default ReservationForm;
