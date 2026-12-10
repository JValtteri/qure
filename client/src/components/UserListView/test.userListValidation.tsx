import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';

import type { ClientResponse } from '../../api/api';
import { adminDeleteUser, changeUserRole, listAllClients } from '../../api/api';
import { ApiError, ApiValidationError } from '../../api/apiError';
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

// Keys in this dictionary come back translated; any other key is returned as-is.
const mockTranslations: Record<string, string> = {
    'server-error.auth_failed': 'Tunnistautuminen epäonnistui',
    'server-error.rate_limited': 'Liian monta pyyntöä',
};
jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => mockTranslations[key] ?? key }),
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

function renderList() {
    const setShowPopup = jest.fn();
    const setPopupMessage = jest.fn();
    const view = render(
        <UserListView active={true} setShowPopup={setShowPopup} setPopupMessage={setPopupMessage} />
    );
    return { ...view, setShowPopup, setPopupMessage };
}

async function openUser(email: string) {
    fireEvent.click(await screen.findByText(email));
    await waitFor(() => {
        expect(screen.getByRole('combobox')).toBeInTheDocument();
    });
}

async function openRoleDialog() {
    fireEvent.click(screen.getByRole('button', { name: '✏️' }));
    fireEvent.change(screen.getByRole('combobox'), { target: { value: 'staff' } });
    return document.getElementById('confirm-role-password') as HTMLInputElement;
}

describe('admin user list validation', () => {
    beforeEach(() => {
        jest.clearAllMocks();
    });

    test('admin delete maps backend password errors to the dialog input', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'guest')]);
        api.adminDeleteUser.mockRejectedValue(new ApiValidationError(400, 'invalid request', {
            Password: 'required',
        }));

        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        fireEvent.click(screen.getByRole('button', { name: 'common.delete' }));

        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        expect(dialogInput).toHaveAttribute('maxlength', '128');
        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));

        await waitFor(() => expect(dialogInput).toHaveClass('wrong'));
        expect(setPopupMessage).not.toHaveBeenCalled();
    });

    test('admin delete falls back to the popup when no field maps', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'guest')]);
        api.adminDeleteUser.mockRejectedValue(new Error('boom'));

        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        fireEvent.click(screen.getByRole('button', { name: 'common.delete' }));

        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('server-error.unknown'));
    });

    test('role change maps backend password errors to the dialog input', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'admin')]);
        api.changeUserRole.mockRejectedValue(new ApiValidationError(400, 'invalid request', {
            Password: 'required',
        }));

        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        const dialogInput = await openRoleDialog();

        expect(dialogInput).toHaveAttribute('maxlength', '128');
        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'common.confirm' }));

        await waitFor(() => expect(dialogInput).toHaveClass('wrong'));
        expect(setPopupMessage).not.toHaveBeenCalled();
    });

    test('role change falls back to the popup when no field maps', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'admin')]);
        api.changeUserRole.mockRejectedValue(new Error('boom'));

        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        const dialogInput = await openRoleDialog();

        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'common.confirm' }));

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('server-error.unknown'));
    });
    async function confirmAdminDelete() {
        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        fireEvent.click(screen.getByRole('button', { name: 'common.delete' }));
        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));
        return setPopupMessage;
    }

    test('admin delete success popup is translated', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'guest')]);
        api.adminDeleteUser.mockResolvedValue({ Success: true, SessionKey: '', Error: '' });

        const setPopupMessage = await confirmAdminDelete();

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('notification.success'));
    });

    test('admin delete backend error popup is translated', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'guest')]);
        api.adminDeleteUser.mockResolvedValue({ Success: false, SessionKey: '', Error: 'Authentication failed', ErrorCode: 'auth_failed' });

        const setPopupMessage = await confirmAdminDelete();

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('Tunnistautuminen epäonnistui'));
    });

    test('admin delete request failure popup is translated', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'guest')]);
        api.adminDeleteUser.mockRejectedValue(new ApiError(429, 'HTTP error! Status: 429', 'rate_limited'));

        const setPopupMessage = await confirmAdminDelete();

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('Liian monta pyyntöä'));
    });

    test('role change request failure popup is translated', async () => {
        api.listAllClients.mockResolvedValue([client('alpha', 'admin')]);
        api.changeUserRole.mockRejectedValue(new ApiError(429, 'HTTP error! Status: 429', 'rate_limited'));

        const { setPopupMessage } = renderList();
        await openUser('alpha@example.com');
        const dialogInput = await openRoleDialog();
        fireEvent.change(dialogInput, { target: { value: 'admin-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'common.confirm' }));

        await waitFor(() => expect(setPopupMessage).toHaveBeenCalledWith('Liian monta pyyntöä'));
    });
});
