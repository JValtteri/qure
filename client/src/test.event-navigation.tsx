/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor } from '@testing-library/react';

jest.mock('./api/api', () => ({
    authenticate: jest.fn(),
    fetchEvents: jest.fn(),
    fetchEvent: jest.fn(),
    listReservations: jest.fn(() => Promise.resolve([])),
    deleteEvent: jest.fn(),
    makeEvent: jest.fn(),
    editEvent: jest.fn(),
    makeReservation: jest.fn(),
    login: jest.fn(),
    logout: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

// marked ships an ESM build that Jest cannot require.
jest.mock('./components/MarkdownRenderer/MarkdownRenderer', () => ({
    __esModule: true,
    default: ({ content }: { content: string }) => content,
}));

import App from './App';
import {
    authenticate,
    fetchEvent,
    fetchEvents,
    type EventResponse,
} from './api/api';
import { requestRefresh, resetAppState } from './state/appState';

const event: EventResponse = {
    ID: 1,
    Name: 'Published event',
    ShortDescription: 'Short description',
    LongDescription: 'Detailed description',
    Draft: false,
    DtStart: 4102444800, // 2100-01-01, safely in the future
    DtEnd: 4102448400,
    StaffSlots: 10,
    Staff: 0,
    Timeslots: {
        4102444800: { Size: 10, Reserved: 0 },
        4102448400: { Size: 5, Reserved: 0 },
    },
};

const mockedAuthenticate = jest.mocked(authenticate);
const mockedFetchEvents = jest.mocked(fetchEvents);
const mockedFetchEvent = jest.mocked(fetchEvent);

function deferred<T>() {
    let resolve!: (value: T) => void;
    let reject!: (reason: Error) => void;
    const promise = new Promise<T>((res, rej) => {
        resolve = res;
        reject = rej;
    });
    return { promise, resolve, reject };
}

async function renderApp() {
    render(<App />);
    expect(await screen.findByText('Published event')).toBeInTheDocument();
    expect(await screen.findByText('admin(admin)')).toBeInTheDocument();
}

async function selectEventFromList() {
    await renderApp();
    fireEvent.click(screen.getByText('Published event'));
    await waitFor(() => expect(mockedFetchEvent).toHaveBeenCalled());
}

async function openEvent() {
    await selectEventFromList();
    expect(await screen.findByText('Detailed description')).toBeInTheDocument();
}

describe('event navigation and detail loading', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        mockedAuthenticate.mockResolvedValue({
            User: 'admin@example.com',
            Authenticated: true,
            Role: 'admin',
            Error: '',
        });
        mockedFetchEvents.mockResolvedValue([event]);
        mockedFetchEvent.mockResolvedValue(event);
    });

    test('opening an event loads and shows its details', async () => {
        await openEvent();

        expect(mockedFetchEvent).toHaveBeenCalledWith('1');
    });

    test('switching from details to the editor loads the event into the form', async () => {
        await openEvent();

        fireEvent.click(screen.getByText('event.edit event'));

        expect(await screen.findByText(/event\.editing/)).toBeInTheDocument();
        await waitFor(() => {
            expect(screen.getByPlaceholderText('event.name')).toHaveValue('Published event');
        });
        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(2);
        });
    });

    test('opening the create editor starts with a fresh timeslot draft', async () => {
        await openEvent();
        fireEvent.click(screen.getByText('event.edit event'));
        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(2);
        });

        fireEvent.click(screen.getByText('common.close'));
        await waitFor(() => {
            expect(screen.queryByText(/event\.editing/)).not.toBeInTheDocument();
        });
        fireEvent.click(screen.getByText('➕'));

        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(1);
        });
    });

    test('closing the detail view returns to the event list', async () => {
        await openEvent();

        fireEvent.click(screen.getByRole('button', { name: 'common.close' }));

        await waitFor(() => {
            expect(screen.queryByText('Detailed description')).not.toBeInTheDocument();
        });
        expect(screen.getByText('Published event')).toBeInTheDocument();
    });

    test('closing the editor returns to the event list', async () => {
        await openEvent();
        fireEvent.click(screen.getByText('event.edit event'));
        expect(await screen.findByText(/event\.editing/)).toBeInTheDocument();

        fireEvent.click(screen.getByText('common.close'));

        await waitFor(() => {
            expect(screen.queryByText(/event\.editing/)).not.toBeInTheDocument();
        });
        expect(screen.getByText('Published event')).toBeInTheDocument();
    });

    test('a refresh request reloads the selected event details', async () => {
        await openEvent();
        mockedFetchEvent.mockResolvedValueOnce({
            ...event,
            LongDescription: 'Updated details',
        });

        act(() => {
            requestRefresh();
        });

        expect(await screen.findByText('Updated details')).toBeInTheDocument();
        expect(mockedFetchEvent).toHaveBeenCalledTimes(2);
    });

    test('an older detail response does not replace a newer one', async () => {
        const firstLoad = deferred<EventResponse>();
        const secondLoad = deferred<EventResponse>();
        mockedFetchEvent
            .mockReturnValueOnce(firstLoad.promise)
            .mockReturnValueOnce(secondLoad.promise);

        await selectEventFromList();
        act(() => {
            requestRefresh();
        });
        await waitFor(() => expect(mockedFetchEvent).toHaveBeenCalledTimes(2));

        await act(async () => secondLoad.resolve({ ...event, LongDescription: 'Updated details' }));
        expect(await screen.findByText('Updated details')).toBeInTheDocument();

        await act(async () => firstLoad.resolve(event));
        expect(screen.getByText('Updated details')).toBeInTheDocument();
        expect(screen.queryByText('Detailed description')).not.toBeInTheDocument();
    });
});
