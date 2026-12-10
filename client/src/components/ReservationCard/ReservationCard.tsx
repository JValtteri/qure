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
    /** Shows a masked owner email line. Called when the address is revealed; resolves to it, or null on failure. */
    onRevealEmail?: (reservationID: string)=>Promise<string | null>;
    /** DOM id of the size input. Must differ between cards rendered at the same time. */
    sizeInputId?: string;
}

const MASKED_EMAIL = "••••••••••••";

function ReservationCard(props: Props) {
    // Remount the draft when the displayed reservation or the open state changes.
    return (
        <ReservationCardContent
            key={`${props.reservation.Id}:${props.show}`}
            {...props}
        />
    );
}

function ReservationCardContent({
    reservation, className, email, show, onHide, onEdit, onCancel, onRevealEmail, sizeInputId = "reservation-size",
}: Props) {
    useSignals();
    const {t} = useTranslation();

    const [size, setSize] = useState(reservation.Size);
    const [editing, setEditing] = useState(false);
    const [ownerEmail, setOwnerEmail] = useState<string | null>(null);
    const [revealing, setRevealing] = useState(false);

    const toggleEmail = async () => {
        if (ownerEmail !== null) {
            setOwnerEmail(null);
            return;
        }
        if (!onRevealEmail || revealing) {
            return;
        }
        setRevealing(true);
        try {
            setOwnerEmail(await onRevealEmail(reservation.Id));
        } finally {
            setRevealing(false);
        }
    };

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
                    {onRevealEmail && <>
                        <p className='centered low-profile-label'>{t("common.email")}:</p>
                        <p className='centered owner-email'>
                            <span id="owner-email">{ownerEmail ?? MASKED_EMAIL}</span>
                            <button
                                className="icon-button"
                                aria-label={ownerEmail === null ? t("event.show email") : t("event.hide email")}
                                aria-pressed={ownerEmail !== null}
                                disabled={revealing}
                                onClick={ () => void toggleEmail() }>
                                    <EyeIcon crossed={ownerEmail !== null} />
                            </button>
                        </p>
                    </>}
                    <p className='centered low-profile-label'>{t("event.group-size")}:</p>
                    <p className='centered big-number'>
                        <b hidden={editing}>{reservation.Confirmed}</b>
                        <input
                            hidden={!editing}
                            id={sizeInputId}
                            className='small-input'
                            type="number"
                            value={size}
                            min={MIN_PARTY_SIZE}
                            max={MAX_PARTY_SIZE}
                            step={1}
                            onChange={e => {
                                clearValidationFields([sizeInputId]);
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

function EyeIcon({crossed}: {crossed: boolean}) {
    return (
        <svg width="1.2em" height="1.2em" viewBox="0 0 24 24" fill="none" stroke="currentColor"
            strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" />
            <circle cx="12" cy="12" r="3" />
            {crossed && <line x1="2" y1="2" x2="22" y2="22" />}
        </svg>
    );
}

export default ReservationCard
