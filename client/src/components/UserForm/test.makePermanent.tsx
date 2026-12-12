import '@testing-library/jest-dom/jest-globals';
import { beforeEach, describe, expect, jest, test } from '@jest/globals';
import { act, fireEvent, render, screen, waitFor, within } from '@testing-library/react';
import { signal } from '@preact/signals-react';

import { convertAccount, editPassword, listReservations } from '../../api/api';
import { loginSucceeded, resetAppState, user } from '../../state/appState';
import { posixToLongDate } from '../../utils/utils';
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
    convertAccount: jest.fn(),
}));

// Keys come back as-is, followed by any parameter values.
jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({
        language: 'fi',
        t: (key: string, params?: Record<string, string>) =>
            params ? `${key} ${Object.values(params).join(' ')}` : key,
    }),
}));

const api = {
    listReservations: jest.mocked(listReservations),
    editPassword: jest.mocked(editPassword),
    convertAccount: jest.mocked(convertAccount),
};

// A fixed instant; the rendered date is computed with the formatter the
// component uses, so the test holds in every timezone.
const expiresDt = 1799687717;
const expiryLine = () => `user.temporary account ${posixToLongDate(expiresDt, 'fi')}`;

function renderAccount() {
    const show = signal({ eventID: 'none', view: 'account' });
    const view = render(<UserForm user={user} show={show} />);
    fireEvent.click(screen.getByText('tools.edit account'));
    return view;
}

function logInTemporary(generatedPassword: boolean) {
    act(() => loginSucceeded('guest@example.com', 'guest', { expiresDt, generatedPassword }));
}

function applyNewPassword(password: string) {
    const first = document.getElementById('convert-new-password')!;
    fireEvent.change(first, { target: { value: password } });
    fireEvent.change(document.getElementById('convert-new-password2')!, { target: { value: password } });
    const dialog = first.closest('.dialog') as HTMLElement;
    fireEvent.click(within(dialog).getByRole('button', { name: 'common.apply' }));
}

function makePermanentButton() {
    return screen.queryByRole('button', { name: 'user.make permanent' });
}

describe('UserForm temporary account', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
        api.listReservations.mockResolvedValue([]);
    });

    test('a temporary user sees when the account expires and the make-permanent button', () => {
        logInTemporary(true);
        renderAccount();

        expect(screen.getByText(expiryLine())).toBeInTheDocument();
        expect(makePermanentButton()).toBeInTheDocument();
    });

    test('the user menu shows the box once, on every tab', () => {
        logInTemporary(true);
        const show = signal({ eventID: 'none', view: 'account' });
        render(<UserForm user={user} show={show} />);

        // The menu opens on the Reservations tab.
        expect(screen.getByText(expiryLine())).toBeVisible();
        expect(makePermanentButton()).toBeVisible();

        fireEvent.click(screen.getByText('tools.edit account'));
        expect(screen.getAllByText(expiryLine())).toHaveLength(1);
        expect(screen.getAllByRole('button', { name: 'user.make permanent' })).toHaveLength(1);
    });

    test('a normal user sees neither the expiry line nor the button', () => {
        act(() => loginSucceeded('member@example.com', 'guest'));
        renderAccount();

        expect(screen.queryByText(/user.temporary account/)).not.toBeInTheDocument();
        expect(makePermanentButton()).not.toBeInTheDocument();
    });

    test('with a generated password, conversion sets a new password', async () => {
        api.convertAccount.mockResolvedValue({ Success: true, Error: '' });
        logInTemporary(true);
        renderAccount();

        fireEvent.click(makePermanentButton()!);
        expect(screen.getByText('user.make permanent info')).toBeInTheDocument();
        applyNewPassword('my-own-password');

        expect(await screen.findByText('user.made permanent')).toBeInTheDocument();
        expect(api.convertAccount).toHaveBeenCalledWith('guest@example.com', 'my-own-password');
        expect(screen.queryByText(expiryLine())).not.toBeInTheDocument();
        expect(makePermanentButton()).not.toBeInTheDocument();
        expect(user.value.temporary).toBeUndefined();
    });

    test('with a generated password, a refused password keeps the account temporary', async () => {
        api.convertAccount.mockResolvedValue({
            Success: false, Error: 'too short', ErrorCode: 'password_too_short', ErrorParams: { min: '8' },
        });
        logInTemporary(true);
        renderAccount();

        fireEvent.click(makePermanentButton()!);
        applyNewPassword('short');

        expect(await screen.findByRole('alert')).toHaveTextContent('server-error.password_too_short 8');
        expect(screen.getByText(expiryLine())).toBeInTheDocument();
        expect(user.value.temporary).toEqual({ expiresDt, generatedPassword: true });
    });

    test('with a chosen password, conversion needs only confirmation', async () => {
        api.convertAccount.mockResolvedValue({ Success: true, Error: '' });
        logInTemporary(false);
        renderAccount();

        fireEvent.click(makePermanentButton()!);
        expect(document.getElementById('convert-new-password')).not.toBeInTheDocument();
        expect(screen.getByText('user.make permanent confirm')).toBeInTheDocument();
        fireEvent.click(screen.getByRole('button', { name: 'common.confirm' }));

        expect(await screen.findByText('user.made permanent')).toBeInTheDocument();
        expect(api.convertAccount).toHaveBeenCalledWith('guest@example.com');
        expect(makePermanentButton()).not.toBeInTheDocument();
    });

    test('after a password change, conversion needs only confirmation', async () => {
        api.editPassword.mockResolvedValue({ Success: true, Error: '' });
        logInTemporary(true);
        renderAccount();

        fireEvent.change(document.getElementById('current-password')!, { target: { value: 'reservation-id' } });
        fireEvent.change(document.getElementById('new-password')!, { target: { value: 'chosen-password' } });
        fireEvent.change(document.getElementById('new-password2')!, { target: { value: 'chosen-password' } });
        fireEvent.click(document.getElementById('apply-button')!);
        await waitFor(() => expect(user.value.temporary?.generatedPassword).toBe(false));
        fireEvent.click(screen.getByText('notification.success'));

        fireEvent.click(makePermanentButton()!);
        expect(screen.getByText('user.make permanent confirm')).toBeInTheDocument();
    });
});
