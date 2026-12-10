/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import { fireEvent, render, screen, waitFor } from '@testing-library/react';

jest.mock('./api/api', () => ({
    fetchEvents: jest.fn(),
    authenticate: jest.fn(),
    logout: jest.fn(),
    login: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

import App from './App';
import { authenticate, fetchEvents, login, logout, type EventResponse } from './api/api';
import { resetAppState } from './state/appState';

const published: EventResponse = {
    ID: 1,
    Name: 'Published event',
    ShortDescription: 'Public',
    LongDescription: '',
    Draft: false,
    DtStart: 1000,
    DtEnd: 2000,
    StaffSlots: 0,
    Staff: 0,
    Timeslots: { 1000: { Size: 10, Reserved: 0 } },
};

const draft: EventResponse = {
    ...published,
    ID: 2,
    Name: 'Draft event',
    Draft: true,
};

describe('App event visibility across auth changes', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test('logging out hides a draft immediately and refetches events', async () => {
        let adminSession = false;
        (authenticate as jest.Mock).mockImplementation(async () => {
            adminSession = true;
            return {
                User: 'admin@example.com',
                Authenticated: true,
                Role: 'admin',
                Error: '',
            };
        });
        (fetchEvents as jest.Mock).mockImplementation(async () => (
            adminSession ? [published, draft] : [published]
        ));
        (logout as jest.Mock).mockImplementation(async () => {
            adminSession = false;
            return { Error: '' };
        });

        render(<App />);

        expect(await screen.findByText('Draft event')).not.toBeNull();
        const callsBeforeLogout = (fetchEvents as jest.Mock).mock.calls.length;

        fireEvent.click(screen.getByText('login.logout'));

        await waitFor(() => {
            expect(screen.queryByText('Draft event')).toBeNull();
        });
        await waitFor(() => {
            expect((fetchEvents as jest.Mock).mock.calls.length)
                .toBeGreaterThan(callsBeforeLogout);
        });
    });

    test('logout shows the user logged out even when the session had already ended', async () => {
        (authenticate as jest.Mock).mockResolvedValue({
            User: 'user@example.com', Authenticated: true, Role: 'guest', Error: '',
        });
        (fetchEvents as jest.Mock).mockResolvedValue([published]);
        // The server clears the session cookie on every logout response.
        (logout as jest.Mock).mockResolvedValue({ Error: 'session not found', ErrorCode: 'session_invalid' });
        const warn = jest.spyOn(console, 'warn').mockImplementation(() => {});

        render(<App />);
        fireEvent.click(await screen.findByText('login.logout'));

        expect(await screen.findByRole('button', { name: 'login.login' })).not.toBeNull();
        warn.mockRestore();
    });

    test('login reveals drafts after a guest fetch', async () => {
        let loggedIn = false;
        (authenticate as jest.Mock).mockResolvedValue(null);
        (fetchEvents as jest.Mock).mockImplementation(async () => (
            loggedIn ? [published, draft] : [published]
        ));
        (login as jest.Mock).mockImplementation(async () => {
            loggedIn = true;
            return {
                User: 'admin@example.com',
                Authenticated: true,
                Role: 'admin',
                Error: '',
            };
        });

        render(<App />);

        expect(await screen.findByText('Published event')).not.toBeNull();
        expect(screen.queryByText('Draft event')).toBeNull();

        fireEvent.click(screen.getByRole('button', { name: 'login.login' }));
        fireEvent.change(screen.getByLabelText(/common.email/), { target: { value: 'admin@example.com' } });
        fireEvent.change(screen.getByLabelText(/^common.password/), { target: { value: 'password' } });
        fireEvent.click(screen.getAllByRole('button', { name: 'login.login' })[1]);

        expect(await screen.findByText('Draft event')).not.toBeNull();
    });
});
