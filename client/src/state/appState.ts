import { signal } from '@preact/signals-react';

export interface AppView {
    eventID: string;
    view: string;
}

export interface AuthState {
    username: string;
    loggedIn: boolean;
    role: string;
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

export function loginSucceeded(username: string, role: string): void {
    showLogin.value = false;
    user.value = { username, loggedIn: true, role };
}

export function sessionRestored(username: string, role: string): void {
    showLogin.value = false;
    user.value = { username, loggedIn: true, role };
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
