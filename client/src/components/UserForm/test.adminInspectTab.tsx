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
    default: ({ hidden }: { hidden: boolean }) => <div data-testid="inspector" hidden={hidden}>INSPECTOR</div>,
}));
jest.mock('../UserListView/UserListView', () => ({
    __esModule: true,
    default: () => <div data-testid="userlist">USERLIST</div>,
}));

const listReservationsMock = jest.mocked(listReservations);

describe('UserForm admin inspect tab', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        listReservationsMock.mockResolvedValue([] as never);
    });

    test('clicking Reservations in admin tools always shows inspector even if view was account', async () => {
        const user = signal({ username: 'admin@example.com', loggedIn: true, role: 'admin' });
        // Use the real global showEvent signal because UserForm writes via selectEvent().
        show.value = { eventID: 'none', view: 'account' };
        render(<UserForm user={user} show={show} />);

        // enter admin tools -> effect selects inspect
        fireEvent.click(screen.getByText('tools.admin tools'));
        await waitFor(() => expect(show.value.view).toBe('inspect'));

        // simulate external/view change back to account while still in admin mode/admin tab selected
        show.value = { eventID: 'none', view: 'account' };
        await waitFor(() => expect(screen.getByTestId('inspector')).not.toBeVisible());

        // click Reservations tab in admin tools - should force inspect view
        fireEvent.click(document.getElementById('search-reservations')!);

        await waitFor(() => expect(show.value.view).toBe('inspect'));
        expect(screen.getByTestId('inspector')).toBeVisible();
    });
});
