import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import type { ReservationResponse } from '../../api/api';
import { listReservations, amendReservation, cancelReservation } from '../../api/api';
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

// TranslationContext loads locales through import.meta.glob, which Jest cannot execute.
jest.mock('../../context/TranslationContext', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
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
        Session: '',
        Event: { ID: 1, Name: name, DtStart: 4102444800, DtEnd: 4102444800 },
    };
}

function renderForm() {
    const user = signal({ username: 'user@example.com', loggedIn: true, role: 'user' });
    const show = signal({ eventID: 'none', view: 'account' });
    const requestedUpdate = signal(false);
    render(<UserForm user={user} show={show} requestedUpdate={requestedUpdate} />);
    return { user, show, requestedUpdate };
}

describe('UserForm reservation refresh', () => {
    beforeEach(() => {
        jest.clearAllMocks();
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

        const { requestedUpdate } = renderForm();
        await act(async () => initialLoad.resolve([alpha, beta]));
        expect(await screen.findByText('Alpha Event')).toBeInTheDocument();
        expect(screen.getByText('Beta Event')).toBeInTheDocument();

        fireEvent.click(screen.getByText('Beta Event'));
        fireEvent.click(screen.getByText('common.edit'));
        fireEvent.click(screen.getByText('common.delete'));

        await waitFor(() => expect(screen.queryByText('Beta Event')).not.toBeInTheDocument());
        expect(requestedUpdate.value).toBe(true);

        await act(async () => refreshLoad.resolve([alpha]));
        expect(screen.getByText('Alpha Event')).toBeInTheDocument();
        expect(screen.queryByText('Beta Event')).not.toBeInTheDocument();
    });
});
