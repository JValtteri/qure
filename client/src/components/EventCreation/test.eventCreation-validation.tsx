import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { editEvent, fetchEvent, makeEvent } from '../../api/api';
import { ApiValidationError } from '../../api/apiError';
import { show as appView } from '../../state/appState';
import EventCreation from './EventCreation';
import TimeslotEditor, { type TimeslotRow } from './TimeslotEditor/TimeslotEditor';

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

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const makeEventMock = jest.mocked(makeEvent);
const editEventMock = jest.mocked(editEvent);
const fetchEventMock = jest.mocked(fetchEvent);

function renderEditor() {
    const show = signal({ eventID: 'none', view: 'editor' });
    const update = jest.fn<() => Promise<void>>().mockResolvedValue(undefined);
    render(<EventCreation show={show} update={update} />);
    return { show, update };
}

function renderEditEditor(eventID: string) {
    const show = signal({ eventID, view: 'editor' });
    const update = jest.fn<() => Promise<void>>().mockResolvedValue(undefined);
    render(<EventCreation show={show} update={update} />);
    return { show, update };
}

function fillRequiredFields() {
    fireEvent.change(document.getElementById('event-name')!, { target: { value: 'New event' } });
    fireEvent.change(document.getElementById('date')!, { target: { value: '2100-01-01' } });
    fireEvent.change(document.getElementById('start-time')!, { target: { value: '09:00' } });
    fireEvent.change(document.getElementById('end-time')!, { target: { value: '10:00' } });
    fireEvent.change(document.getElementById('short-desctiption')!, { target: { value: 'Short' } });
    fireEvent.change(document.getElementById('event-desctiption')!, { target: { value: 'Long' } });
    fireEvent.change(document.getElementById('group-size-0')!, { target: { value: '1' } });
}

function groupSizeInputs(): HTMLInputElement[] {
    return Array.from(document.querySelectorAll<HTMLInputElement>('input.group-size'));
}

describe('EventCreation client limits', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        makeEventMock.mockResolvedValue({ EventID: 1, Error: '' } as never);
        editEventMock.mockResolvedValue({ EventID: 1, Error: '' } as never);
    });

    test('event text inputs and slot size inputs enforce backend caps', () => {
        renderEditor();

        expect(document.getElementById('event-name')).toHaveAttribute('maxLength', '35');
        expect(document.getElementById('short-desctiption')).toHaveAttribute('maxLength', '40');
        expect(document.getElementById('event-desctiption')).toHaveAttribute('maxLength', '5000');
        expect(groupSizeInputs()[0]).toHaveAttribute('max', '1000');
    });

    test('a validation error maps the offending field and reports the message', async () => {
        makeEventMock.mockRejectedValue(
            new ApiValidationError(400, 'invalid request', { Name: 'too long' }, 'invalid_request')
        );
        const { update } = renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
        await waitFor(() => expect(document.getElementById('event-name')).toHaveClass('wrong'));
        expect(screen.getByText(/server-error\.invalid_request/)).toBeInTheDocument();
        expect(update).not.toHaveBeenCalled();
    });

    test('a timeslot validation error marks every slot size input', async () => {
        makeEventMock.mockRejectedValue(
            new ApiValidationError(400, 'invalid request', { Timeslots: 'too many' })
        );
        renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('+').closest('button')!);
        await waitFor(() => expect(groupSizeInputs()).toHaveLength(2));
        const timeInputs = document.querySelectorAll<HTMLInputElement>(
            '.timeslot-editor-row input[data-time-input]'
        );
        fireEvent.change(timeInputs[1], { target: { value: '10:00' } });

        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
        await waitFor(() => {
            expect(groupSizeInputs()[0]).toHaveClass('wrong');
            expect(groupSizeInputs()[1]).toHaveClass('wrong');
        });
    });

    test('an error without a mapped field falls back to the popup message', async () => {
        makeEventMock.mockRejectedValue(
            new ApiValidationError(400, 'invalid request', { EventID: 'bad id' }, 'invalid_request')
        );
        renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
        expect(await screen.findByText('server-error.invalid_request')).toBeInTheDocument();
    });

    test('more than the maximum timeslots blocks saving without calling the API', async () => {
        const timeslots: Record<number, { Size: number; Reserved: number }> = {};
        for (let i = 0; i < 101; i++) {
            timeslots[4102444800 + i * 300] = { Size: 1, Reserved: 0 };
        }
        fetchEventMock.mockResolvedValue({
            ID: 42,
            Name: 'Too many slots',
            ShortDescription: 'Short',
            LongDescription: 'Long',
            Draft: false,
            DtStart: 4102444800,
            DtEnd: 4102448400,
            StaffSlots: 0,
            Staff: 0,
            Timeslots: timeslots,
        } as never);

        renderEditEditor('42');
        await waitFor(() => expect(groupSizeInputs()).toHaveLength(101));

        fireEvent.click(screen.getByText('event.save-draft'));

        expect(editEventMock).not.toHaveBeenCalled();
        expect(await screen.findByText('error.too many timeslots')).toBeInTheDocument();
    });
});

describe('EventCreation pre-submit checks', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        makeEventMock.mockResolvedValue({ EventID: 1, Error: '' } as never);
    });

    test('an empty event name blocks saving and marks the name input', () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('event-name')!, { target: { value: '   ' } });

        fireEvent.click(screen.getByText('event.save-draft'));

        expect(makeEventMock).not.toHaveBeenCalled();
        expect(document.getElementById('event-name')).toHaveClass('wrong');
    });

    test('a slot size of 0 saves a closed timeslot', () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('group-size-0')!, { target: { value: '0' } });

        fireEvent.click(screen.getByText('event.publish'));

        expect(document.getElementById('group-size-0')).not.toHaveClass('wrong');
        expect(makeEventMock).toHaveBeenCalledTimes(1);
        const timeslots = makeEventMock.mock.calls[0][7] as Map<number, { Size: number }>;
        expect([...timeslots.values()]).toEqual([{ Size: 0 }]);
        expect(groupSizeInputs()[0]).toHaveAttribute('min', '0');
    });

    test.each(['-1', '1001'])('a slot size of %s blocks saving and marks that slot', (size) => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('group-size-0')!, { target: { value: size } });

        fireEvent.click(screen.getByText('event.publish'));

        expect(makeEventMock).not.toHaveBeenCalled();
        expect(document.getElementById('group-size-0')).toHaveClass('wrong');
        expect(document.getElementById('event-name')).not.toHaveClass('wrong');
    });

    test('an invalid date marks only the date input', () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('date')!, { target: { value: '' } });

        fireEvent.click(screen.getByText('event.publish'));

        expect(document.getElementById('date')).toHaveClass('wrong');
        expect(document.getElementById('start-time')).not.toHaveClass('wrong');
        expect(document.getElementById('end-time')).not.toHaveClass('wrong');
        expect(makeEventMock).not.toHaveBeenCalled();
    });

    test('an invalid start time marks only the start time input', () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('start-time')!, { target: { value: '' } });

        fireEvent.click(screen.getByText('event.publish'));

        expect(document.getElementById('start-time')).toHaveClass('wrong');
        expect(document.getElementById('date')).not.toHaveClass('wrong');
        expect(document.getElementById('end-time')).not.toHaveClass('wrong');
        expect(makeEventMock).not.toHaveBeenCalled();
    });

    test('an invalid end time marks only the end time input', () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('end-time')!, { target: { value: '' } });

        fireEvent.click(screen.getByText('event.publish'));

        expect(document.getElementById('end-time')).toHaveClass('wrong');
        expect(document.getElementById('date')).not.toHaveClass('wrong');
        expect(document.getElementById('start-time')).not.toHaveClass('wrong');
        expect(makeEventMock).not.toHaveBeenCalled();
    });

    test('fixing the date clears its mark on the next save', async () => {
        renderEditor();
        fillRequiredFields();
        fireEvent.change(document.getElementById('date')!, { target: { value: '' } });
        fireEvent.click(screen.getByText('event.publish'));
        expect(document.getElementById('date')).toHaveClass('wrong');

        fireEvent.change(document.getElementById('date')!, { target: { value: '2100-01-01' } });
        fireEvent.click(screen.getByText('event.publish'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
        expect(document.getElementById('date')).not.toHaveClass('wrong');
    });

    test('valid name and slot sizes are submitted', async () => {
        renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('event.publish'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
    });
});

describe('TimeslotEditor caps', () => {
    function rows(count: number): TimeslotRow[] {
        return Array.from({ length: count }, () => ({ time: '10:00', groupSize: 1 }));
    }

    test('the add-timeslot button is disabled at the maximum row count', () => {
        const { rerender } = render(
            <TimeslotEditor startTime="09:00" rows={rows(99)} onChange={jest.fn()} />
        );
        const addButton = screen.getByRole('button', { name: '+' });
        expect(addButton).not.toBeDisabled();

        rerender(<TimeslotEditor startTime="09:00" rows={rows(100)} onChange={jest.fn()} />);
        expect(screen.getByRole('button', { name: '+' })).toBeDisabled();
    });
});

describe('EventCreation save result dialog', () => {
    // closeView() resets the app-wide view signal, not the one passed as a prop.
    beforeEach(() => {
        jest.clearAllMocks();
        appView.value = { eventID: 'none', view: 'editor' };
    });

    test('Esc closes the editor without saving', () => {
        renderEditor();
        fillRequiredFields();

        fireEvent.keyDown(document, { key: 'Escape' });

        expect(appView.value.view).toBe('');
        expect(makeEventMock).not.toHaveBeenCalled();
        expect(editEventMock).not.toHaveBeenCalled();
    });

    test('Esc on a save error closes the error but keeps the editor open', async () => {
        makeEventMock.mockResolvedValue({ EventID: 0, Error: 'failed', ErrorCode: '' } as never);
        renderEditor();
        fillRequiredFields();
        fireEvent.click(screen.getByText('event.publish'));
        await waitFor(() => expect(document.querySelector('.dialog:not([hidden])')).not.toBeNull());

        fireEvent.keyDown(document, { key: 'Escape' });

        expect(document.querySelector('.dialog:not([hidden])')).toBeNull();
        expect(appView.value.view).toBe('editor');
    });

    test('creating an event confirms it and closes the editor on Ok', async () => {
        makeEventMock.mockResolvedValue({ EventID: 7, Error: '' } as never);
        const { update } = renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('event.publish'));

        expect(await screen.findByText('event.created')).toBeInTheDocument();
        expect(appView.value.view).toBe('editor');
        expect(update).toHaveBeenCalled();

        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));
        expect(appView.value.view).toBe('');
    });

    test('saving an edited event confirms the save', async () => {
        fetchEventMock.mockResolvedValue({
            ID: 42, Name: 'Existing', ShortDescription: 'Short', LongDescription: 'Long', Draft: false,
            DtStart: 4102444800, DtEnd: 4102448400, StaffSlots: 0, Staff: 0,
            Timeslots: { 4102444800: { Size: 1, Reserved: 0 } },
        } as never);
        editEventMock.mockResolvedValue({ EventID: 42, Error: '' } as never);
        renderEditEditor('42');
        await waitFor(() => expect(document.getElementById('event-name')).toHaveValue('Existing'));

        fireEvent.click(screen.getByText('event.publish'));

        expect(await screen.findByText('event.saved')).toBeInTheDocument();
        expect(screen.queryByText('event.created')).not.toBeInTheDocument();
    });

    test('a server error is shown translated and keeps the editor open', async () => {
        makeEventMock.mockResolvedValue({ EventID: 0, Error: 'Authentication failed', ErrorCode: 'auth_failed' } as never);
        const { update } = renderEditor();
        fillRequiredFields();

        fireEvent.click(screen.getByText('event.publish'));

        expect(await screen.findByText('server-error.auth_failed')).toBeInTheDocument();
        expect(screen.queryByText(/event\.created/)).not.toBeInTheDocument();
        expect(update).not.toHaveBeenCalled();

        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));
        expect(appView.value.view).toBe('editor');
        expect(document.getElementById('event-name')).toHaveValue('New event');
    });
});
