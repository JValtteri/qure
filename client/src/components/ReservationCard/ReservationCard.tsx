import "./ReservationCard.css"

import { useState } from 'react';
import { useSignals } from "@preact/signals-react/runtime";

import type { ReservationResponse } from '../../api/api';
import { posixToDateAndTime, isPast } from '../../utils/utils';
import { useTranslation } from '../../context/useTranslation';
import { MAX_PARTY_SIZE, MIN_PARTY_SIZE } from '../../api/inputLimits';
import { clearValidationFields } from '../../api/fieldErrors';

import Dialog from "../common/Dialog/Dialog";

interface Props {
    reservation: ReservationResponse;
    className?: string;
    email: string
    show: boolean;
    onHide: ()=>void;
    onEdit: (reservationID: string, email: string, size: number, eventID: string, timeslot: number)=>void;
    onCancel: (reservationID: string, email: string, eventID: string, timeslot: number)=>void;
}

function ReservationCard(props: Props) {
    // Remount the draft when the displayed reservation or the open state changes.
    return (
        <ReservationCardContent
            key={`${props.reservation.Id}:${props.show}`}
            {...props}
        />
    );
}

function ReservationCardContent({reservation, className, email, show, onHide, onEdit, onCancel}: Props) {
    useSignals();
    const {t} = useTranslation();

    const [size, setSize] = useState(reservation.Size);
    const [editing, setEditing] = useState(false);

    const inPast = isPast(reservation.Timeslot);
    return (
        <Dialog hidden={!show} className={className}>
            <div className="main-text">
                <div>
                    <img src={ './logo.png' } fetchPriority='low' />
                    <h2 className='centered'>{t("event.reservation").toUpperCase()}</h2>
                    <pre className='centered'>#{reservation.Id}</pre>
                    <hr className='thin-hr'></hr>
                    <h3 className='centered'>{reservation.Event ? reservation.Event.Name : ""}</h3>
                    <p className='centered'>{posixToDateAndTime(reservation.Timeslot)}</p>
                    <p className='centered low-profile-label'>{t("event.group-size")}:</p>
                    <p className='centered big-number'>
                        <b hidden={editing}>{reservation.Confirmed}</b>
                        <input
                            hidden={!editing}
                            id="reservation-size"
                            className='small-input'
                            type="number"
                            value={size}
                            min={MIN_PARTY_SIZE}
                            max={MAX_PARTY_SIZE}
                            step={1}
                            onChange={e => {
                                clearValidationFields(["reservation-size"]);
                                setSize(Number(e.target.value));
                            }}
                        />
                    </p>
                </div>
            </div>
            <div className="buttons-center">
                <button
                    className="centered-button"
                    id="ok"
                    onClick={ () => {
                        setEditing(false)
                        onHide()
                        }
                    }>
                        { editing ? t("common.back") : t("common.ok") }
                </button>
                <button
                    hidden={inPast || editing}
                    className="centered-button"
                    onClick={ () => setEditing(true) }>
                        {t("common.edit")}
                </button>
                <button
                    hidden={!editing}
                    className="centered-button"
                    onClick={ () => {
                        setEditing(false)
                        onEdit(reservation.Id, email, size, reservation.EventID, reservation.Timeslot)
                    }
                }>
                        {t("common.apply")}
                </button>
                <button
                    hidden={!editing}
                    className="centered-button red-button"
                    onClick={ () => onCancel(reservation.Id, email, reservation.EventID, reservation.Timeslot) }>
                        {t("common.delete")}
                </button>
            </div>
        </Dialog>
    )
}

export default ReservationCard
