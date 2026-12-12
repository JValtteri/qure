/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('./api/api', () => ({
    deleteEvent: jest.fn(),
    fetchEvent: jest.fn(),
    listReservations: jest.fn(() => Promise.resolve([])),
    makeReservation: jest.fn(),
    staffSignup: jest.fn(),
    staffCancel: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

// marked ships an ESM build that Jest cannot require.
jest.mock('./components/MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import { fetchEvent, staffCancel, staffSignup, type EventResponse, type StaffResponse } from './api/api';
import DetailCard from './components/DetailCard/DetailCard';
import {
    loginSucceeded,
    requestedUpdate,
    resetAppState,
    selectEvent,
    show,
    user,
} from './state/appState';

const fetchEventMock = jest.mocked(fetchEvent);
const staffSignupMock = jest.mocked(staffSignup);
const staffCancelMock = jest.mocked(staffCancel);

const slotTime = 4102444800; // 2100-01-01, safely in the future

function event(staff: number, signedUp: boolean): EventResponse {
    return {
        ID: 1,
        Name: 'Test event',
        ShortDescription: 'Short description',
        LongDescription: 'Detailed description',
        Draft: false,
        DtStart: slotTime,
        DtEnd: slotTime + 3600,
        StaffSlots: 3,
        Staff: staff,
        StaffSignedUp: signedUp,
        Timeslots: {
            [slotTime]: { Size: 10, Reserved: 0 },
        },
    };
}

function staffResponse(overrides: Partial<StaffResponse> = {}): StaffResponse {
    return { Success: true, Staff: 1, StaffSignedUp: true, Error: '', ...overrides };
}

function renderAs(role: string) {
    act(() => {
        loginSucceeded('someone@example.com', role);
        selectEvent('1');
    });
    render(<DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />);
}

function staffRow(): HTMLElement {
    return screen.getByText('event.staff:').closest('.detail-footer') as HTMLElement;
}

describe('staff sign-up toggle', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test.each(['staff', 'admin'])('%s can sign up and then cancel with the same button', async (role) => {
        fetchEventMock
            .mockResolvedValueOnce(event(0, false))
            .mockResolvedValueOnce(event(1, true))
            .mockResolvedValueOnce(event(0, false));
        staffSignupMock.mockResolvedValue(staffResponse());
        staffCancelMock.mockResolvedValue(staffResponse({ Staff: 0, StaffSignedUp: false }));

        renderAs(role);
        expect(await screen.findByText('0 / 3')).toHaveClass('staff-count-none');
        expect(staffRow()).toBeVisible();

        expect(screen.getByRole('button', { name: 'event.signup' })).not.toHaveClass('red-button');
        fireEvent.click(screen.getByRole('button', { name: 'event.signup' }));
        const cancelButton = await screen.findByRole('button', { name: 'event.cancel-signup' });
        expect(cancelButton).toHaveClass('red-button');
        expect(staffSignupMock).toHaveBeenCalledWith('1');
        expect(screen.getByText('1 / 3')).toHaveClass('staff-count-low');

        fireEvent.click(cancelButton);
        expect(await screen.findByRole('button', { name: 'event.signup' })).not.toHaveClass('red-button');
        expect(staffCancelMock).toHaveBeenCalledWith('1');
        expect(screen.getByText('0 / 3')).toBeInTheDocument();
    });

    test('a failed sign-up shows the translated error and keeps the button state', async () => {
        fetchEventMock.mockResolvedValue(event(0, false));
        staffSignupMock.mockResolvedValue(staffResponse({
            Success: false, Staff: 0, StaffSignedUp: false, Error: 'missing', ErrorCode: 'event_not_found',
        }));

        renderAs('staff');
        fireEvent.click(await screen.findByRole('button', { name: 'event.signup' }));

        expect(await screen.findByRole('alert')).toHaveTextContent('server-error.event_not_found');
        expect(screen.getByRole('button', { name: 'event.signup' })).toBeInTheDocument();
    });

    test('regular users do not see the staff row', async () => {
        fetchEventMock.mockResolvedValue(event(0, false));

        renderAs('user');
        expect(await screen.findByText('0 / 3')).toBeInTheDocument();
        expect(staffRow()).not.toBeVisible();
    });
});
