/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';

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

import { authenticate, makeReservation, type ReservationResponse } from '../../api/api';
import { ApiValidationError } from '../../api/apiError';
import ReservationForm from './ReservationForm';
import { loggedOut, loginSucceeded, resetAppState, user } from '../../state/appState';

const api = {
    authenticate: jest.mocked(authenticate),
    makeReservation: jest.mocked(makeReservation),
};

const slotTime = 4102444800; // 2100-01-01, safely in the future
const email = 'booker@example.com';

function failedReservation(code: string): ReservationResponse {
    return {
        Id: '',
        EventID: '1',
        ClientID: '',
        Size: 0,
        Confirmed: 0,
        Timeslot: 0,
        Expiration: 0,
        Error: 'error creating a reservation',
        ErrorCode: code,
        Event: { ID: 1, Name: 'Test event', DtStart: slotTime, DtEnd: slotTime + 3600 },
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

function submitBooking(loggedIn: boolean) {
    fireEvent.click(document.querySelector('.timeslot-list-card') as HTMLElement);
    fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '2' } });
    if (!loggedIn) {
        fireEvent.change(screen.getByLabelText('user.email'), { target: { value: email } });
        fireEvent.click(screen.getByRole('checkbox'));
    }
    fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));
}

describe('reservation failures do not reveal accounts', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        api.authenticate.mockResolvedValue({ User: '', Role: '', Authenticated: false, Error: '' });
    });

    test('a failed anonymous booking suggests logging in', async () => {
        api.makeReservation.mockResolvedValue(failedReservation('reservation_failed'));
        renderForm(false);

        submitBooking(false);

        expect(await screen.findByText('error.reservation failed anonymous')).toBeInTheDocument();
    });

    test('a failed logged-in booking shows the plain failure', async () => {
        api.makeReservation.mockResolvedValue(failedReservation('reservation_failed'));
        renderForm(true);

        submitBooking(true);

        expect(await screen.findByText('server-error.reservation_failed')).toBeInTheDocument();
        expect(screen.queryByText('error.reservation failed anonymous')).not.toBeInTheDocument();
    });

    test('a malformed email from the server marks the email field', async () => {
        api.makeReservation.mockRejectedValue(new ApiValidationError(400, 'invalid request', { User: 'invalid email' }));
        renderForm(false);

        submitBooking(false);

        await waitFor(() => expect(screen.getByLabelText('user.email')).toHaveClass('wrong'));
    });
});
