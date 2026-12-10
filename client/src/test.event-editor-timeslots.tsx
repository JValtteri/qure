/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

jest.mock('./api/api', () => ({
    fetchEvent: jest.fn(),
    makeEvent: jest.fn(),
    editEvent: jest.fn(),
}));

jest.mock('./context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

import EventCreation from './components/EventCreation/EventCreation';
import { editEvent, fetchEvent, makeEvent, type EventResponse } from './api/api';
import { resetAppState, type AppView } from './state/appState';
import { dateAndTimeToPosix, posixToDate, posixToTime } from './utils/utils';

const mockedFetchEvent = jest.mocked(fetchEvent);
const mockedMakeEvent = jest.mocked(makeEvent);
const mockedEditEvent = jest.mocked(editEvent);

const editEventDetails: EventResponse = {
    ID: 7,
    Name: 'Existing event',
    ShortDescription: 'Short',
    LongDescription: 'Long',
    Draft: false,
    DtStart: 4102444800, // 2100-01-01 00:00:00 UTC
    DtEnd: 4102448400,
    StaffSlots: 0,
    Staff: 0,
    Timeslots: {
        4102444800: { Size: 10, Reserved: 0 },
        4102448400: { Size: 5, Reserved: 2 },
    },
};

function renderEditor(eventID: string) {
    const show = signal<AppView>({ view: 'editor', eventID });
    const requestedUpdate = signal(false);
    const update = jest.fn<() => Promise<void>>().mockResolvedValue(undefined);
    render(<EventCreation show={show} update={update} requestedUpdate={requestedUpdate} />);
    return { show, update, requestedUpdate };
}

function setInput(id: string, value: string) {
    const input = document.getElementById(id) as HTMLInputElement | HTMLTextAreaElement;
    fireEvent.change(input, { target: { value } });
}

describe('event editor timeslot flow', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        mockedFetchEvent.mockResolvedValue(editEventDetails);
        mockedMakeEvent.mockResolvedValue({ EventID: 99, Error: '' });
        mockedEditEvent.mockResolvedValue({ EventID: 7, Error: '' });
    });

    test('edit mode populates timeslot rows from the loaded event', async () => {
        renderEditor('7');

        await waitFor(() => {
            expect(screen.getByPlaceholderText('event.name')).toHaveValue('Existing event');
        });

        const rows = document.querySelectorAll('.timeslot-editor-row');
        expect(rows).toHaveLength(2);

        const timeInputs = Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input[data-time-input]'));
        const sizeInputs = Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input.group-size'));

        expect(timeInputs[0].value).toBe(posixToTime(editEventDetails.DtStart));
        expect(timeInputs[0]).not.toBeDisabled();
        expect(sizeInputs[0].value).toBe('10');

        expect(timeInputs[1].value).toBe(posixToTime(4102448400));
        expect(timeInputs[1]).not.toBeDisabled();
        expect(sizeInputs[1].value).toBe('5');
    });

    test('saving in edit mode derives payload after row edits and event time changes', async () => {
        renderEditor('7');
        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(2);
        });

        const date = posixToDate(editEventDetails.DtStart);
        const originalFirst = posixToTime(editEventDetails.DtStart);
        // Derive edits from the event start so the test is timezone-independent:
        // the new start must stay before the (unchanged) end, or the editor
        // treats the event as overnight and moves the end to the next day.
        const newStart = posixToTime(editEventDetails.DtStart + 30 * 60);
        const newSecond = posixToTime(editEventDetails.DtStart + 90 * 60);
        const newThird = posixToTime(editEventDetails.DtStart + 120 * 60);

        // Change event start time; existing slot times remain their own values.
        setInput('start-time', newStart);

        // Edit existing second row.
        const timeInputs = () => Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input[data-time-input]'));
        const sizeInputs = () => Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input.group-size'));
        fireEvent.change(timeInputs()[1], { target: { value: newSecond } });
        fireEvent.change(sizeInputs()[1], { target: { value: '6' } });

        // Add a third row.
        fireEvent.click(screen.getAllByRole('button', { name: '+' })[screen.getAllByRole('button', { name: '+' }).length - 1]);
        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(3);
        });
        fireEvent.change(timeInputs()[2], { target: { value: newThird } });
        fireEvent.change(sizeInputs()[2], { target: { value: '3' } });

        // Remove the edited second row, keeping first and third.
        const removeButtons = screen.getAllByRole('button', { name: '-' });
        fireEvent.click(removeButtons[1]);

        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(2);
        });

        fireEvent.click(screen.getByRole('button', { name: 'event.publish' }));

        await waitFor(() => {
            expect(mockedEditEvent).toHaveBeenCalled();
        });

        expect(mockedEditEvent).toHaveBeenCalledWith(
            '7',
            'Existing event',
            'Short',
            'Long',
            dateAndTimeToPosix(date, newStart),
            editEventDetails.DtEnd, // end unchanged
            false,
            0,
            new Map<number, { Size: number }>([
                [dateAndTimeToPosix(date, originalFirst), { Size: 10 }],
                [dateAndTimeToPosix(date, newThird), { Size: 3 }],
            ])
        );
    });

    test('empty required timeslot row is marked invalid and blocks save', async () => {
        renderEditor('none');

        // Fill minimum required event fields so save reaches timeslot validation.
        setInput('event-name', 'New event');
        setInput('date', '2100-01-01');
        setInput('start-time', '09:00');
        setInput('end-time', '10:00');
        setInput('short-desctiption', 'Short');
        setInput('event-desctiption', 'Long');
        setInput('group-size-0', '1');

        // Add a row and clear its default time.
        fireEvent.click(screen.getByRole('button', { name: '+' }));
        await waitFor(() => {
            expect(document.querySelectorAll('.timeslot-editor-row')).toHaveLength(2);
        });
        const addedTime = document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input[data-time-input]')[1];
        fireEvent.change(addedTime, { target: { value: '' } });

        fireEvent.click(screen.getByRole('button', { name: 'event.publish' }));

        expect(mockedMakeEvent).not.toHaveBeenCalled();
        const timeInputs = Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input[data-time-input]'));
        expect(timeInputs[1].classList.contains('wrong')).toBe(true);
    });
});
