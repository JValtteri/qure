import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import type { ReservationResponse } from '../../api/api';
import {
    adminAmendReservation,
    adminCancelReservation,
    adminRevealReservationEmail,
    listEventReservations,
} from '../../api/api';
import { loggedOut, loginSucceeded } from '../../state/appState';
import Inspector from './Inspector';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    listEventReservations: jest.fn(),
    adminAmendReservation: jest.fn(),
    adminCancelReservation: jest.fn(),
    adminRevealReservationEmail: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const api = {
    list: jest.mocked(listEventReservations),
    amend: jest.mocked(adminAmendReservation),
    cancel: jest.mocked(adminCancelReservation),
    reveal: jest.mocked(adminRevealReservationEmail),
};

const OWNER = 'owner@example.com';

function reservation(overrides: Partial<ReservationResponse> = {}): ReservationResponse {
    return {
        Id: 'RES123',
        EventID: '42',
        ClientID: 'client-1',
        Size: 2,
        Confirmed: 2,
        Timeslot: 4102444800,
        Expiration: 4102444800,
        Error: '',
        Session: '',
        Event: { ID: 42, Name: 'Alpha Event', DtStart: 4102444800, DtEnd: 4102444800 },
        ...overrides,
    };
}

function dialog(): HTMLElement {
    return screen.getByText('#RES123').closest('.dialog') as HTMLElement;
}

async function openDialog() {
    render(<Inspector show={signal({ eventID: '42', view: 'inspect' })} hidden={false} />);
    fireEvent.click(await screen.findByText('RES123'));
    await waitFor(() => expect(dialog()).toBeVisible());
}

describe('admin reservation dialog', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        loginSucceeded('admin@example.com', 'admin');
        api.list.mockResolvedValue([reservation()]);
    });

    test('clicking a reservation opens the dialog with a masked email', async () => {
        await openDialog();

        const card = within(dialog());
        expect(card.getByText('Alpha Event')).toBeInTheDocument();
        expect(card.getByText('••••••••••••')).toBeInTheDocument();
        expect(screen.queryByText(OWNER)).not.toBeInTheDocument();
        expect(api.reveal).not.toHaveBeenCalled();
    });

    test('the eye button fetches the email on demand and hides it again', async () => {
        api.reveal.mockResolvedValue({ Email: OWNER, Error: '' });
        await openDialog();

        fireEvent.click(within(dialog()).getByRole('button', { name: 'event.show email' }));
        expect(await within(dialog()).findByText(OWNER)).toBeInTheDocument();
        expect(api.reveal).toHaveBeenCalledWith('RES123');

        fireEvent.click(within(dialog()).getByRole('button', { name: 'event.hide email' }));
        expect(screen.queryByText(OWNER)).not.toBeInTheDocument();
        expect(within(dialog()).getByText('••••••••••••')).toBeInTheDocument();
    });

    test('editing the size amends the reservation through the admin API', async () => {
        api.amend.mockResolvedValue(reservation({ Size: 5 }));
        await openDialog();

        const card = within(dialog());
        fireEvent.click(card.getByText('common.edit'));
        fireEvent.change(dialog().querySelector('#admin-reservation-size') as HTMLElement, { target: { value: '5' } });
        fireEvent.click(card.getByText('common.apply'));

        await waitFor(() => expect(api.amend).toHaveBeenCalledWith('RES123', 5));
        expect(await screen.findByText('notification.success')).toBeInTheDocument();
        expect(api.list).toHaveBeenCalledTimes(2);
    });

    test('delete cancels the reservation through the admin API', async () => {
        api.cancel.mockResolvedValue(reservation({ Size: 0 }));
        await openDialog();

        const card = within(dialog());
        fireEvent.click(card.getByText('common.edit'));
        api.list.mockResolvedValue([]);
        fireEvent.click(card.getByText('common.delete'));

        await waitFor(() => expect(api.cancel).toHaveBeenCalledWith('RES123'));
        await waitFor(() => expect(screen.queryByText('RES123')).not.toBeInTheDocument());
    });

    test('staff cannot open the dialog', async () => {
        loggedOut();
        loginSucceeded('staff@example.com', 'staff');
        render(<Inspector show={signal({ eventID: '42', view: 'inspect' })} hidden={false} />);
        fireEvent.click(await screen.findByText('RES123'));

        expect(screen.queryByText('#RES123')).not.toBeInTheDocument();
    });
});
