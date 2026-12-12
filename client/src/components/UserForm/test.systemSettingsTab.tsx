import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { listReservations } from '../../api/api';
import { resetAppState, show } from '../../state/appState';
import UserForm from './UserForm';

jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    listReservations: jest.fn(),
    amendReservation: jest.fn(),
    cancelReservation: jest.fn(),
    deleteUser: jest.fn(),
    editPassword: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

jest.mock('../Inspector/Inspector', () => ({
    __esModule: true,
    default: () => <div data-testid="inspector">INSPECTOR</div>,
}));
jest.mock('../UserListView/UserListView', () => ({
    __esModule: true,
    default: () => <div data-testid="userlist">USERLIST</div>,
}));
jest.mock('../SystemSettings/SystemSettings', () => ({
    __esModule: true,
    default: ({ active }: { active: boolean }) => <div data-testid="system-settings">{active ? 'ACTIVE' : 'IDLE'}</div>,
}));

const listReservationsMock = jest.mocked(listReservations);

function renderForm(role: string) {
    const user = signal({ username: `${role}@example.com`, loggedIn: true, role });
    show.value = { eventID: 'none', view: 'account' };
    render(<UserForm user={user} show={show} />);
    fireEvent.click(screen.getByText('tools.admin tools'));
}

describe('UserForm System settings tab', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        listReservationsMock.mockResolvedValue([] as never);
    });

    test('an admin can open System settings', async () => {
        renderForm('admin');
        const tab = await screen.findByRole('tab', { name: 'tools.system settings' });

        fireEvent.click(tab);

        await waitFor(() => expect(screen.getByTestId('system-settings')).toHaveTextContent('ACTIVE'));
        expect(screen.getByTestId('system-settings')).toBeVisible();
        expect(tab).toHaveAttribute('aria-selected', 'true');
    });

    test('staff never see System settings', async () => {
        renderForm('staff');
        await screen.findByTestId('inspector');

        expect(screen.queryByRole('tab', { name: 'tools.system settings', hidden: true })).toBeNull();
        expect(screen.queryByTestId('system-settings')).toBeNull();
    });

    test('guests never see System settings', () => {
        const user = signal({ username: 'guest@example.com', loggedIn: true, role: 'guest' });
        show.value = { eventID: 'none', view: 'account' };
        render(<UserForm user={user} show={show} />);

        expect(screen.queryByRole('tab', { name: 'tools.system settings', hidden: true })).toBeNull();
        expect(screen.queryByTestId('system-settings')).toBeNull();
    });
});
