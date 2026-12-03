import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { makeEvent } from '../../api/api';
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

// TranslationContext loads locales through import.meta.glob, which Jest cannot execute.
jest.mock('../../context/TranslationContext', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const makeEventMock = jest.mocked(makeEvent);

function renderEditor() {
    const show = signal({ eventID: 'none', view: 'editor' });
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
    });

    test('an empty timeslot row blocks saving and is marked wrong', async () => {
        renderEditor();

        fireEvent.change(screen.getByLabelText('event.date'), { target: { value: '2026-01-01' } });
        fireEvent.change(screen.getByLabelText('event.start'), { target: { value: '09:00' } });
        fireEvent.change(screen.getByLabelText('event.end'), { target: { value: '10:00' } });

        fireEvent.click(screen.getByText('+').closest('button')!);
        await waitFor(() => expect(timeslotInputs()).toHaveLength(2));

        fireEvent.click(screen.getByText('event.save-draft'));

        expect(makeEventMock).not.toHaveBeenCalled();
        expect(timeslotInputs()[1]).toHaveClass('wrong');

        fireEvent.change(timeslotInputs()[1], { target: { value: '10:00' } });
        fireEvent.click(screen.getByText('event.save-draft'));

        await waitFor(() => expect(makeEventMock).toHaveBeenCalled());
    });
});
