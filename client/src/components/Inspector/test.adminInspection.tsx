import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import type { ReservationResponse } from '../../api/api';
import { listEventReservations } from '../../api/api';
import Inspector from './Inspector';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    listEventReservations: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const api = {
    listEventReservations: jest.mocked(listEventReservations),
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
        Timeslot: 4102444800,
        Expiration: 4102444800,
        Error: '',
        Session: '',
        Event: { ID: 1, Name: name, DtStart: 4102444800, DtEnd: 4102444800 },
    };
}

describe('admin reservation inspection reloads', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('entering the inspect view loads the selected event reservations', async () => {
        api.listEventReservations.mockResolvedValue([reservation('alpha', 'Alpha Event')]);
        const show = signal({ eventID: '42', view: 'account' });

        render(<Inspector show={show} hidden={false} />);

        expect(api.listEventReservations).not.toHaveBeenCalled();

        act(() => {
            show.value = { eventID: '42', view: 'inspect' };
        });

        await waitFor(() => {
            expect(api.listEventReservations).toHaveBeenCalledWith('42');
        });
        expect(await screen.findByText('Alpha Event')).toBeInTheDocument();
    });

    test('a stale reservation response cannot overwrite the newest event', async () => {
        const firstLoad = deferred<ReservationResponse[]>();
        const secondLoad = deferred<ReservationResponse[]>();
        api.listEventReservations
            .mockImplementationOnce(() => firstLoad.promise)
            .mockImplementationOnce(() => secondLoad.promise);
        const show = signal({ eventID: '1', view: 'inspect' });

        render(<Inspector show={show} hidden={false} />);
        await waitFor(() => expect(api.listEventReservations).toHaveBeenCalledWith('1'));

        act(() => {
            show.value = { eventID: '2', view: 'inspect' };
        });
        await waitFor(() => expect(api.listEventReservations).toHaveBeenCalledWith('2'));

        await act(async () => secondLoad.resolve([reservation('second', 'Second Event')]));
        expect(await screen.findByText('Second Event')).toBeInTheDocument();

        await act(async () => firstLoad.resolve([reservation('first', 'First Event')]));

        expect(screen.getByText('Second Event')).toBeInTheDocument();
        expect(screen.queryByText('First Event')).not.toBeInTheDocument();
    });

    test('an event with no reservations clears the previous event reservations', async () => {
        api.listEventReservations
            .mockResolvedValueOnce([reservation('first', 'First Event')])
            // The server encodes an empty reservation list as null.
            .mockResolvedValueOnce(null as unknown as ReservationResponse[]);
        const show = signal({ eventID: '1', view: 'inspect' });

        render(<Inspector show={show} hidden={false} />);
        expect(await screen.findByText('First Event')).toBeInTheDocument();
        // Assert on the reservation Id, not the formatted timeslot: times render
        // in the runner's local timezone (UTC on GitHub), so they differ by machine.
        expect(screen.getByText('first')).toBeInTheDocument();

        act(() => {
            show.value = { eventID: '2', view: 'inspect' };
        });
        await waitFor(() => expect(api.listEventReservations).toHaveBeenCalledWith('2'));

        await waitFor(() => {
            expect(screen.queryByText('First Event')).not.toBeInTheDocument();
        });
        expect(screen.queryByText('first')).not.toBeInTheDocument();
    });
});
