import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { fetchPublicSettings } from '../../api/api';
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
    fetchPublicSettings: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const fetchPublicSettingsMock = jest.mocked(fetchPublicSettings);

// The times below are typed into the editor as local wall-clock values and
// read back the same way, so they do not depend on the timezone.
function addSlotAfterNine(): HTMLInputElement[] {
    fireEvent.change(screen.getByLabelText('event.start'), { target: { value: '09:00' } });
    fireEvent.click(screen.getByRole('button', { name: '+' }));
    return Array.from(document.querySelectorAll<HTMLInputElement>('.timeslot-editor-row input.time-input'));
}

// Lets the settings request resolve or reject before the slot is added.
async function settle() {
    await act(async () => { await Promise.resolve(); });
}

function renderEditor() {
    const show = signal({ eventID: 'none', view: 'editor' });
    render(<EventCreation show={show} update={async () => {}} />);
}

describe('timeslot increment from system settings', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('a new timeslot follows the configured increment', async () => {
        fetchPublicSettingsMock.mockResolvedValue({ TimeslotIncrementMinutes: 45, MaxSeatsPerUser: 0 });
        renderEditor();
        await settle();

        const inputs = addSlotAfterNine();
        expect(inputs[1]).toHaveValue('09:45');
    });

    test('falls back to 20 minutes while the settings are loading', () => {
        fetchPublicSettingsMock.mockReturnValue(new Promise(() => {}));
        renderEditor();

        const inputs = addSlotAfterNine();
        expect(inputs[1]).toHaveValue('09:20');
    });

    test('falls back to 20 minutes when the settings cannot be read', async () => {
        fetchPublicSettingsMock.mockRejectedValue(new Error('offline'));
        renderEditor();
        await settle();

        const inputs = addSlotAfterNine();
        expect(inputs[1]).toHaveValue('09:20');
    });
});
