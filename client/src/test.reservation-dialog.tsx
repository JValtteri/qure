/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('./api/api', () => ({
    deleteEvent: jest.fn(),
    fetchEvent: jest.fn(),
    listReservations: jest.fn(() => Promise.resolve([])),
    makeReservation: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

// marked ships an ESM build that Jest cannot require.
jest.mock('./components/MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import { fetchEvent, makeReservation, type EventResponse, type ReservationResponse } from './api/api';
import DetailCard from './components/DetailCard/DetailCard';
import ReservationCard from './components/ReservationCard/ReservationCard';
import ReservationForm from './components/ReservationForm/ReservationForm';
import {
    loggedOut,
    loginSucceeded,
    requestRefresh,
    requestedUpdate,
    resetAppState,
    selectEvent,
    show,
    user,
} from './state/appState';

const fetchEventMock = jest.mocked(fetchEvent);
const makeReservationMock = jest.mocked(makeReservation);

const slotTime = 4102444800; // 2100-01-01, safely in the future

function event(reserved: number): EventResponse {
    return {
        ID: 1,
        Name: 'Test event',
        ShortDescription: 'Short description',
        LongDescription: 'Detailed description',
        Draft: false,
        DtStart: slotTime,
        DtEnd: slotTime + 3600,
        StaffSlots: 99,
        Staff: 0,
        Timeslots: {
            [slotTime]: { Size: 10, Reserved: reserved },
        },
    };
}

function reservation(overrides: Partial<ReservationResponse> = {}): ReservationResponse {
    return {
        Id: 'reservation-1',
        EventID: '1',
        ClientID: 'client-1',
        Size: 2,
        Confirmed: 2,
        Timeslot: slotTime,
        Expiration: slotTime,
        Error: '',
        Event: {
            ID: 1,
            Name: 'Test event',
            DtStart: slotTime,
            DtEnd: slotTime + 3600,
        },
        ...overrides,
    };
}

function renderReservationForm(loggedIn: boolean) {
    act(() => {
        if (loggedIn) {
            loginSucceeded('user@example.com', 'user');
        } else {
            loggedOut();
        }
    });

    const showDialog = true;
    const onClose = jest.fn();
    render(
        <ReservationForm
            showDialog={showDialog}
            eventID="1"
            timeslots={new Map([[slotTime, { Size: 10, Reserved: 0 }]])}
            user={user}
            onClose={onClose}
        />
    );
    return { showDialog, onClose };
}

function selectFirstSlot() {
    fireEvent.click(document.querySelector('.timeslot-list-card') as HTMLElement);
}

describe('reservation dialog flow', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test('submitting a reservation keeps the dialog open and requests a slot refresh', async () => {
        makeReservationMock.mockResolvedValue(reservation());
        const { onClose } = renderReservationForm(true);
        const refreshBefore = requestedUpdate.value;

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));

        await waitFor(() => {
            expect(makeReservationMock).toHaveBeenCalledWith(
                'user@example.com',
                2,
                '1',
                slotTime
            );
        });
        expect(await screen.findByText('notification.reservation successfull')).toBeInTheDocument();
        expect(onClose).not.toHaveBeenCalled();
        expect(screen.getByRole('button', { name: 'event.reserve' })).toBeVisible();
        expect(requestedUpdate.value).toBe(!refreshBefore);
    });

    test('Esc closes the dialog and requests a slot refresh', () => {
        const { onClose } = renderReservationForm(true);
        const refreshBefore = requestedUpdate.value;

        fireEvent.keyDown(document, { key: 'Escape' });

        expect(onClose).toHaveBeenCalledTimes(1);
        expect(requestedUpdate.value).toBe(!refreshBefore);
    });

    test('Esc closes a confirmation over the dialog before the dialog itself', async () => {
        makeReservationMock.mockResolvedValue(reservation());
        const { onClose } = renderReservationForm(true);

        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));
        expect(await screen.findByText('notification.reservation successfull')).toBeVisible();

        fireEvent.keyDown(document, { key: 'Escape' });
        expect(screen.queryByText('notification.reservation successfull')).not.toBeVisible();
        expect(onClose).not.toHaveBeenCalled();

        fireEvent.keyDown(document, { key: 'Escape' });
        expect(onClose).toHaveBeenCalledTimes(1);
    });

    test('closing the dialog closes it and requests a slot refresh', () => {
        const { onClose } = renderReservationForm(true);
        const refreshBefore = requestedUpdate.value;

        fireEvent.click(screen.getByRole('button', { name: 'common.close' }));

        expect(onClose).toHaveBeenCalledTimes(1);
        expect(requestedUpdate.value).toBe(!refreshBefore);
    });

    test('opening the dialog moves focus into it so it is scrolled into view', () => {
        const onClose = jest.fn();
        const timeslots = new Map([[slotTime, { Size: 10, Reserved: 0 }]]);
        const { rerender } = render(
            <ReservationForm showDialog={false} eventID="1" timeslots={timeslots} user={user} onClose={onClose} />
        );
        expect(screen.getByRole('button', { name: 'common.close', hidden: true })).not.toHaveFocus();

        rerender(
            <ReservationForm showDialog={true} eventID="1" timeslots={timeslots} user={user} onClose={onClose} />
        );

        expect(screen.getByRole('button', { name: 'common.close' })).toHaveFocus();
    });

    test('auth identity changes reset the email draft but keep size, policy and confirmation', () => {
        renderReservationForm(false);

        selectFirstSlot();
        const email = screen.getByLabelText('user.email') as HTMLInputElement;
        fireEvent.change(email, { target: { value: 'bad@example' } });
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '3' },
        });
        fireEvent.click(screen.getByRole('checkbox'));

        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));
        expect(screen.getByText('error.missing email')).toBeInTheDocument();

        act(() => {
            loginSucceeded('user@example.com', 'user');
        });

        const loggedInEmail = screen.getByLabelText('user.email') as HTMLInputElement;
        expect(loggedInEmail).toHaveValue('user@example.com');
        expect(loggedInEmail).toBeDisabled();
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(3);
        expect(document.querySelector<HTMLInputElement>('#gdpr-accept')?.checked).toBe(true);
        expect(screen.getByText('error.missing email')).toBeInTheDocument();

        act(() => {
            loggedOut();
        });

        expect(screen.getByLabelText('user.email')).toHaveValue('');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(3);
        expect(document.querySelector<HTMLInputElement>('#gdpr-accept')?.checked).toBe(true);
        expect(screen.getByText('error.missing email')).toBeInTheDocument();
    });

    test('a submitted reservation refreshes the displayed slot counts without a reload', async () => {
        fetchEventMock
            .mockResolvedValueOnce(event(0))
            .mockResolvedValueOnce(event(2));
        makeReservationMock.mockResolvedValue(reservation());

        act(() => {
            loginSucceeded('user@example.com', 'user');
            selectEvent('1');
        });

        render(<DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />);
        expect((await screen.findAllByText(/Test event/)).length).toBeGreaterThan(0);
        expect(screen.getByText('10 / 10')).toBeInTheDocument();

        fireEvent.click(screen.getByRole('button', { name: 'event.reserve' }));
        selectFirstSlot();
        fireEvent.change(screen.getByLabelText('event.reservation size'), {
            target: { value: '2' },
        });

        const reserveButtons = screen.getAllByRole('button', { name: 'event.reserve' });
        fireEvent.click(reserveButtons[reserveButtons.length - 1]);

        await waitFor(() => expect(fetchEventMock).toHaveBeenCalledTimes(2));
        expect(await screen.findByText('8 / 10')).toBeInTheDocument();
    });

    test('a refresh request refetches the event details', async () => {
        fetchEventMock
            .mockResolvedValueOnce(event(0))
            .mockResolvedValueOnce(event(2));

        act(() => {
            loginSucceeded('user@example.com', 'user');
            selectEvent('1');
        });

        render(<DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />);
        expect(await screen.findByText('10 / 10')).toHaveClass('free-count-plenty');
        expect(document.querySelector('.detail-footer')).toHaveTextContent(/event\.free:\s*10 \/ 10/);

        act(() => {
            requestRefresh();
        });

        expect(await screen.findByText('8 / 10')).toBeInTheDocument();
    });
});

describe('reservation size drafts', () => {
    test('reset only when the reservation identity or open state changes', () => {
        const first = reservation({ Id: 'first', Size: 2 });
        const second = reservation({ Id: 'second', Size: 4 });
        const onHide = jest.fn();
        const onEdit = jest.fn();
        const onCancel = jest.fn();

        const renderCard = (reservation: ReservationResponse, show: boolean) => (
            <ReservationCard
                reservation={reservation}
                email="user@example.com"
                show={show}
                onHide={onHide}
                onEdit={onEdit}
                onCancel={onCancel}
            />
        );
        const sizeInput = () => document.querySelector('.small-input') as HTMLInputElement;

        const { rerender } = render(renderCard(first, true));
        fireEvent.click(screen.getByRole('button', { name: 'common.edit' }));
        fireEvent.change(sizeInput(), { target: { value: '5' } });
        expect(sizeInput()).toHaveValue(5);

        rerender(renderCard(first, true));
        expect(sizeInput()).toHaveValue(5);

        rerender(renderCard(second, true));
        expect(sizeInput()).toHaveValue(4);

        fireEvent.click(screen.getByRole('button', { name: 'common.edit' }));
        fireEvent.change(sizeInput(), { target: { value: '6' } });
        rerender(renderCard(second, true));
        expect(sizeInput()).toHaveValue(6);

        rerender(renderCard(second, false));
        rerender(renderCard(second, true));
        expect(sizeInput()).toHaveValue(4);
    });
});
