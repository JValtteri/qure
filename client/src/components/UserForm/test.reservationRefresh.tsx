import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import type { ReservationResponse } from '../../api/api';
import { listReservations, amendReservation, cancelReservation } from '../../api/api';
import { ApiError } from '../../api/apiError';
import { requestedUpdate, resetAppState } from '../../state/appState';
import UserForm from './UserForm';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    listReservations: jest.fn(),
    amendReservation: jest.fn(),
    cancelReservation: jest.fn(),
    deleteUser: jest.fn(),
    editPassword: jest.fn(),
}));

// Mock the translation hook so components can render with plain translation keys.
// Keys in this dictionary come back translated; any other key is returned as-is.
const mockTranslations: Record<string, string> = {
    'server-error.reservation_not_found': 'Varausta ei löytynyt',
    'server-error.rate_limited': 'Liian monta pyyntöä',
};
jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => mockTranslations[key] ?? key }),
}));

const api = {
    listReservations: jest.mocked(listReservations),
    amendReservation: jest.mocked(amendReservation),
    cancelReservation: jest.mocked(cancelReservation),
};

function deferred<T>() {
    let resolve!: (value: T) => void;
    let reject!: (reason: Error) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return { promise, resolve, reject };
}

function reservation(id: string, name: string): ReservationResponse {
    return {
        Id: id,
        EventID: id,
        ClientID: 'client-1',
        Size: 2,
        Confirmed: 4,
        Timeslot: 4102444800, // 2100-01-01, safely in the future
        Expiration: 4102444800,
        Error: '',
        Event: { ID: 1, Name: name, DtStart: 4102444800, DtEnd: 4102444800 },
    };
}

function renderForm() {
    const user = signal({ username: 'user@example.com', loggedIn: true, role: 'user' });
    const show = signal({ eventID: 'none', view: 'account' });
    render(<UserForm user={user} show={show} />);
    return { user, show };
}

function cardApplyButton() {
    return screen.getAllByText('common.apply').find(button => button.className == 'centered-button') as HTMLButtonElement;
}

async function openReservationEditor(item: ReservationResponse) {
    api.listReservations.mockResolvedValue([item]);
    renderForm();
    // selectedReservation is module state, so a card left open by an earlier test may also show the name.
    fireEvent.click(await screen.findByText(item.Event!.Name, { selector: '.list-card-title' }));
    fireEvent.click(screen.getByText('common.edit'));
}

describe('UserForm reservation refresh', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test('deleting a reservation removes it and refreshes the list', async () => {
        const alpha = reservation('alpha', 'Alpha Event');
        const beta = reservation('beta', 'Beta Event');
        const initialLoad = deferred<ReservationResponse[]>();
        const refreshLoad = deferred<ReservationResponse[]>();
        api.listReservations
            .mockImplementationOnce(() => initialLoad.promise)
            .mockImplementationOnce(() => refreshLoad.promise);
        api.cancelReservation.mockResolvedValue({ ...beta, Size: 0, Error: '' });

        renderForm();
        await act(async () => initialLoad.resolve([alpha, beta]));
        expect(await screen.findByText('Alpha Event')).toBeInTheDocument();
        expect(screen.getByText('Beta Event')).toBeInTheDocument();

        fireEvent.click(screen.getByText('Beta Event'));
        fireEvent.click(screen.getByText('common.edit'));
        fireEvent.click(screen.getByText('common.delete'));

        await waitFor(() => expect(screen.queryByText('Beta Event')).not.toBeInTheDocument());
        expect(requestedUpdate.value).toBe(false);

        await act(async () => refreshLoad.resolve([alpha]));
        expect(screen.getByText('Alpha Event')).toBeInTheDocument();
        expect(screen.queryByText('Beta Event')).not.toBeInTheDocument();
    });
    test('an out-of-range group size shows a translated popup', async () => {
        await openReservationEditor(reservation('alpha', 'Alpha Event'));

        fireEvent.change(document.getElementById('reservation-size')!, { target: { value: '0' } });
        fireEvent.click(cardApplyButton());

        expect(await screen.findByText('error.invalid size')).toBeInTheDocument();
        expect(api.amendReservation).not.toHaveBeenCalled();
    });

    test('an amend error popup is translated', async () => {
        const alpha = reservation('alpha', 'Alpha Event');
        api.amendReservation.mockResolvedValue({ ...alpha, Error: 'Invalid reservation ID', ErrorCode: 'reservation_not_found' });
        await openReservationEditor(alpha);

        fireEvent.click(cardApplyButton());

        expect(await screen.findByText('Varausta ei löytynyt')).toBeInTheDocument();
    });

    test('an amend request failure popup is translated', async () => {
        api.amendReservation.mockRejectedValue(new ApiError(429, 'HTTP error! Status: 429', 'rate_limited'));
        await openReservationEditor(reservation('alpha', 'Alpha Event'));

        fireEvent.click(cardApplyButton());

        expect(await screen.findByText('Liian monta pyyntöä')).toBeInTheDocument();
    });

    test('a cancel error popup is translated', async () => {
        const alpha = reservation('alpha', 'Alpha Event');
        api.cancelReservation.mockResolvedValue({ ...alpha, Error: 'Invalid reservation ID', ErrorCode: 'reservation_not_found' });
        await openReservationEditor(alpha);

        fireEvent.click(screen.getByText('common.delete'));

        expect(await screen.findByText('Varausta ei löytynyt')).toBeInTheDocument();
    });

    test('a cancel request failure popup is translated', async () => {
        api.cancelReservation.mockRejectedValue(new ApiError(429, 'HTTP error! Status: 429', 'rate_limited'));
        await openReservationEditor(reservation('alpha', 'Alpha Event'));

        fireEvent.click(screen.getByText('common.delete'));

        expect(await screen.findByText('Liian monta pyyntöä')).toBeInTheDocument();
    });

    test('an amend sends the stored reservation\'s event and timeslot', async () => {
        const alpha = { ...reservation('alpha', 'Alpha Event'), EventID: 'event-alpha', Timeslot: 4102448400 };
        api.amendReservation.mockResolvedValue({ ...alpha, Error: '' });
        await openReservationEditor(alpha);

        fireEvent.click(cardApplyButton());

        await waitFor(() => expect(api.amendReservation).toHaveBeenCalledWith(
            'alpha', expect.anything(), expect.anything(), 'event-alpha', 4102448400,
        ));
    });

    test('an amend does not offer to set a password', async () => {
        const alpha = reservation('alpha', 'Alpha Event');
        api.amendReservation.mockResolvedValue({ ...alpha, Error: '' });
        await openReservationEditor(alpha);

        fireEvent.click(cardApplyButton());

        expect(await screen.findByText('notification.success')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));
        expect(screen.queryByText('user.set password info')).not.toBeInTheDocument();
    });

    test('a cancel sends the stored reservation\'s event and timeslot', async () => {
        const alpha = { ...reservation('alpha', 'Alpha Event'), EventID: 'event-alpha', Timeslot: 4102448400 };
        api.cancelReservation.mockResolvedValue({ ...alpha, Size: 0, Error: '' });
        await openReservationEditor(alpha);

        fireEvent.click(screen.getByText('common.delete'));

        await waitFor(() => expect(api.cancelReservation).toHaveBeenCalledWith(
            'alpha', expect.anything(), 'event-alpha', 4102448400,
        ));
    });
});
