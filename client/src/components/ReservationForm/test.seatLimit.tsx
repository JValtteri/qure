import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { fetchPublicSettings } from '../../api/api';
import ReservationForm from './ReservationForm';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    makeReservation: jest.fn(),
    amendReservation: jest.fn(),
    fetchPublicSettings: jest.fn(),
}));

jest.mock('../../state/appState', () => ({
    requestRefresh: jest.fn(),
}));

jest.mock('../common/utils', () => ({
    resumeSession: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({
        t: (key: string, params: Record<string, string> = {}) =>
            Object.keys(params).length ? `${key} ${JSON.stringify(params)}` : key,
    }),
}));

jest.mock('../MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => <span>{content}</span>,
}));

const fetchPublicSettingsMock = jest.mocked(fetchPublicSettings);

function renderForm() {
    const user = signal({ username: 'a@b.com', loggedIn: true, role: 'user' });
    const timeslots = new Map([[2000000000, { Size: 5, Reserved: 0 }]]);
    render(<ReservationForm showDialog={true} eventID="e" timeslots={timeslots} user={user} onClose={() => {}} />);
}

describe('ReservationForm seat limit', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('shows the seat limit when one is set', async () => {
        fetchPublicSettingsMock.mockResolvedValue({ TimeslotIncrementMinutes: 20, MaxSeatsPerUser: 4 });
        renderForm();
        expect(await screen.findByText('event.seat limit {"max":"4"}')).toBeInTheDocument();
    });

    test('shows no limit when the seats are unlimited', async () => {
        fetchPublicSettingsMock.mockResolvedValue({ TimeslotIncrementMinutes: 20, MaxSeatsPerUser: 0 });
        renderForm();
        await waitFor(() => expect(fetchPublicSettingsMock).toHaveBeenCalled());
        expect(screen.queryByText(/event.seat limit/)).not.toBeInTheDocument();
    });

    test('shows no limit when the settings cannot be read', async () => {
        fetchPublicSettingsMock.mockRejectedValue(new Error('offline'));
        renderForm();
        await waitFor(() => expect(fetchPublicSettingsMock).toHaveBeenCalled());
        expect(screen.queryByText(/event.seat limit/)).not.toBeInTheDocument();
    });
});
