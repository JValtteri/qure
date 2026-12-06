import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { makeReservation } from '../../api/api';
import ReservationForm from './ReservationForm';
import { posixToTime } from '../../utils/utils';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    makeReservation: jest.fn(),
}));

jest.mock('../../state/appState', () => ({
    requestRefresh: jest.fn(),
}));

jest.mock('../common/utils', () => ({
    resumeSession: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

jest.mock('../MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <span>{content}</span>,
}));

const makeReservationMock = jest.mocked(makeReservation);

describe('ReservationForm selected slot reset', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        makeReservationMock.mockResolvedValue({
            Id: 'r1', EventID: 'b', ClientID: 'c', Size: 1, Confirmed: 1,
            Timeslot: 200, Expiration: 0, Error: '', Session: '',
            Event: { ID: 2, Name: 'B', DtStart: 200, DtEnd: 300 },
        } as never);
    });

    test('does not submit a slot selected in a different event', async () => {
        const user = signal({ username: 'a@b.com', loggedIn: true, role: 'user' });
        const slotA = Math.floor(new Date('2026-01-01T09:00').getTime() / 1000);
        const slotB = Math.floor(new Date('2026-01-02T10:00').getTime() / 1000);
        const timeslotsA = new Map([[slotA, { Size: 5, Reserved: 0 }]]);
        const timeslotsB = new Map([[slotB, { Size: 5, Reserved: 0 }]]);

        const { rerender } = render(
            <ReservationForm showDialog={true} eventID="a" timeslots={timeslotsA} user={user} onClose={() => {}} />
        );

        // select slot in event A
        fireEvent.click(screen.getByText(posixToTime(slotA)));

        // switch to event B (same mounted component instance)
        rerender(
            <ReservationForm showDialog={true} eventID="b" timeslots={timeslotsB} user={user} onClose={() => {}} />
        );

        // fill required fields but do NOT select a slot in B
        fireEvent.change(screen.getByLabelText('event.reservation size'), { target: { value: '2' } });
        fireEvent.click(screen.getByText('event.reserve'));

        // should NOT submit stale slot from A; should show missing-group error
        await waitFor(() => expect(screen.getByText('error.missing group')).toBeInTheDocument());
        expect(makeReservationMock).not.toHaveBeenCalled();
    });
});
