import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import { fetchSystemSettings, updateSystemSettings } from '../../api/api';
import { ApiValidationError } from '../../api/apiError';
import SystemSettings from './SystemSettings';

jest.mock('../../api/api', () => ({
    fetchSystemSettings: jest.fn(),
    updateSystemSettings: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const fetchMock = jest.mocked(fetchSystemSettings);
const updateMock = jest.mocked(updateSystemSettings);

function renderSettings() {
    const setShowPopup = jest.fn();
    const setPopupMessage = jest.fn();
    render(<SystemSettings active={true} setShowPopup={setShowPopup} setPopupMessage={setPopupMessage} />);
    return { setShowPopup, setPopupMessage };
}

function incrementInput(): HTMLInputElement {
    return screen.getByLabelText(/settings.timeslot-increment/) as HTMLInputElement;
}

describe('SystemSettings', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        fetchMock.mockResolvedValue({ TimeslotIncrementMinutes: 25, Error: '' });
    });

    test('shows the stored increment', async () => {
        renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));
    });

    test('saves a changed increment', async () => {
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 30, Error: '' });
        const { setShowPopup, setPopupMessage } = renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.change(incrementInput(), { target: { value: '30' } });
        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(updateMock).toHaveBeenCalledWith(30));
        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('notification.success'));
        expect(setShowPopup).toHaveBeenCalledWith(true);
        expect(incrementInput()).toHaveValue(30);
    });

    test('an out-of-range increment is marked and not sent', async () => {
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.change(incrementInput(), { target: { value: '0' } });
        fireEvent.click(screen.getByText('common.apply'));

        expect(updateMock).not.toHaveBeenCalled();
        expect(incrementInput()).toHaveClass('wrong');
        expect(setPopupMessage).toHaveBeenCalledWith('error.invalid increment');
    });

    test('a server field error highlights the increment', async () => {
        updateMock.mockRejectedValue(new ApiValidationError(
            400, 'invalid request', { TimeslotIncrementMinutes: 'out of range' }, 'invalid_request',
        ));
        renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.change(incrementInput(), { target: { value: '40' } });
        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(incrementInput()).toHaveClass('wrong'));
    });

    test('a refused save shows the translated server error', async () => {
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 0, Error: 'Authentication failed', ErrorCode: 'auth_failed' });
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('server-error.auth_failed'));
    });
});
