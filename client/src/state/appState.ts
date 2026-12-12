import { signal } from '@preact/signals-react';

export interface AppView {
    eventID: string;
    view: string;
}

/** A temporary (guest) account, made by an anonymous booking. */
export interface TemporaryAccount {
    expiresDt: number;
    /** The password is still the generated one (the reservation ID). */
    generatedPassword: boolean;
}

export interface AuthState {
    username: string;
    loggedIn: boolean;
    role: string;
    /** Present only for a temporary account. */
    temporary?: TemporaryAccount;
}

export const initialView: AppView = { eventID: 'none', view: '' };
export const initialUser: AuthState = { username: '', loggedIn: false, role: '' };

// App-wide signals. Components keep receiving these as props for reads.
export const showLogin = signal(false);
export const show = signal<AppView>({ ...initialView });
export const user = signal<AuthState>({ ...initialUser });
export const requestedUpdate = signal(true);

// Auth actions
export function openLoginDialog(): void {
    showLogin.value = true;
}

export function closeLoginDialog(): void {
    showLogin.value = false;
}

export function loginSucceeded(username: string, role: string, temporary?: TemporaryAccount): void {
    showLogin.value = false;
    user.value = authenticatedUser(username, role, temporary);
}

export function sessionRestored(username: string, role: string, temporary?: TemporaryAccount): void {
    showLogin.value = false;
    user.value = authenticatedUser(username, role, temporary);
}

function authenticatedUser(username: string, role: string, temporary?: TemporaryAccount): AuthState {
    return temporary ? { username, loggedIn: true, role, temporary } : { username, loggedIn: true, role };
}

/** The user chose their own password, so it is no longer the generated one. */
export function passwordChosen(): void {
    const { temporary } = user.value;
    if (temporary) {
        user.value = { ...user.value, temporary: { ...temporary, generatedPassword: false } };
    }
}

/** The temporary account was made a normal account. */
export function accountMadePermanent(): void {
    const { username, loggedIn, role } = user.value;
    user.value = { username, loggedIn, role };
}

export function loggedOut(): void {
    user.value = { ...initialUser };
    show.value = { ...initialView };
}

// View actions
export function selectEvent(eventID: string, view = ''): void {
    show.value = { eventID, view };
}

export function setView(view: string): void {
    show.value = { ...show.value, view };
}

export function closeEvent(): void {
    show.value = { ...show.value, eventID: 'none' };
}

export function closeView(): void {
    show.value = { ...initialView };
}

// Refresh action
export function requestRefresh(): void {
    requestedUpdate.value = !requestedUpdate.value;
}

export function resetRefresh(): void {
    requestedUpdate.value = true;
}

// Test seam
export function resetAppState(): void {
    loggedOut();
    closeLoginDialog();
    resetRefresh();
}
