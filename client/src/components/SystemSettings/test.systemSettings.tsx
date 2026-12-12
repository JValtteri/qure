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

const HOUR = 60 * 60;
const DAY = 24 * HOUR;

function retentionInput(): HTMLInputElement {
    return screen.getByLabelText(/^settings\.retention:/) as HTMLInputElement;
}

function retentionUnit(): HTMLSelectElement {
    return screen.getByLabelText(/settings.retention-unit/) as HTMLSelectElement;
}

function incrementInput(): HTMLInputElement {
    return screen.getByLabelText(/settings.timeslot-increment/) as HTMLInputElement;
}

function seatLimitInput(): HTMLInputElement {
    return screen.getByLabelText(/settings.seat-limit/) as HTMLInputElement;
}

describe('SystemSettings', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        fetchMock.mockResolvedValue({ TimeslotIncrementMinutes: 25, RetentionSeconds: 7 * DAY, MaxSeatsPerUser: 4, Error: '' });
    });

    test('shows the stored increment', async () => {
        renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));
    });

    test('saves a changed increment', async () => {
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 30, RetentionSeconds: 7 * DAY, MaxSeatsPerUser: 4, Error: '' });
        const { setShowPopup, setPopupMessage } = renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.change(incrementInput(), { target: { value: '30' } });
        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(updateMock).toHaveBeenCalledWith(
            { TimeslotIncrementMinutes: 30, RetentionSeconds: 7 * DAY, MaxSeatsPerUser: 4 }));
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
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 0, RetentionSeconds: 0, MaxSeatsPerUser: 0, Error: 'Authentication failed', ErrorCode: 'auth_failed' });
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(incrementInput()).toHaveValue(25));

        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('server-error.auth_failed'));
    });

    test('shows a retention of whole days in days', async () => {
        renderSettings();
        await waitFor(() => expect(retentionInput()).toHaveValue(7));
        expect(retentionUnit()).toHaveValue('days');
    });

    test('shows any other retention in hours', async () => {
        fetchMock.mockResolvedValue({ TimeslotIncrementMinutes: 25, RetentionSeconds: 36 * HOUR, MaxSeatsPerUser: 4, Error: '' });
        renderSettings();
        await waitFor(() => expect(retentionInput()).toHaveValue(36));
        expect(retentionUnit()).toHaveValue('hours');
    });

    test('saves a retention entered in hours as seconds', async () => {
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 25, RetentionSeconds: 12 * HOUR, MaxSeatsPerUser: 4, Error: '' });
        renderSettings();
        await waitFor(() => expect(retentionInput()).toHaveValue(7));

        fireEvent.change(retentionInput(), { target: { value: '12' } });
        fireEvent.change(retentionUnit(), { target: { value: 'hours' } });
        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(updateMock).toHaveBeenCalledWith(
            { TimeslotIncrementMinutes: 25, RetentionSeconds: 12 * HOUR, MaxSeatsPerUser: 4 }));
        await waitFor(() => expect(retentionInput()).toHaveValue(12));
        expect(retentionUnit()).toHaveValue('hours');
    });

    test.each(['366', '-1', '1.5'])('a retention of %s days is marked and not sent', async (value) => {
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(retentionInput()).toHaveValue(7));

        fireEvent.change(retentionInput(), { target: { value } });
        fireEvent.click(screen.getByText('common.apply'));

        expect(updateMock).not.toHaveBeenCalled();
        expect(retentionInput()).toHaveClass('wrong');
        expect(setPopupMessage).toHaveBeenCalledWith('error.invalid retention');
    });

    test('a server field error highlights the retention', async () => {
        updateMock.mockRejectedValue(new ApiValidationError(
            400, 'invalid request', { RetentionSeconds: 'out of range' }, 'invalid_request',
        ));
        renderSettings();
        await waitFor(() => expect(retentionInput()).toHaveValue(7));

        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(retentionInput()).toHaveClass('wrong'));
    });

    test('shows and saves the seat limit', async () => {
        updateMock.mockResolvedValue({ TimeslotIncrementMinutes: 25, RetentionSeconds: 7 * DAY, MaxSeatsPerUser: 0, Error: '' });
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(seatLimitInput()).toHaveValue(4));

        fireEvent.change(seatLimitInput(), { target: { value: '0' } });
        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(updateMock).toHaveBeenCalledWith(
            { TimeslotIncrementMinutes: 25, RetentionSeconds: 7 * DAY, MaxSeatsPerUser: 0 }));
        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('notification.success'));
        expect(seatLimitInput()).toHaveValue(0);
    });

    test.each(['-1', '10001', '2.5', ''])('an invalid seat limit %p is marked and not sent', async (value) => {
        const { setPopupMessage } = renderSettings();
        await waitFor(() => expect(seatLimitInput()).toHaveValue(4));

        fireEvent.change(seatLimitInput(), { target: { value } });
        fireEvent.click(screen.getByText('common.apply'));

        expect(updateMock).not.toHaveBeenCalled();
        expect(seatLimitInput()).toHaveClass('wrong');
        expect(setPopupMessage).toHaveBeenCalledWith('error.invalid seat limit');
    });

    test('a server field error highlights the seat limit', async () => {
        updateMock.mockRejectedValue(new ApiValidationError(
            400, 'invalid request', { MaxSeatsPerUser: 'out of range' }, 'invalid_request',
        ));
        renderSettings();
        await waitFor(() => expect(seatLimitInput()).toHaveValue(4));

        fireEvent.click(screen.getByText('common.apply'));

        await waitFor(() => expect(seatLimitInput()).toHaveClass('wrong'));
    });
});
