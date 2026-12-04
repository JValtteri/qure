import { beforeEach, describe, expect, jest, test } from '@jest/globals';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));

import {
    closeEvent,
    closeLoginDialog,
    closeView,
    initialUser,
    initialView,
    loginSucceeded,
    loggedOut,
    openLoginDialog,
    requestRefresh,
    requestedUpdate,
    resetAppState,
    resetRefresh,
    selectEvent,
    sessionRestored,
    setView,
    show,
    showLogin,
    user,
} from './appState';

describe('app state actions', () => {
    beforeEach(() => {
        resetAppState();
    });

    test('signals start from the documented initial state', () => {
        expect(initialView).toEqual({ eventID: 'none', view: '' });
        expect(initialUser).toEqual({ username: '', loggedIn: false, role: '' });
        expect(showLogin.value).toBe(false);
        expect(show.value).toEqual({ eventID: 'none', view: '' });
        expect(user.value).toEqual({ username: '', loggedIn: false, role: '' });
        expect(requestedUpdate.value).toBe(true);
    });

    test('login dialog can be opened and closed', () => {
        openLoginDialog();
        expect(showLogin.value).toBe(true);

        closeLoginDialog();
        expect(showLogin.value).toBe(false);
    });

    test('loginSucceeded closes the dialog and stores the authenticated user', () => {
        openLoginDialog();

        loginSucceeded('admin@example.com', 'admin');

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual({
            username: 'admin@example.com',
            loggedIn: true,
            role: 'admin',
        });
    });

    test('sessionRestored closes the dialog and stores the resumed user', () => {
        openLoginDialog();

        sessionRestored('staff@example.com', 'staff');

        expect(showLogin.value).toBe(false);
        expect(user.value).toEqual({
            username: 'staff@example.com',
            loggedIn: true,
            role: 'staff',
        });
    });

    test('loggedOut clears the user and resets the view', () => {
        loginSucceeded('admin@example.com', 'admin');
        selectEvent('42', 'editor');

        loggedOut();

        expect(user.value).toEqual({ username: '', loggedIn: false, role: '' });
        expect(show.value).toEqual({ eventID: 'none', view: '' });
    });

    test('selectEvent opens an event and defaults to the detail view', () => {
        selectEvent('42');

        expect(show.value).toEqual({ eventID: '42', view: '' });
    });

    test('selectEvent can open an event in a named view', () => {
        selectEvent('42', 'editor');

        expect(show.value).toEqual({ eventID: '42', view: 'editor' });
    });

    test('setView keeps the current event', () => {
        selectEvent('42');

        setView('inspect');

        expect(show.value).toEqual({ eventID: '42', view: 'inspect' });
    });

    test('closeEvent clears the event but keeps the current view', () => {
        selectEvent('42', 'inspect');

        closeEvent();

        expect(show.value).toEqual({ eventID: 'none', view: 'inspect' });
    });

    test('closeView clears the event and the view', () => {
        selectEvent('42', 'inspect');

        closeView();

        expect(show.value).toEqual({ eventID: 'none', view: '' });
    });

    test('requestRefresh toggles the refresh token', () => {
        expect(requestedUpdate.value).toBe(true);

        requestRefresh();
        expect(requestedUpdate.value).toBe(false);

        requestRefresh();
        expect(requestedUpdate.value).toBe(true);
    });

    test('resetRefresh restores the refresh token', () => {
        requestRefresh();
        expect(requestedUpdate.value).toBe(false);

        resetRefresh();
        expect(requestedUpdate.value).toBe(true);
    });

    test('resetAppState restores every app-wide signal after mutation', () => {
        openLoginDialog();
        loginSucceeded('admin@example.com', 'admin');
        selectEvent('42', 'editor');
        requestRefresh();

        resetAppState();

        expect(showLogin.value).toBe(false);
        expect(show.value).toEqual({ eventID: 'none', view: '' });
        expect(user.value).toEqual({ username: '', loggedIn: false, role: '' });
        expect(requestedUpdate.value).toBe(true);
    });
});
