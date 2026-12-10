import './ReservationForm.css';

import { useEffect, useRef, useState } from 'react';
import { signal, Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import { makeReservation, type Timeslot } from '../../api/api';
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

interface Props {
    showDialog:       boolean;
    eventID:          string;
    timeslots:        Map<number, Timeslot>;
    user:             Signal<AuthState>;
    onClose:          () => void;
}

function ReservationForm({showDialog, eventID, timeslots, user, onClose}: Props) {
    useSignals();
    const { t } = useTranslation();
    const emailInput = useRef<HTMLInputElement>(null);
    const cancelButton = useRef<HTMLButtonElement>(null);
    const [groupSize, setGroupSize] = useState(0);
    const [reservationConfirmationVisible, setReservationConfirmationVisible] = useState(false);
    const [reservationConfiramtion, setReservationConfiramtion] = useState<React.ReactNode>(null);
    const [policyAccepted, setPolicyAccepted] = useState(false);
    // An anonymous booking is offered a password once its confirmation closes.
    const [anonymousBooking, setAnonymousBooking] = useState<AnonymousBooking | null>(null);
    const [showBookerPassword, setShowBookerPassword] = useState(false);

    const authKey = `${user.value.loggedIn}:${user.value.username}`;

    useEffect(() => {
        selectedSlot.value = -1;
    }, [eventID]);

    // Focus the dialog's first control when it opens, so it is announced and on screen.
    useEffect(() => {
        if (showDialog) {
            cancelButton.current?.focus();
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
        } else if ( !validEmail(email) ) {
            markFields(["reserve-email"]);
            showConfirmation(<>
                <MarkdownRenderer content={t("error.missing email")} />
            </>);
            return;
        }

        try {
            const reservation = await makeReservation(email, groupSize, eventID, selectedSlot.value);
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
                />);
                onClose();
                requestRefresh();
            } else {
                showConfirmation(<ReserveSuccess
                    size={reservation.Size}
                    time={reservation.Timeslot}
                    code={reservation.Id}
                />);
                onClose();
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

    const handleClose = () => {
        onClose();
        requestRefresh();
    }

    return(
        <>
            <Dialog className='reservation' hidden={ !showDialog }>
                <div className="header-container">
                    <h3>{t("event.reservation")}</h3>
                    <button ref={cancelButton} onClick={ handleClose }>{t("common.cancel")}</button>
                </div>
                <div></div>

                <label>{t("event.select timeslot")}</label>
                <TimeslotList timeslots={timeslots} selectedSlot={selectedSlot} />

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
                    max={MAX_PARTY_SIZE}
                    onChange={e => {
                        clearValidationFields(["group-size"]);
                        setGroupSize(Number(e.target.value));
                    }}
                    required
                />
                <PolicyAccept className="form-label" hidden={user.value.loggedIn} onChange={setPolicyAccepted} />

                <hr></hr>
                <div className='buttons 2'>
                    <button className='selected' onClick={ reserveHandler }>{t("event.reserve")}</button>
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
