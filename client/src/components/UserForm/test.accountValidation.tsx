import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen, waitFor } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import {
    amendReservation,
    cancelReservation,
    deleteUser,
    editPassword,
    listReservations,
} from '../../api/api';
import { ApiError, ApiValidationError } from '../../api/apiError';
import { resetAppState } from '../../state/appState';
import UserForm from './UserForm';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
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

// Keys in this dictionary come back translated; any other key is returned as-is.
const mockTranslations: Record<string, string> = {
    'server-error.auth_failed': 'Tunnistautuminen epäonnistui',
    'server-error.rate_limited': 'Liian monta pyyntöä',
};
jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => mockTranslations[key] ?? key }),
}));

const api = {
    listReservations: jest.mocked(listReservations),
    amendReservation: jest.mocked(amendReservation),
    cancelReservation: jest.mocked(cancelReservation),
    deleteUser: jest.mocked(deleteUser),
    editPassword: jest.mocked(editPassword),
};

function renderAccount() {
    const user = signal({ username: 'user@example.com', loggedIn: true, role: 'user' });
    const show = signal({ eventID: 'none', view: 'account' });
    const view = render(<UserForm user={user} show={show} />);
    fireEvent.click(screen.getByText('tools.edit account'));
    return { ...view, user, show };
}

function passwordInputs() {
    return {
        current: document.getElementById('current-password') as HTMLInputElement,
        next: document.getElementById('new-password') as HTMLInputElement,
        confirm: document.getElementById('new-password2') as HTMLInputElement,
    };
}

function fillPasswordChange(password: string, next: string, confirm: string) {
    const fields = passwordInputs();
    fireEvent.change(fields.current, { target: { value: password } });
    fireEvent.change(fields.next, { target: { value: next } });
    fireEvent.change(fields.confirm, { target: { value: confirm } });
    return fields;
}

describe('UserForm account validation', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        api.listReservations.mockResolvedValue([]);
    });

    test('account password inputs enforce a maximum length', () => {
        renderAccount();

        const fields = passwordInputs();
        expect(fields.current).toHaveAttribute('maxlength', '128');
        expect(fields.next).toHaveAttribute('maxlength', '128');
        expect(fields.confirm).toHaveAttribute('maxlength', '128');
    });

    test('password change success popup is translated', async () => {
        api.editPassword.mockResolvedValue({ Success: true, Error: '', SessionKey: '' });
        renderAccount();

        fillPasswordChange('old-password', 'new-password', 'new-password');
        fireEvent.click(document.getElementById('apply-button') as HTMLButtonElement);

        expect(await screen.findByText('notification.success')).toBeInTheDocument();
        expect(screen.queryByText('Success')).not.toBeInTheDocument();
    });

    test('password change maps backend field errors to the password inputs', async () => {
        api.editPassword.mockRejectedValue(new ApiValidationError(400, 'invalid request', {
            Password: 'required',
            NewPassword: 'too short',
        }));

        renderAccount();
        const fields = fillPasswordChange('old-password', 'new-password', 'new-password');
        fireEvent.click(document.getElementById('apply-button')!);

        await waitFor(() => expect(fields.current).toHaveClass('wrong'));
        expect(fields.next).toHaveClass('wrong');
        expect(fields.confirm).toHaveClass('wrong');
        expect(screen.queryByText('Error: invalid request')).not.toBeInTheDocument();
    });

    test('password change falls back to the popup when no field maps', async () => {
        api.editPassword.mockRejectedValue(new Error('boom'));

        renderAccount();
        fillPasswordChange('old-password', 'new-password', 'new-password');
        fireEvent.click(document.getElementById('apply-button')!);

        expect(await screen.findByText('server-error.unknown')).toBeInTheDocument();
    });

    test('self delete maps backend password errors to the dialog input', async () => {
        api.deleteUser.mockRejectedValue(new ApiValidationError(400, 'invalid request', {
            Password: 'required',
        }));

        renderAccount();
        fireEvent.click(document.getElementById('delete-account')!);
        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        expect(dialogInput).toHaveAttribute('maxlength', '128');
        fireEvent.change(dialogInput, { target: { value: 'password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));

        await waitFor(() => expect(dialogInput).toHaveClass('wrong'));
        expect(screen.queryByText('Error: invalid request')).not.toBeInTheDocument();
    });

    test('self delete falls back to the popup when no field maps', async () => {
        api.deleteUser.mockRejectedValue(new Error('boom'));

        renderAccount();
        fireEvent.click(document.getElementById('delete-account')!);
        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        fireEvent.change(dialogInput, { target: { value: 'password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));

        expect(await screen.findByText('server-error.unknown')).toBeInTheDocument();
    });
    test('password change backend error popup is translated', async () => {
        api.editPassword.mockResolvedValue({ Success: false, Error: 'Authentication failed', ErrorCode: 'auth_failed', SessionKey: '' });
        renderAccount();

        fillPasswordChange('wrong-password', 'new-password', 'new-password');
        fireEvent.click(document.getElementById('apply-button') as HTMLButtonElement);

        expect(await screen.findByText('Tunnistautuminen epäonnistui')).toBeInTheDocument();
    });

    test('password change request failure popup is translated', async () => {
        api.editPassword.mockRejectedValue(new ApiError(429, 'HTTP error! Status: 429', 'rate_limited'));
        renderAccount();

        fillPasswordChange('wrong-password', 'new-password', 'new-password');
        fireEvent.click(document.getElementById('apply-button') as HTMLButtonElement);

        expect(await screen.findByText('Liian monta pyyntöä')).toBeInTheDocument();
    });

    test('self delete backend error popup is translated', async () => {
        api.deleteUser.mockResolvedValue({ Success: false, Error: 'Authentication failed', ErrorCode: 'auth_failed', SessionKey: '' });
        renderAccount();

        fireEvent.click(document.getElementById('delete-account')!);
        const dialogInput = document.getElementById('confirm-delete-password') as HTMLInputElement;
        fireEvent.change(dialogInput, { target: { value: 'wrong-password' } });
        fireEvent.click(screen.getByRole('button', { name: 'user.confirm delete account' }));

        expect(await screen.findByText('Tunnistautuminen epäonnistui')).toBeInTheDocument();
    });
});
