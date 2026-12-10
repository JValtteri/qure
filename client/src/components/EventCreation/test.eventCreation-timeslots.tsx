import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { editEvent, fetchEvent, makeEvent } from '../../api/api';
import EventCreation from './EventCreation';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    authenticate: jest.fn(),
    fetchEvent: jest.fn(),
    makeEvent: jest.fn(),
    editEvent: jest.fn(),
}));

// Mock the translation hook so components can render with plain translation keys.
jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const makeEventMock = jest.mocked(makeEvent);
const editEventMock = jest.mocked(editEvent);
const fetchEventMock = jest.mocked(fetchEvent);

function renderEditor() {
    const show = signal({ eventID: 'none', view: 'editor' });
    render(<EventCreation show={show} update={async () => {}} />);
    return { show };
}

function renderEditEditor(eventID: string) {
    const show = signal({ eventID, view: 'editor' });
    render(<EventCreation show={show} update={async () => {}} />);
    return { show };
}

function timeslotInputs(): HTMLInputElement[] {
    return Array.from(
        document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input.time-input')
    );
}

describe('EventCreation required time rows', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        makeEventMock.mockResolvedValue({ EventID: 1, Error: '' } as never);
        editEventMock.mockResolvedValue({ EventID: 1, Error: '' } as never);
    });

    test('an empty timeslot row blocks saving and is marked wrong', async () => {
        renderEditor();

        fireEvent.change(screen.getByLabelText('event.date'), { target: { value: '2026-01-01' } });
        fireEvent.change(screen.getByLabelText('event.start'), { target: { value: '09:00' } });
        fireEvent.change(screen.getByLabelText('event.end'), { target: { value: '10:00' } });
        fireEvent.change(document.getElementById('event-name')!, { target: { value: 'Event' } });
        fireEvent.change(document.getElementById('group-size-0')!, { target: { value: '1' } });

        fireEvent.click(screen.getByText('+').closest('button')!);
        await waitFor(() => expect(timeslotInputs()).toHaveLength(2));
        fireEvent.change(timeslotInputs()[1], { target: { value: '' } });

        fireEvent.click(screen.getByText('event.save-draft'));

        expect(makeEventMock).not.toHaveBeenCalled();
        expect(timeslotInputs()[1]).toHaveClass('wrong');

        fireEvent.change(timeslotInputs()[1], { target: { value: '10:00' } });
        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
    });

    test('a new timeslot defaults to 20 minutes after the previous one', async () => {
        renderEditor();

        fireEvent.change(screen.getByLabelText('event.start'), { target: { value: '09:00' } });

        fireEvent.click(screen.getByRole('button', { name: '+' }));
        await waitFor(() => expect(timeslotInputs()).toHaveLength(2));
        expect(timeslotInputs()[1]).toHaveValue('09:20');

        fireEvent.change(timeslotInputs()[1], { target: { value: '09:50' } });
        fireEvent.click(screen.getByRole('button', { name: '+' }));
        await waitFor(() => expect(timeslotInputs()).toHaveLength(3));
        expect(timeslotInputs()[2]).toHaveValue('10:10');
    });

    test('a new timeslot stays empty when the previous time is empty', async () => {
        renderEditor();

        fireEvent.click(screen.getByRole('button', { name: '+' }));
        await waitFor(() => expect(timeslotInputs()).toHaveLength(2));
        expect(timeslotInputs()[1]).toHaveValue('');
    });

    test('a new timeslot wraps around midnight', async () => {
        renderEditor();

        fireEvent.change(screen.getByLabelText('event.start'), { target: { value: '23:45' } });

        fireEvent.click(screen.getByRole('button', { name: '+' }));
        await waitFor(() => expect(timeslotInputs()).toHaveLength(2));
        expect(timeslotInputs()[1]).toHaveValue('00:05');
    });

    test('edit mode preserves a first slot that differs from event start', async () => {
        const dtStart = Math.floor(new Date('2026-01-01T09:00').getTime() / 1000);
        const dtEnd = Math.floor(new Date('2026-01-01T11:00').getTime() / 1000);
        const firstSlot = Math.floor(new Date('2026-01-01T09:30').getTime() / 1000);
        fetchEventMock.mockResolvedValue({
            ID: 42,
            Name: 'Test',
            ShortDescription: 's',
            LongDescription: 'l',
            Draft: false,
            DtStart: dtStart,
            DtEnd: dtEnd,
            StaffSlots: 0,
            Staff: 0,
            Timeslots: {
                [firstSlot]: { Size: 5, Reserved: 0 },
            },
        } as never);

        renderEditEditor('42');

        // The fresh form already has one row, so wait for the fetched value itself.
        await waitFor(() => expect(timeslotInputs()[0]).toHaveValue('09:30'));
        expect(timeslotInputs()).toHaveLength(1);

        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(editEventMock).toHaveBeenCalled());
        const payload = editEventMock.mock.calls[0][8] as Map<number, { Size: number }>;
        expect(Array.from(payload.keys())).toEqual([firstSlot]);
        expect(payload.get(firstSlot)).toEqual({ Size: 5 });
    });
});
