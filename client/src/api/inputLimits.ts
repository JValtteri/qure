/**
 * Client-side input caps mirroring the backend's request validation.
 * Text limits are applied via `maxLength`, which counts UTF-16 code units.
 */

export const MAX_EMAIL_LENGTH = 254;
export const MAX_PASSWORD_LENGTH = 128;

export const MIN_PARTY_SIZE = 1;
export const MAX_PARTY_SIZE = 100;

export const MAX_EVENT_NAME_LENGTH = 35;
export const MAX_SHORT_DESC_LENGTH = 40;
export const MAX_LONG_DESC_LENGTH = 5000;
export const MAX_TIMESLOTS = 100;
/** A timeslot with 0 seats is closed: it takes no bookings. */
export const MIN_SLOT_SIZE = 0;
export const MAX_SLOT_SIZE = 1000;

export const DEFAULT_TIMESLOT_INCREMENT_MINUTES = 20;
export const MIN_TIMESLOT_INCREMENT_MINUTES = 1;
export const MAX_TIMESLOT_INCREMENT_MINUTES = 720;

/** Retention of expired reservations and events, in seconds. */
export const MIN_RETENTION_SECONDS = 0;
export const MAX_RETENTION_SECONDS = 365 * 24 * 60 * 60;

/** Most seats one user may hold at once. 0 means unlimited. */
export const MIN_SEAT_LIMIT = 0;
export const MAX_SEAT_LIMIT = 10000;
