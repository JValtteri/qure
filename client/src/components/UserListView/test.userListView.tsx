import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import type { ClientResponse } from '../../api/api';
import { adminDeleteUser, changeUserRole, listAllClients } from '../../api/api';
import UserListView from './UserListView';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../api/api', () => ({
    listAllClients: jest.fn(),
    adminDeleteUser: jest.fn(),
    changeUserRole: jest.fn(),
}));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

const api = {
    listAllClients: jest.mocked(listAllClients),
    adminDeleteUser: jest.mocked(adminDeleteUser),
    changeUserRole: jest.mocked(changeUserRole),
};

function client(id: string, role: string): ClientResponse {
    return {
        Id: id,
        Email: `${id}@example.com`,
        Role: role,
        CreatedDt: 4102444800,
        ExpiresDt: 4102444800,
        IsTemporary: false,
    };
}

function renderList(active = true) {
    const setShowPopup = jest.fn();
    const setPopupMessage = jest.fn();
    const view = render(
        <UserListView active={active} setShowPopup={setShowPopup} setPopupMessage={setPopupMessage} />
    );
    return { ...view, setShowPopup, setPopupMessage };
}

async function openUser(email: string) {
    fireEvent.click(await screen.findByText(email));
    await waitFor(() => {
        expect(screen.getByRole('combobox')).toBeInTheDocument();
    });
}

describe('admin user list reloads', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('becoming active loads the user list exactly once', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'admin')]);

        const { rerender } = renderList(false);
        expect(api.listAllClients).not.toHaveBeenCalled();

        rerender(<UserListView active={true} setShowPopup={jest.fn()} setPopupMessage={jest.fn()} />);

        expect(await screen.findByText('alpha@example.com')).toBeInTheDocument();
        expect(api.listAllClients).toHaveBeenCalledTimes(1);
    });

    test('changing a role calls the API and reloads the list exactly once', async () => {
        const alpha = client('alpha', 'admin');
        api.listAllClients
            .mockResolvedValueOnce([alpha])
            .mockResolvedValueOnce([{ ...alpha, Role: 'staff' }]);
        api.changeUserRole.mockResolvedValue({ Success: true, SessionKey: '', Error: '' });

        renderList();
        await openUser('alpha@example.com');

        fireEvent.click(screen.getByRole('button', { name: '✏️' }));
        fireEvent.change(screen.getByRole('combobox'), { target: { value: 'staff' } });
        const passwordInputs = await screen.findAllByPlaceholderText('common.password');
        fireEvent.change(passwordInputs[passwordInputs.length - 1], {
            target: { value: 'admin-password' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'common.confirm' }));

        await waitFor(() => {
            expect(api.changeUserRole).toHaveBeenCalledWith(
                'alpha@example.com',
                'staff',
                'admin-password'
            );
        });
        await waitFor(() => {
            expect(api.listAllClients).toHaveBeenCalledTimes(2);
        });
    });

    test('cancelling the role dialog does not reload the user list', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'admin')]);

        renderList();
        await openUser('alpha@example.com');
        expect(api.listAllClients).toHaveBeenCalledTimes(1);

        fireEvent.click(screen.getByRole('button', { name: '✏️' }));
        fireEvent.change(screen.getByRole('combobox'), { target: { value: 'staff' } });
        fireEvent.click(screen.getByRole('button', { name: 'common.cancel' }));

        expect(api.changeUserRole).not.toHaveBeenCalled();
        expect(api.listAllClients).toHaveBeenCalledTimes(1);
    });

    test('the role draft resets when the selected user identity changes', async () => {
        api.listAllClients.mockResolvedValue([
            client('alpha', 'admin'),
            client('beta', 'guest'),
        ]);

        renderList();
        await openUser('alpha@example.com');
        expect((screen.getByRole('combobox') as HTMLSelectElement).value).toBe('admin');

        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));
        await openUser('beta@example.com');

        expect((screen.getByRole('combobox') as HTMLSelectElement).value).toBe('guest');
    });
});
