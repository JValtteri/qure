/*
 * API module for communicating with the backend server
 */

import EventListResponse from "../components/EventList/EventList";
import { generalRequest } from "./request";

export { ApiValidationError, isApiValidationError } from "./apiError";


export type Timeslot = {
    "Size": number, "Reserved": number
};

interface EventCreationResponse {
    EventID:  number;
    Error:    string;
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
}

export interface EventResponse {
    ID:                 number;
    Name:               string;
    ShortDescription:   string;
    LongDescription:    string;
    Draft:              boolean;
    DtStart:            number;
    DtEnd:              number;
    StaffSlots:         number;
    Staff:              number;
    Timeslots:          Record<number, Timeslot>;
    StaffSignedUp?:     boolean;    // Only in single-event responses
}

export interface StaffResponse {
    Success:        boolean;
    Staff:          number;
    StaffSignedUp:  boolean;
    Error:          string;
    ErrorCode?:     string;
    ErrorParams?:   Record<string, string>;
}

export type EventListResponse = Array<EventResponse>;

export interface ClientResponse {
    Id:             string;
    CreatedDt:      number;
    ExpiresDt:      number;
    IsTemporary:    boolean;
    Email:          string;
    Role:           string;
}

export type ClientListResponse = Array<ClientResponse>;

export interface AuthResponse {
    User:           string;
    Authenticated:  boolean;
    Role:           string;
    // Sent only for a temporary account.
    IsTemporary?:       boolean;
    ExpiresDt?:         number;
    GeneratedPassword?: boolean;
    Error:          string;
    ErrorCode?:     string;
    ErrorParams?:   Record<string, string>;
}

export type ReservationList = Array<ReservationResponse>;

export interface ReservationResponse {
    Id:         string;
    EventID:    string;
    ClientID:   string;
    Size:       number;				// Party size
    Confirmed:  number;				// Reserved size
    Timeslot:   number;
    Expiration: number;
    Error:      string;
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
    Event: {
        ID:         number;
        Name:       string;
        DtStart:    number;
        DtEnd:      number;
    }
}

interface RegistrationResponse {
    Error:      string;
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
}

interface SuccessResponse {
    Success:    boolean;
    Error:      string;
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
}

//* Fetch Data  *//

export async function fetchEvents(): Promise<EventListResponse> {
    const response = await generalRequest("api/events", "POST");
    const respBody = await response.json() as EventListResponse;
    return respBody;
}

export async function fetchEvent(eventID: string): Promise<EventResponse> {
    const body = {"EventID": eventID};
    const response = await generalRequest("api/event", "POST", body);
    const respBody = await response.json() as EventResponse;
    return respBody;
}

//* Session Management *//

export async function authenticate(): Promise<AuthResponse | null> {
    const response = await generalRequest("/api/session/auth", "POST");
    const respBody = await response.json() as AuthResponse;
    if (respBody.Authenticated) {
        return respBody;
    }
    return null;
}

/** Logs in. The reply says whether it succeeded; a refusal other than wrong
 * credentials, such as too many attempts, carries an ErrorCode. */
export async function login(username: string, password: string): Promise<AuthResponse> {
    const body = {
        user: username,
        password: password
    };
    const response = await generalRequest("api/user/login", "POST", body)
    return await response.json() as AuthResponse;
}

export async function logout(): Promise<AuthResponse> {
    const response = await generalRequest("/api/user/logout", "POST");
    const respBody = await response.json() as AuthResponse;
    return respBody;
}

//* User Data *//

export async function listReservations(): Promise<ReservationList> {
    const response = await generalRequest("/api/user/list", "POST", "");
    // The server sends null, not [], when there are no reservations.
    const respBody = await response.json() as ReservationList | null;
    return respBody ?? [];
}

//* User Management *//

export async function registerUser(email: string, password: string): Promise<RegistrationResponse> {
    const body = {
        "User": email,
        "Password": password
    };
    const response = await generalRequest("/api/user/register", "POST", body);
    const respBody = await response.json() as RegistrationResponse;
    return respBody;
}

export async function editPassword(
    username: string,
    password: string,
    newPassword: string
): Promise<SuccessResponse> {
    const body = {
        User:        username,
        Password:    password,
        NewPassword: newPassword
    };
    const response = await generalRequest("/api/user/change", "POST", body);
    // On success the server invalidates all existing sessions and sets a new
    // session cookie itself (HttpOnly, so the client never sees the key).
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

/**
 * Makes the user's temporary account permanent. `newPassword` is needed only
 * while the account has its generated password; the server then sets it and
 * rotates the session cookie, as in a password change.
 */
export async function convertAccount(
    username: string,
    newPassword?: string,
): Promise<SuccessResponse> {
    const body = newPassword === undefined
        ? { User: username }
        : { User: username, NewPassword: newPassword };
    const response = await generalRequest("/api/user/convert", "POST", body);
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

export async function deleteUser(
    username: string,
    password: string,
): Promise<SuccessResponse> {
    const body = {
        User:        username,
        Password:    password
    };
    const response = await generalRequest("/api/user/delete", "POST", body);
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

//* Reservation Management *//

export async function makeReservation (
    email: string,
    size: number,
    eventID: string,
    timeslot: number
): Promise<ReservationResponse> {
    const body = {
        "User": email,
        "Size": size,
        "EventId": eventID,
        "Timeslot": timeslot
    };
    // If the user isn't signed in, a successful reservation creates a session:
    // the server sets its cookie on this response.
    const response = await generalRequest("/api/user/reserve", "POST", body);
    const respBody = await response.json() as ReservationResponse;
    return respBody;
}

export async function amendReservation (
    reservationID: string,
    email: string,
    size: number,
    eventID: string,
    timeslot: number
): Promise<ReservationResponse> {
    const body = {
        "Id":   reservationID,
        "User": email,
        "Size": size,
        "EventId": eventID,
        "Timeslot": timeslot
    };
    const response = await generalRequest("/api/user/amend", "POST", body);
    const respBody = await response.json() as ReservationResponse;
    return respBody;
}

export async function cancelReservation (
    reservationID: string,
    email: string,
    eventID: string,
    timeslot: number
): Promise<ReservationResponse> {
    const body = {
        "Id":   reservationID,
        "User": email,
        "Size": 0,
        "EventId": eventID,
        "Timeslot": timeslot
    };
    const response = await generalRequest("/api/user/cancel", "POST", body);
    const respBody = await response.json() as ReservationResponse;
    return respBody;
}

//* Staff API Calls *//

export async function staffSignup(eventID: string): Promise<StaffResponse> {
    const body = {"EventID": eventID};
    const response = await generalRequest("/api/staff/signup", "POST", body);
    const respBody = await response.json() as StaffResponse;
    return respBody;
}

export async function staffCancel(eventID: string): Promise<StaffResponse> {
    const body = {"EventID": eventID};
    const response = await generalRequest("/api/staff/cancel", "POST", body);
    const respBody = await response.json() as StaffResponse;
    return respBody;
}

//* Admin API Calls *//

//* Event Management *//

export async function makeEvent(
    name: string,
    shortDesc: string,
    longDesc: string,
    start: number,
    end: number,
    draft: boolean,
    staffSlots: number,
    timeslots: Map<number, {"Size": number}>
): Promise<EventCreationResponse> {
    const body = (
        {
            "Event": {
                "Name":             name,
                "ShortDescription": shortDesc,
                "LongDescription":  longDesc,
                "Draft":            draft,
                "DtStart":          start,
                "DtEnd":            end,
                "StaffSlots":       staffSlots,
                "Timeslots":        Object.fromEntries(timeslots.entries())
            }
        });
    const response = await generalRequest("/api/admin/create", "POST", body)
    const respBody = await response.json() as EventCreationResponse;
    return respBody;
}

export async function editEvent(
    id: string,
    name: string,
    shortDesc: string,
    longDesc: string,
    start: number,
    end: number,
    draft: boolean,
    staffSlots: number,
    timeslots: Map<number, {"Size": number}>
): Promise<EventCreationResponse> {
    const body = (
        {
            "Event": {
                "ID":               id,
                "Name":             name,
                "ShortDescription": shortDesc,
                "LongDescription":  longDesc,
                "Draft":            draft,
                "DtStart":          start,
                "DtEnd":            end,
                "StaffSlots":       staffSlots,
                "Timeslots":        Object.fromEntries(timeslots.entries())
            }
        });
    const response = await generalRequest("/api/admin/edit", "PUT", body)
    const respBody = await response.json() as EventCreationResponse;
    return respBody;
}

export async function deleteEvent(id: string): Promise<EventCreationResponse> {
    const body = (
        {
            "Event": {
                "ID": id,
            }
        });
    const response = await generalRequest("/api/admin/remove", "POST", body)
    const respBody = await response.json() as EventCreationResponse;
    return respBody;
}

//* Admin Data *//

export async function listEventReservations(id: string): Promise<ReservationList> {
    const body = ({"EventID": id});
    const response = await generalRequest("/api/admin/reservations", "POST", body);
    // The server sends null, not [], when there are no reservations.
    const respBody = await response.json() as ReservationList | null;
    return respBody ?? [];
}

export async function listAllClients(): Promise<ClientListResponse> {
    const response = await generalRequest("/api/admin/users", "POST");
    const respBody = await response.json() as ClientListResponse;
    return respBody;
}

//* Admin User Management *//

export async function adminDeleteUser(
    targetUsername: string,
    adminPassword:  string,
): Promise<SuccessResponse> {
    const body = {
        User:        targetUsername,
        Password:    adminPassword
    };
    const response = await generalRequest("/api/admin/user/delete", "POST", body);
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

export async function changeUserRole(
    targetUsername: string,
    role:           string,
    password:       string,
): Promise<SuccessResponse> {
    const body = {
        User:        targetUsername,
        Role:        role,
        Password:    password
    };
    const response = await generalRequest("/api/admin/user/role", "POST", body);
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

/**
 * Sets a new password for another user. `adminPassword` is the acting admin's
 * own password, which confirms the change. The user's sessions all end.
 */
export async function adminChangeUserPassword(
    targetUsername: string,
    newPassword:    string,
    adminPassword:  string,
): Promise<SuccessResponse> {
    const body = {
        User:        targetUsername,
        Password:    adminPassword,
        NewPassword: newPassword
    };
    const response = await generalRequest("/api/admin/user/password", "POST", body);
    const respBody = await response.json() as SuccessResponse;
    return respBody;
}

export async function adminGetUserReservations(
    targetUsername: string,
    password:       string,
): Promise<ReservationList> {
    const body = {
        User:        targetUsername,
        Password:    password
    };
    const response = await generalRequest("/api/admin/user/list", "POST", body);
    // The server sends null, not [], when there are no reservations.
    const respBody = await response.json() as ReservationList | null;
    return respBody ?? [];
}

//* Admin Reservation Management *//

interface ReservationEmailResponse {
    Email:      string;
    Error:      string;
    ErrorCode?: string;
    ErrorParams?: Record<string, string>;
}

export async function adminAmendReservation(reservationID: string, size: number): Promise<ReservationResponse> {
    const body = { "Id": reservationID, "Size": size };
    const response = await generalRequest("/api/admin/reservation/amend", "POST", body);
    const respBody = await response.json() as ReservationResponse;
    return respBody;
}

export async function adminCancelReservation(reservationID: string): Promise<ReservationResponse> {
    const body = { "Id": reservationID };
    const response = await generalRequest("/api/admin/reservation/cancel", "POST", body);
    const respBody = await response.json() as ReservationResponse;
    return respBody;
}

// The owner's email is never in reservation lists. Each reveal is logged by the server.
export async function adminRevealReservationEmail(reservationID: string): Promise<ReservationEmailResponse> {
    const body = { "Id": reservationID };
    const response = await generalRequest("/api/admin/reservation/email", "POST", body);
    const respBody = await response.json() as ReservationEmailResponse;
    return respBody;
}

//* System Settings *//

/** The system settings any visitor may read. */
export interface PublicSettingsResponse {
    TimeslotIncrementMinutes: number;
    /** Most seats one user may hold at once; 0 means unlimited. */
    MaxSeatsPerUser: number;
}

/** The settings a full administrator may change. */
export interface SystemSettings {
    TimeslotIncrementMinutes: number;
    /** How long past its start a reservation, and past its end an event, is kept. */
    RetentionSeconds: number;
    /** Most seats one user may hold at once; 0 means unlimited. */
    MaxSeatsPerUser: number;
}

/** Every system setting. Only a full administrator may read or change them. */
export interface SystemSettingsResponse extends SystemSettings {
    Error:          string;
    ErrorCode?:     string;
    ErrorParams?:   Record<string, string>;
}

export async function fetchPublicSettings(): Promise<PublicSettingsResponse> {
    const response = await generalRequest("/api/settings", "POST");
    const respBody = await response.json() as PublicSettingsResponse;
    return respBody;
}

export async function fetchSystemSettings(): Promise<SystemSettingsResponse> {
    const response = await generalRequest("/api/admin/settings", "POST");
    const respBody = await response.json() as SystemSettingsResponse;
    return respBody;
}

/**
 * The settings to store. Optional fields that are left out keep their stored
 * value on the server.
 */
export type SystemSettingsUpdate =
    Pick<SystemSettings, "TimeslotIncrementMinutes"> & Partial<Omit<SystemSettings, "TimeslotIncrementMinutes">>;

export async function updateSystemSettings(body: SystemSettingsUpdate): Promise<SystemSettingsResponse> {
    const response = await generalRequest("/api/admin/settings", "PUT", body);
    const respBody = await response.json() as SystemSettingsResponse;
    return respBody;
}
