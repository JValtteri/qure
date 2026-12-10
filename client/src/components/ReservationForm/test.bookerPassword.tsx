/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    authenticate: jest.fn(),
    editPassword: jest.fn(),
    makeReservation: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

// marked ships an ESM build that Jest cannot require.
jest.mock('../MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import { authenticate, editPassword, makeReservation, type ReservationResponse } from '../../api/api';
import { ApiValidationError } from '../../api/apiError';
import ReservationForm from './ReservationForm';
import { loggedOut, loginSucceeded, resetAppState, user } from '../../state/appState';

const api = {
    authenticate: jest.mocked(authenticate),
    editPassword: jest.mocked(editPassword),
    makeReservation: jest.mocked(makeReservation),
};

const slotTime = 4102444800; // 2100-01-01, safely in the future
const email = 'booker@example.com';
const reservationID = 'RES1234567';

function reservation(overrides: Partial<ReservationResponse> = {}): ReservationResponse {
    return {
        Id: reservationID,
        EventID: '1',
        ClientID: 'client-1',
        Size: 2,
        Confirmed: 2,
        Timeslot: slotTime,
        Expiration: slotTime,
        Error: '',
        Event: { ID: 1, Name: 'Test event', DtStart: slotTime, DtEnd: slotTime + 3600 },
        ...overrides,
    };
}

function renderForm(loggedIn: boolean) {
    act(() => {
        if (loggedIn) {
            loginSucceeded(email, 'guest');
        } else {
            loggedOut();
        }
    });
    render(
        <ReservationForm
            showDialog={true}
            eventID="1"
            timeslots={new Map([[slotTime, { Size: 10, Reserved: 0 }]])}
            user={user}
            onClose={jest.fn()}
        />
    );
}

/** Fills in and submits the booking form. */
async function submitReservation(loggedIn: boolean) {
    fireEvent.click(document.querySelector('.timeslot-list-card') as HTMLElement);
    fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '2' } });
    if (!loggedIn) {
        fireEvent.change(screen.getByLabelText('user.email'), { target: { value: email } });
        fireEvent.click(screen.getByRole('checkbox'));
    }
    fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));
    await waitFor(() => expect(api.makeReservation).toHaveBeenCalled());
}

/** Fills in and submits the booking form, then dismisses the confirmation. */
async function reserve(loggedIn: boolean) {
    await submitReservation(loggedIn);
    fireEvent.click(await screen.findByRole('button', { name: 'common.ok' }));
}

function enterNewPassword(first: string, second: string) {
    fireEvent.change(screen.getByLabelText('user.new-password:'), { target: { value: first } });
    fireEvent.change(screen.getByLabelText('user.confirm-password:'), { target: { value: second } });
    fireEvent.click(screen.getByRole('button', { name: 'common.apply' }));
}

function passwordDialogShown(): boolean {
    return screen.queryByText('user.set password info') !== null;
}

describe('anonymous booker sets a password', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        // The booking creates a session for the temporary account.
        api.authenticate.mockResolvedValue({ User: email, Role: 'guest', Authenticated: true, Error: '' });
    });

    test('a completed anonymous booking opens the dialog with the reservation ID', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        renderForm(false);

        await reserve(false);

        expect(await screen.findByText('user.set password info')).toBeInTheDocument();
        expect(screen.getByText('user.set password title')).toBeInTheDocument();
        const dialog = screen.getByText('user.set password info').closest('.dialog') as HTMLElement;
        expect(within(dialog).getByText(reservationID)).toBeVisible();
        expect(screen.getByRole('button', { name: 'user.skip' })).toBeInTheDocument();
    });

    test('a queued anonymous booking also opens the dialog', async () => {
        api.makeReservation.mockResolvedValue(reservation({ Confirmed: 1 }));
        renderForm(false);

        await reserve(false);

        expect(await screen.findByText('user.set password info')).toBeInTheDocument();
    });

    test('a failed anonymous booking does not open the dialog', async () => {
        api.makeReservation.mockResolvedValue(reservation({ Id: '', Error: 'event full', ErrorCode: 'event_full' }));
        renderForm(false);

        await reserve(false);

        expect(passwordDialogShown()).toBe(false);
    });

    test('a logged-in booking does not open the dialog', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        renderForm(true);

        await submitReservation(true);

        // Wait for the booking to complete and dismiss its confirmation: that
        // is when an anonymous booking opens the dialog.
        expect(await screen.findByText('notification.reservation successfull')).toBeVisible();
        expect(screen.getByText(reservationID)).toBeVisible();
        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));
        await waitFor(() => expect(screen.getByText('notification.reservation successfull')).not.toBeVisible());
        expect(passwordDialogShown()).toBe(false);
    });

    test('matching passwords are sent with the reservation ID as the current password', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        api.editPassword.mockResolvedValue({ Success: true, Error: '' });
        renderForm(false);
        await reserve(false);

        enterNewPassword('chosen-password', 'chosen-password');

        await waitFor(() => expect(api.editPassword).toHaveBeenCalledWith(email, reservationID, 'chosen-password'));
        await waitFor(() => expect(passwordDialogShown()).toBe(false));
        expect(screen.getByText('user.password set')).toBeInTheDocument();
    });

    test('mismatched passwords are marked and not sent', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        renderForm(false);
        await reserve(false);

        enterNewPassword('chosen-password', 'other-password');

        expect(screen.getByLabelText('user.new-password:')).toHaveClass('wrong');
        expect(screen.getByLabelText('user.confirm-password:')).toHaveClass('wrong');
        expect(api.editPassword).not.toHaveBeenCalled();
        expect(passwordDialogShown()).toBe(true);
    });

    test('a password the server rejects is marked and the dialog stays open', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        api.editPassword.mockResolvedValue({
            Success: false,
            Error: 'Password length must be at least 8 characters',
            ErrorCode: 'password_too_short',
            ErrorParams: { size: '8' },
        });
        renderForm(false);
        await reserve(false);

        enterNewPassword('short', 'short');

        expect(await screen.findByText('server-error.password_too_short')).toBeInTheDocument();
        expect(screen.getByLabelText('user.new-password:')).toHaveClass('wrong');
        expect(screen.getByLabelText('user.confirm-password:')).toHaveClass('wrong');
        expect(passwordDialogShown()).toBe(true);
    });

    test('a validation error on the new password marks both fields', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        api.editPassword.mockRejectedValue(new ApiValidationError(400, 'invalid request', { NewPassword: 'too long' }));
        renderForm(false);
        await reserve(false);

        enterNewPassword('chosen-password', 'chosen-password');

        await waitFor(() => expect(screen.getByLabelText('user.new-password:')).toHaveClass('wrong'));
        expect(screen.getByLabelText('user.confirm-password:')).toHaveClass('wrong');
        expect(passwordDialogShown()).toBe(true);
    });

    test('skipping closes the dialog without changing the password', async () => {
        api.makeReservation.mockResolvedValue(reservation());
        renderForm(false);
        await reserve(false);

        fireEvent.click(screen.getByRole('button', { name: 'user.skip' }));

        expect(passwordDialogShown()).toBe(false);
        expect(api.editPassword).not.toHaveBeenCalled();
    });
});
