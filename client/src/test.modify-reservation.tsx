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
    listReservations: jest.fn(),
    makeReservation: jest.fn(),
    amendReservation: jest.fn(),
    cancelReservation: jest.fn(),
    fetchPublicSettings: jest.fn(),
}));

// The key, plus the time parameter when there is one, so popups show which timeslot they confirm.
jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({
        t: (key: string, params?: Record<string, string>) => params?.time ? `${key} [${params.time}]` : key,
    }),
}));

// marked ships an ESM build that Jest cannot require.
jest.mock('./components/MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import {
    amendReservation,
    cancelReservation,
    fetchEvent,
    fetchPublicSettings,
    listReservations,
    makeReservation,
    type EventResponse,
    type ReservationResponse,
} from './api/api';
import DetailCard from './components/DetailCard/DetailCard';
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
import { posixToDateAndTime, posixToTime } from './utils/utils';

const fetchEventMock = jest.mocked(fetchEvent);
const listReservationsMock = jest.mocked(listReservations);
const makeReservationMock = jest.mocked(makeReservation);
const amendReservationMock = jest.mocked(amendReservation);
const cancelReservationMock = jest.mocked(cancelReservation);
const fetchPublicSettingsMock = jest.mocked(fetchPublicSettings);

const slotA = 4102444800; // 2100-01-01, safely in the future
const slotB = slotA + 3600;
const slotC = slotA + 7200;

function event(): EventResponse {
    return {
        ID: 1,
        Name: 'Test event',
        ShortDescription: 'Short description',
        LongDescription: 'Detailed description',
        Draft: false,
        DtStart: slotA,
        DtEnd: slotC + 3600,
        StaffSlots: 99,
        Staff: 0,
        Timeslots: {
            [slotA]: { Size: 10, Reserved: 2 },
            [slotB]: { Size: 10, Reserved: 4 },
            [slotC]: { Size: 10, Reserved: 0 },
        },
    };
}

function reservation(overrides: Partial<ReservationResponse> = {}): ReservationResponse {
    return {
        Id: 'reservation-a',
        EventID: '1',
        ClientID: 'client-1',
        Size: 2,
        Confirmed: 2,
        Timeslot: slotA,
        Expiration: slotA,
        Error: '',
        Event: { ID: 1, Name: 'Test event', DtStart: slotA, DtEnd: slotC + 3600 },
        ...overrides,
    };
}

const otherEventReservation = reservation({ Id: 'other', EventID: '2', Timeslot: slotC });

async function renderDetails(loggedIn = true) {
    act(() => {
        if (loggedIn) {
            loginSucceeded('user@example.com', 'user');
        }
        selectEvent('1');
    });
    render(<DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />);
    expect((await screen.findAllByText(/Test event/)).length).toBeGreaterThan(0);
}

function mainButton(): HTMLElement {
    return document.querySelector('.detail-footer button') as HTMLElement;
}

function slotCard(time: number): HTMLElement {
    return screen.getByText(posixToTime(time)).closest('.timeslot-list-card') as HTMLElement;
}

describe('modify reservation from the event page', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        fetchEventMock.mockResolvedValue(event());
        listReservationsMock.mockResolvedValue([]);
        fetchPublicSettingsMock.mockResolvedValue({ TimeslotIncrementMinutes: 20, MaxSeatsPerUser: 0 });
    });

    test('a user without a reservation in the event sees Reserve', async () => {
        listReservationsMock.mockResolvedValue([otherEventReservation]);
        await renderDetails();
        await waitFor(() => expect(listReservationsMock).toHaveBeenCalled());
        expect(mainButton()).toHaveTextContent('event.reserve');
    });

    test('a user with a reservation in the event sees Modify reservation', async () => {
        listReservationsMock.mockResolvedValue([otherEventReservation, reservation()]);
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));
    });

    test('an anonymous visitor sees Reserve and no reservations are requested', async () => {
        await renderDetails(false);
        expect(mainButton()).toHaveTextContent('event.reserve');
        expect(listReservationsMock).not.toHaveBeenCalled();
    });

    test('the label follows booking, cancelling, login and logout', async () => {
        await renderDetails(false);
        expect(mainButton()).toHaveTextContent('event.reserve');

        // Login with an existing reservation in the event.
        listReservationsMock.mockResolvedValue([reservation()]);
        act(() => loginSucceeded('user@example.com', 'user'));
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        // Logout drops back to Reserve.
        act(() => {
            loggedOut();
            selectEvent('1');
        });
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.reserve'));

        // Login without a reservation, then a booking refreshes the page.
        listReservationsMock.mockResolvedValue([]);
        act(() => loginSucceeded('user@example.com', 'user'));
        await waitFor(() => expect(listReservationsMock).toHaveBeenCalledTimes(2));
        expect(mainButton()).toHaveTextContent('event.reserve');

        listReservationsMock.mockResolvedValue([reservation()]);
        act(() => requestRefresh());
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        // Cancelling the reservation elsewhere also requests a refresh.
        listReservationsMock.mockResolvedValue([]);
        act(() => requestRefresh());
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.reserve'));
    });

    test('the form pre-selects and highlights the reservation and pre-fills its size', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 3 })]);
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());

        expect(slotCard(slotA)).toHaveClass('selected');
        expect(slotCard(slotA)).toHaveClass('own-reservation');
        expect(slotCard(slotA)).toHaveTextContent('event.your reservation');
        expect(slotCard(slotB)).not.toHaveClass('own-reservation');
        expect(slotCard(slotB)).not.toHaveClass('selected');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(3);
        expect(screen.getByRole('button', { name: 'event.confirm changes' })).toBeInTheDocument();
    });

    test('confirming changes amends the existing reservation and never books a new one', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        amendReservationMock.mockResolvedValue(reservation({ Size: 4, Confirmed: 4 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '4' } });
        fireEvent.click(screen.getByRole('button', { name: 'event.confirm changes' }));

        await waitFor(() => expect(amendReservationMock).toHaveBeenCalledWith(
            'reservation-a', 'user@example.com', 4, '1', slotA,
        ));
        expect(makeReservationMock).not.toHaveBeenCalled();
        expect(await screen.findByText('notification.reservation modified')).toBeInTheDocument();
        expect(screen.queryByText('notification.reservation successfull')).not.toBeInTheDocument();
    });

    test('a partly queued modification is worded as a modification', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        amendReservationMock.mockResolvedValue(reservation({ Size: 9, Confirmed: 8 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '9' } });
        fireEvent.click(screen.getByRole('button', { name: 'event.confirm changes' }));

        expect(await screen.findByText('notification.modified queue')).toBeInTheDocument();
        expect(screen.getByText(`notification.modified partial [${posixToDateAndTime(slotA)}]`)).toBeInTheDocument();
        expect(screen.queryByText('notification.queue')).not.toBeInTheDocument();
    });

    test('picking a slot without a reservation books a new reservation there and keeps the existing one', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        makeReservationMock.mockResolvedValue(reservation({ Id: 'reservation-c', Timeslot: slotC, Size: 3, Confirmed: 3 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        fireEvent.click(slotCard(slotC));
        expect(slotCard(slotC)).toHaveClass('selected');
        expect(slotCard(slotA)).not.toHaveClass('selected');
        expect(slotCard(slotA)).toHaveClass('own-reservation');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(0);
        expect(screen.queryByRole('button', { name: 'event.confirm changes' })).not.toBeInTheDocument();
        expect(screen.queryByRole('button', { name: 'event.cancel reservation' })).not.toBeInTheDocument();

        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '3' } });
        const reserveButtons = screen.getAllByRole('button', { name: 'event.reserve' });
        fireEvent.click(reserveButtons[reserveButtons.length - 1]);

        await waitFor(() => expect(makeReservationMock).toHaveBeenCalledWith('user@example.com', 3, '1', slotC));
        expect(amendReservationMock).not.toHaveBeenCalled();
        expect(await screen.findByText('notification.reservation successfull')).toBeInTheDocument();
    });

    test('after a new booking the open form stays on the new reservation', async () => {
        const booked = reservation({ Id: 'reservation-c', Timeslot: slotC, Size: 3, Confirmed: 3 });
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        makeReservationMock.mockResolvedValue(booked);
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        fireEvent.click(slotCard(slotC));
        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '3' } });
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 }), booked]);
        const reserveButtons = screen.getAllByRole('button', { name: 'event.reserve' });
        fireEvent.click(reserveButtons[reserveButtons.length - 1]);

        expect(await screen.findByText('notification.reservation successfull')).toBeInTheDocument();
        expect(await screen.findByRole('button', { name: 'event.confirm changes' })).toBeVisible();
        expect(slotCard(slotC)).toHaveClass('own-reservation');
        expect(slotCard(slotC)).toHaveClass('selected');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(3);
    });

    test('picking the own slot again returns to modifying it', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        fireEvent.click(slotCard(slotC));
        fireEvent.click(slotCard(slotA));
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(2);
        expect(screen.getByRole('button', { name: 'event.confirm changes' })).toBeInTheDocument();
    });

    test('the cancel reservation button cancels the selected reservation', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        cancelReservationMock.mockResolvedValue(reservation({ Size: 0 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        const cancelButton = screen.getByRole('button', { name: 'event.cancel reservation' });
        expect(cancelButton).toHaveClass('red-button');
        fireEvent.click(cancelButton);

        await waitFor(() => expect(cancelReservationMock).toHaveBeenCalledWith(
            'reservation-a', 'user@example.com', '1', slotA,
        ));
        expect(await screen.findByText('notification.reservation cancelled')).toBeInTheDocument();
        expect(amendReservationMock).not.toHaveBeenCalled();
    });

    test('cancelling the last reservation clears its highlight and the cancel button', async () => {
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 })]);
        cancelReservationMock.mockResolvedValue(reservation({ Size: 0 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        expect(slotCard(slotA)).toHaveClass('own-reservation');

        listReservationsMock.mockResolvedValue([]);
        const callsBefore = listReservationsMock.mock.calls.length;
        fireEvent.click(screen.getByRole('button', { name: 'event.cancel reservation' }));
        expect(await screen.findByText('notification.reservation cancelled')).toBeInTheDocument();
        await waitFor(() => expect(listReservationsMock.mock.calls.length).toBeGreaterThan(callsBefore));

        await waitFor(() => expect(slotCard(slotA)).not.toHaveClass('own-reservation'));
        expect(screen.queryByRole('button', { name: 'event.cancel reservation' })).not.toBeInTheDocument();
        expect(mainButton()).toHaveTextContent('event.reserve');
    });

    test('the size field allows at most the seats left in the allowance', async () => {
        fetchPublicSettingsMock.mockResolvedValue({ TimeslotIncrementMinutes: 20, MaxSeatsPerUser: 10 });
        listReservationsMock.mockResolvedValue([reservation({ Size: 2 }), reservation({ Id: 'other', EventID: '2', Size: 5 })]);
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        // Modifying: the other reservations hold 5 seats, so this one may have 5.
        await waitFor(() => expect(screen.getByLabelText('event.reservation size')).toHaveAttribute('max', '5'));
        // A new booking: 7 seats are held, so 3 are left.
        fireEvent.click(slotCard(slotC));
        expect(screen.getByLabelText('event.reservation size')).toHaveAttribute('max', '3');

        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '4' } });
        const reserveButtons = screen.getAllByRole('button', { name: 'event.reserve' });
        fireEvent.click(reserveButtons[reserveButtons.length - 1]);
        await waitFor(() => expect(screen.getAllByText('event.seat limit')).toHaveLength(2));
        expect(makeReservationMock).not.toHaveBeenCalled();
    });

    test('with several reservations each is highlighted, the first is pre-selected, and picking another switches to it', async () => {
        listReservationsMock.mockResolvedValue([
            reservation({ Id: 'reservation-a', Timeslot: slotA, Size: 2 }),
            otherEventReservation,
            reservation({ Id: 'reservation-b', Timeslot: slotB, Size: 5 }),
        ]);
        amendReservationMock.mockResolvedValue(reservation({ Id: 'reservation-b', Timeslot: slotB, Size: 6, Confirmed: 6 }));
        await renderDetails();
        await waitFor(() => expect(mainButton()).toHaveTextContent('event.modify reservation'));

        fireEvent.click(mainButton());
        expect(slotCard(slotA)).toHaveClass('own-reservation');
        expect(slotCard(slotB)).toHaveClass('own-reservation');
        expect(slotCard(slotC)).not.toHaveClass('own-reservation');
        expect(slotCard(slotA)).toHaveClass('selected');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(2);

        fireEvent.click(slotCard(slotB));
        expect(slotCard(slotB)).toHaveClass('selected');
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(5);

        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '6' } });
        fireEvent.click(screen.getByRole('button', { name: 'event.confirm changes' }));
        await waitFor(() => expect(amendReservationMock).toHaveBeenCalledWith(
            'reservation-b', 'user@example.com', 6, '1', slotB,
        ));
        expect(makeReservationMock).not.toHaveBeenCalled();
    });

    test('a user without a reservation in the event gets the unchanged Reserve flow', async () => {
        makeReservationMock.mockResolvedValue(reservation());
        await renderDetails();
        await waitFor(() => expect(listReservationsMock).toHaveBeenCalled());

        fireEvent.click(mainButton());
        expect(document.querySelector('.own-reservation')).toBeNull();
        expect(document.querySelector('.timeslot-list-card.selected')).toBeNull();
        expect(screen.getByLabelText('event.reservation size')).toHaveValue(0);

        fireEvent.click(slotCard(slotA));
        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '2' } });
        const reserveButtons = screen.getAllByRole('button', { name: 'event.reserve' });
        fireEvent.click(reserveButtons[reserveButtons.length - 1]);

        await waitFor(() => expect(makeReservationMock).toHaveBeenCalledWith('user@example.com', 2, '1', slotA));
        expect(amendReservationMock).not.toHaveBeenCalled();
        expect(await screen.findByText('notification.reservation successfull')).toBeInTheDocument();
    });
});
