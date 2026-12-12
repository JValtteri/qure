import './UserForm.css';

import { useCallback, useEffect, useRef, useState, lazy, Suspense } from 'react';
import { signal, Signal } from "@preact/signals-react";
import { useSignals } from '@preact/signals-react/runtime';

import { deleteUser, editPassword, listReservations, amendReservation, cancelReservation } from '../../api/api';
import type { ReservationResponse } from '../../api/api';
import { closeView, loggedOut, passwordChosen, requestRefresh, selectEvent, type AuthState } from '../../state/appState';
import { useTranslation } from '../../context/useTranslation';
import { MAX_PARTY_SIZE, MIN_PARTY_SIZE, MAX_PASSWORD_LENGTH } from '../../api/inputLimits';
import { clearValidationFields, handleRequestError, markFields, requestErrorMessage } from '../../api/fieldErrors';
import { requestErrorText, serverErrorText } from '../../api/serverError';

import Frame from '../common/Frame/Frame';
import Popup from '../Popup/Popup';
import ReservationsList from '../ReservationsList/ReservationsList';
import ReservationCard from '../ReservationCard/ReservationCard';
import ConfirmDeleteDialog from '../ConfirmDeleteDialog/ConfirmDeleteDialog';
import MakePermanentAccount from '../MakePermanentAccount/MakePermanentAccount';

import Spinner from '../Spinner/Spinner';
const Inspector = lazy( () => import('../Inspector/Inspector'));
const UserListView = lazy( () => import('../UserListView/UserListView'));
const SystemSettings = lazy( () => import('../SystemSettings/SystemSettings'));



const selectedReservation = signal("none");
const passwordFields = ["current-password", "new-password", "new-password2"];

interface Props {
    user: Signal<AuthState>;
    show: Signal<{eventID: string, view: string}>;
}

function UserForm({user, show}: Props) {
    useSignals();
    const {t} = useTranslation();

    const [mode, setMode] = useState(0);
    const [adminMode, setAdminMode] = useState(1);
    const [password, setPassword] = useState("");
    const [newPassword, setNewPassword] = useState("");
    const [newPassword2, setNewPassword2] = useState("");
    const [showDeleteDialog, setShowDeleteDialog] = useState(false);
    const [showPopup, setShowPopup] = useState(false);
    const [popupMessage, setPopupMessage] = useState("none");


    const [reservations, setReservations] = useState(new Array<ReservationResponse>());
    const reservationGeneration = useRef(0);

    const updateReservationsHandler = useCallback(() => {
        const request = ++reservationGeneration.current;
        return listReservations()
            .then(value => {
                if (request == reservationGeneration.current && value != null) {
                    setReservations(value);
                }
            })
            .catch((error: unknown) => {
                console.warn(error instanceof Error ? error.message : String(error));
            });
    }, []);

    const handleEnableInspector = () => {
        setAdminMode(1);
        selectEvent("none", "inspect");
    };

    useEffect(() => {
        void updateReservationsHandler();
    }, [show.value.eventID, show.value.view, updateReservationsHandler]);

    useEffect(()=> {
        if (mode == 2 && adminMode == 1) {
            selectEvent("none", "inspect");
        } else {
            selectEvent("none", "account");
        }
    }, [mode, adminMode])

    const removeHighlights = () => clearValidationFields(passwordFields);

    const showError = (text: string) => {
        setPopupMessage(text);
        setShowPopup(true);
    };

    const handleClose = () => {
        setPassword("");
        setNewPassword("");
        setNewPassword2("");
        removeHighlights();
        setAdminMode(1);
        closeView();
    }

    const handleDeleteSelf = async (password: string) => {
        try {
            const resp = await deleteUser(user.value.username, password);
            if (resp.Success) {
                setPopupMessage(t("notification.success"));
                loggedOut();
                setNewPassword("");
                setNewPassword2("");
                removeHighlights();
            } else {
                setPopupMessage(serverErrorText(t, resp));
            }
            setPassword("");
            setShowDeleteDialog(false);
        } catch (error: unknown) {
            handleRequestError(error, { Password: "confirm-delete-password" }, () => showError(requestErrorText(t, error)));
            return;
        }
        setShowPopup(true);
    }

    const handleCloseConfirm = () => {
        setShowPopup(false);
        if (user.value.username == "") {
            handleClose();
        }
    }

    const handleCloseCard = () => {
        selectedReservation.value = "none";
        if (user.value.username == "") {
            handleClose();
        }
    }

    const amendReservationHandler = async (
        reservationID: string,
        email: string,
        size: number,
        eventID: string,
        timeslot: number) => {
        clearValidationFields(["reservation-size", "reserve-email"]);
        if (size < MIN_PARTY_SIZE || size > MAX_PARTY_SIZE) {
            markFields(["reservation-size"]);
            setPopupMessage(t("error.invalid size", {
                min: String(MIN_PARTY_SIZE),
                max: String(MAX_PARTY_SIZE),
            }));
            setShowPopup(true);
            return;
        }
        try {
            const reservation = await amendReservation(reservationID, email, size, eventID, timeslot);
            if (reservation.Error != "" ) {
                setPopupMessage(serverErrorText(t, reservation));
            } else {
                setPopupMessage(t("notification.success"));
                requestRefresh();
                await updateReservationsHandler();
            }
            selectedReservation.value = "none";
        } catch (error: unknown) {
            handleRequestError(error, { Size: "reservation-size", User: "reserve-email" }, () => {
                showError(requestErrorText(t, error));
            });
            return;
        }
        setShowPopup(true);
    }

    const cancelReservationHandler = async (reservationID: string, email: string, eventID: string, timeslot: number) => {
        try {
            const reservation = await cancelReservation(reservationID, email, eventID, timeslot);
            if (reservation.Error != "" ) {
                setPopupMessage(serverErrorText(t, reservation));
            } else {
                setReservations(current => current.filter(item => item.Id != reservationID));
                setPopupMessage(t("notification.success"));
                requestRefresh();
                await updateReservationsHandler();
            }
            selectedReservation.value = "none";
        } catch (error: unknown) {
            setPopupMessage(requestErrorText(t, error));
            console.warn(requestErrorMessage(error));
        }
        setShowPopup(true);
    }

    const handlePasswordChange = async () => {
        if (user.value.username == undefined) {
            return;
        }
        if (newPassword != newPassword2) {
            markFields(["new-password", "new-password2"]);
            setPassword("");
            return;
        }
        removeHighlights();
        try {
            const resp = await editPassword(user.value.username, password, newPassword);
            if (resp.Success) {
                passwordChosen();
                setPassword("");
                setNewPassword("");
                setNewPassword2("");
                setPopupMessage(t("notification.success"));
            } else {
                markFields(passwordFields);
                setPopupMessage(serverErrorText(t, resp));
            }
        } catch (error: unknown) {
            handleRequestError(error, {
                Password: "current-password",
                NewPassword: ["new-password", "new-password2"],
            }, () => showError(requestErrorText(t, error)));
            return;
        }
        setShowPopup(true);
    }

    const handleUserList = () => {
        selectEvent("none", "account");
        setAdminMode(2);
    };

    const handleSystemSettings = () => {
        selectEvent("none", "account");
        setAdminMode(3);
    };

    const isVisible = (show: Signal) => {
        const visible = ["account", "inspect"].includes(show.value.view);
        return visible;
    }

    return (
        <Frame className="details, inner-frame" hidden={!isVisible(show)}>
            <div className="header-container">
                <h3>{ user.value.username }</h3>
                <button onClick={handleClose} >{t("common.close")}</button>
            </div>

            {/* A temporary account's expiry and conversion, shown on every tab */}
            { user.value.temporary &&
            <MakePermanentAccount
                username={user.value.username}
                temporary={user.value.temporary}
                onMessage={showError}
            />
            }

            {/* Buttons */}

            <div id='top-tabs' className='tabs' role='tablist'>
                <button
                    role='tab'
                    aria-selected={mode==0}
                    onClick={()=> setMode(0) }
                    className={mode==0 ? 'selected' : ''}>
                    {t("tools.reservations")}
                </button>
                <button
                    role='tab'
                    aria-selected={mode==1}
                    onClick={()=> setMode(1) }
                    className={mode==1 ? 'selected' : ''}>
                    {t("tools.edit account")}
                </button>
                <button
                    role='tab'
                    aria-selected={mode==2}
                    onClick={()=> setMode(2) }
                    className={mode==2 ? 'selected' : ''}
                    hidden={user.value.role != "admin" && user.value.role != "staff"}>
                    {t("tools.admin tools")}
                </button>
            </div>

            {/* Views */}

            <Frame className='tab-panel' hidden={mode == 2}>

                <div hidden={mode != 0}>
                    <h3>{t("tools.reservations")}</h3>
                    <ReservationsList
                        reservations={reservations}
                        selected={selectedReservation}
                        update={updateReservationsHandler} />
                </div>

                <div hidden={mode != 1} id='account-editor' className='grid account-tab'>
                    <label id='password-label' htmlFor="password">{t("user.current-password")}:</label>
                    <input
                        type="password"
                        id="current-password"
                        className='password'
                        value={password}
                        onChange={e => setPassword(e.target.value)}
                        maxLength={MAX_PASSWORD_LENGTH}
                        required
                    />
                    <label id='new-pass-label' htmlFor="password">{t("user.new-password")}:</label>
                    <input
                        type="password"
                        id="new-password"
                        className='password'
                        value={newPassword}
                        onChange={e => setNewPassword(e.target.value)}
                        maxLength={MAX_PASSWORD_LENGTH}
                    />
                    <label id='password-confirm-label' htmlFor="password-confirm">{t("user.confirm-password")}:</label>
                    <input
                        type="password"
                        id="new-password2"
                        value={newPassword2}
                        onChange={e => setNewPassword2(e.target.value)}
                        maxLength={MAX_PASSWORD_LENGTH}
                    />
                    <button
                        id={"delete-account"}
                        className="red-button"
                        onClick={ ()=>setShowDeleteDialog(true) }
                        >{t("user.delete account")}</button>
                    <button
                        id={"apply-button"}
                        className='selected'
                        onClick={ handlePasswordChange }
                        >{t("common.apply")}</button>
                </div>
            </Frame>

            <Suspense fallback={<Spinner />}>
                {["admin", "staff"].includes(user.value.role) &&
                <Frame className='collapsed-frame tab-panel' hidden={mode != 2}>
                    <div hidden={mode != 2} className='tabs' role='tablist'>
                        <button
                            id={"search-reservations"}
                            role='tab'
                            aria-selected={adminMode==1}
                            onClick={ handleEnableInspector }
                            className={adminMode==1 ? 'selected' : ''}
                            >{t("tools.reservations")}</button>
                        <button
                            id={"users-reservations"}
                            role='tab'
                            aria-selected={adminMode==2}
                            hidden={ user.value.role != "admin" }
                            onClick={ handleUserList }
                            className={adminMode==2 ? 'selected' : ''}
                            >{t("tools.all users")}</button>
                        {user.value.role == "admin" &&
                        <button
                            id={"system-settings-tab"}
                            role='tab'
                            aria-selected={adminMode==3}
                            onClick={ handleSystemSettings }
                            className={adminMode==3 ? 'selected' : ''}
                            >{t("tools.system settings")}</button>
                        }
                    </div>

                    <div hidden={adminMode != 1}>
                        <Inspector show={show} hidden={show.value.view != "inspect"} />
                    </div>

                    <div hidden={adminMode != 2}>
                        <UserListView active={adminMode === 2} setShowPopup={setShowPopup} setPopupMessage={setPopupMessage} />
                    </div>

                    {user.value.role == "admin" &&
                    <div hidden={adminMode != 3}>
                        <SystemSettings active={adminMode === 3} setShowPopup={setShowPopup} setPopupMessage={setPopupMessage} />
                    </div>
                    }
                </Frame>
                }
            </Suspense>

            <ConfirmDeleteDialog
                hidden={!showDeleteDialog}
                userName={user.value.username}
                onConfirmDelete={handleDeleteSelf}
                onCancel={ ()=>setShowDeleteDialog(false) }
            />

            <Popup children={ popupMessage } show={ showPopup } onHide={ handleCloseConfirm } />
            <ReservationCard
                reservation={renderReservationCard(reservations)}
                email={user.value.username}
                show={selectedReservation.value != "none"}
                onHide={ handleCloseCard }
                onEdit={ amendReservationHandler }
                onCancel={ cancelReservationHandler }
            />
        </Frame>
    )
}

export default UserForm;





function renderReservationCard(reservations: Array<ReservationResponse>): ReservationResponse {
    let reservation = {} as ReservationResponse;
    for (const res of reservations) {
        if (res.EventID == selectedReservation.value) {
            reservation = res;
            break;
        }
    }
    return reservation;
}
