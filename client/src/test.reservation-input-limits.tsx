/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';

jest.mock('@preact/signals-core', () => jest.requireActual('../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('./api/api', () => ({
    makeReservation: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

jest.mock('./components/MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import { makeReservation } from './api/api';
import { ApiValidationError } from './api/apiError';
import ReservationForm from './components/ReservationForm/ReservationForm';
import ReservationCard from './components/ReservationCard/ReservationCard';
import { loggedOut, loginSucceeded, resetAppState, user } from './state/appState';

const makeReservationMock = jest.mocked(makeReservation);

const slotTime = 4102444800;

function renderReservationForm(loggedIn: boolean) {
    act(() => {
        if (loggedIn) {
            loginSucceeded('user@example.com', 'user');
        } else {
            loggedOut();
        }
    });

    const onClose = jest.fn();
    render(
        <ReservationForm
            showDialog={true}
            eventID="1"
            timeslots={new Map([[slotTime, { Size: 10, Reserved: 0 }]])}
            user={user}
            onClose={onClose}
        />
    );
    return { onClose };
}

function selectFirstSlot() {
    fireEvent.click(document.querySelector('.timeslot-list-card') as HTMLElement);
}

describe('reservation input limits', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test('reservation form exposes matching client-side caps', () => {
        renderReservationForm(false);

        expect(screen.getByLabelText('user.email')).toHaveAttribute('maxLength', '254');
        expect(screen.getByLabelText('event.reservation size')).toHaveAttribute('max', '100');
        expect(screen.getByLabelText('event.reservation size')).toHaveAttribute('min', '1');
    });

    test('reservation form blocks group size over the hard cap before calling API', async () => {
        renderReservationForm(true);

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '101' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));

        await waitFor(() => {
            expect(screen.getByText('error.missing size')).toBeInTheDocument();
        });
        expect(makeReservationMock).not.toHaveBeenCalled();
    });

    test('backend size validation error marks reservation size input and keeps dialog open', async () => {
        makeReservationMock.mockRejectedValue(new ApiValidationError(400, 'invalid request', { Size: 'out of range' }));
        const { onClose } = renderReservationForm(true);

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));

        await waitFor(() => {
            expect(makeReservationMock).toHaveBeenCalled();
        });
        expect(screen.getByLabelText('event.reservation size')).toHaveClass('wrong');
        expect(onClose).not.toHaveBeenCalled();
        expect(screen.queryByText('notification.reservation successfull')).not.toBeInTheDocument();
    });

    test('unmapped backend validation error falls back to popup message', async () => {
        makeReservationMock.mockRejectedValue(new ApiValidationError(400, 'invalid request', { EventID: 'bad' }, 'invalid_request'));
        const { onClose } = renderReservationForm(true);

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));

        expect(await screen.findByText('server-error.invalid_request')).toBeInTheDocument();
        expect(onClose).not.toHaveBeenCalled();
    });

    test('a failed reservation shows the translated server error code', async () => {
        makeReservationMock.mockResolvedValue({
            Id: '', EventID: '', ClientID: '', Size: 0, Confirmed: 0, Timeslot: 0, Expiration: 0, Session: '',
            Event: { ID: 0, Name: '', DtStart: 0, DtEnd: 0 },
            Error: "error creating a reservation: event doesn't exist: 17",
            ErrorCode: 'event_not_found',
        });
        renderReservationForm(true);

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));

        expect(await screen.findByText('server-error.event_not_found')).toBeInTheDocument();
        expect(screen.queryByText(/event doesn't exist/)).not.toBeInTheDocument();
    });

    test('reservation card edit size input exposes matching cap', () => {
        render(
            <ReservationCard
                reservation={{
                    Id: 'r1',
                    EventID: '1',
                    ClientID: 'c1',
                    Size: 2,
                    Confirmed: 2,
                    Timeslot: slotTime,
                    Expiration: slotTime,
                    Error: '',
                    Session: '',
                    Event: { ID: 1, Name: 'Test', DtStart: slotTime, DtEnd: slotTime + 3600 },
                }}
                email="user@example.com"
                show={true}
                onHide={() => {}}
                onEdit={() => {}}
                onCancel={() => {}}
            />
        );

        const input = document.getElementById('reservation-size');
        expect(input).not.toBeNull();
        expect(input).toHaveAttribute('max', '100');
        expect(input).toHaveAttribute('min', '1');
    });
});
