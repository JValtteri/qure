/**
 * @jest-environment-options {"customExportConditions": ["node"]}
 */

import "@testing-library/jest-dom/jest-globals";
import { beforeEach, describe, expect, jest, test } from "@jest/globals";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('./context/TranslationContext', () => ({
    useTranslation: () => ({
        t: (key: string) => key,
        language: "en",
        setLanguage: () => {},
    }),
}));

jest.mock('./api/api', () => ({
    authenticate: jest.fn(),
    login: jest.fn(),
    logout: jest.fn(),
    registerUser: jest.fn(),
}));

import { authenticate, login, logout, registerUser } from './api/api';
import LoginDialog from './components/Login/Login';
import TitleBar from './components/TitleBar/TitleBar';
import { resumeSession } from './components/common/utils';
import {
    initialUser,
    initialView,
    loginSucceeded,
    openLoginDialog,
    resetAppState,
    selectEvent,
    sessionRestored,
    show,
    showLogin,
    user,
} from './state/appState';

const loginMock = jest.mocked(login);
const logoutMock = jest.mocked(logout);
const authenticateMock = jest.mocked(authenticate);
const registerUserMock = jest.mocked(registerUser);

describe('auth app state flow', () => {
    beforeEach(() => {
        jest.clearAllMocks();
        resetAppState();
    });

    test('login success stores the user and closes the dialog', async () => {
        loginMock.mockResolvedValue({
            User: 'admin@example.com',
            Authenticated: true,
            Role: 'admin',
            SessionKey: 'session-key',
            Error: '',
        });
        openLoginDialog();

        render(<LoginDialog showLogin={showLogin} />);

        fireEvent.change(screen.getByLabelText(/common\.email/), {
            target: { value: 'admin@example.com' },
        });
        fireEvent.change(screen.getByLabelText(/^common\.password/), {
            target: { value: 'password' },
        });
        fireEvent.click(screen.getByRole('button', { name: 'login.login' }));

        await waitFor(() => {
            expect(showLogin.value).toBe(false);
        });
        expect(user.value).toEqual({
            username: 'admin@example.com',
            loggedIn: true,
            role: 'admin',
        });
    });

    test('signup stores the user and closes the dialog', async () => {
        registerUserMock.mockResolvedValue({
            SessionKey: 'session-key',
            Error: '',
        });
        openLoginDialog();

        render(<LoginDialog showLogin={showLogin} />);

        fireEvent.click(screen.getByLabelText(/login\.new account/));
        fireEvent.change(screen.getByLabelText(/common\.email/), {
            target: { value: 'new@example.com' },
        });
        fireEvent.change(screen.getByLabelText(/^common\.password/), {
            target: { value: 'password' },
        });
        fireEvent.change(screen.getByLabelText(/user\.confirm-password/), {
            target: { value: 'password' },
        });
        fireEvent.click(screen.getByLabelText(/login\.policy/));
        fireEvent.click(screen.getByRole('button', { name: 'login.signup' }));

        await waitFor(() => {
            expect(showLogin.value).toBe(false);
        });
        expect(user.value).toEqual({
            username: 'new@example.com',
            loggedIn: true,
            role: '',
        });
    });

    test('cancel closes the dialog without changing the user', () => {
        openLoginDialog();

        render(<LoginDialog showLogin={showLogin} />);

        fireEvent.click(screen.getByRole('button', { name: 'common.cancel' }));

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual(initialUser);
    });

    test('logout clears the user and returns to the initial view', async () => {
        logoutMock.mockResolvedValue({
            User: '',
            Authenticated: false,
            Role: '',
            SessionKey: '',
            Error: '',
        });
        loginSucceeded('admin@example.com', 'admin');
        selectEvent('42', 'account');

        render(<TitleBar user={user} show={show} />);

        fireEvent.click(screen.getByRole('button', { name: 'login.logout' }));

        await waitFor(() => {
            expect(user.value).toEqual(initialUser);
        });
        expect(show.value).toEqual(initialView);
    });

    test('session resume restores the user and closes the login dialog', async () => {
        authenticateMock.mockResolvedValue({
            User: 'staff@example.com',
            Authenticated: true,
            Role: 'staff',
            SessionKey: 'session-key',
            Error: '',
        });
        openLoginDialog();

        await resumeSession();

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual({
            username: 'staff@example.com',
            loggedIn: true,
            role: 'staff',
        });
    });

    test('resetAppState isolates auth flows between tests', () => {
        loginSucceeded('admin@example.com', 'admin');
        selectEvent('42', 'editor');
        openLoginDialog();

        resetAppState();

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual(initialUser);
        expect(show.value).toEqual(initialView);
    });

    test('a session restored through the state action closes the dialog', () => {
        openLoginDialog();

        sessionRestored('staff@example.com', 'staff');

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual({
            username: 'staff@example.com',
            loggedIn: true,
            role: 'staff',
        });
    });
});
