// Function is timezone aware

const SECONDS_IN_DAY = 60*60*24

export function dateAndTimeToPosix(dateValue: string, startTimeValue: string): number {
    const dateTimeString = `${dateValue}T${startTimeValue}`;
    const dateObject = new Date(dateTimeString);
    if (isNaN(dateObject.getTime())) {
        throw new Error(`Invalid date or time input: '${dateTimeString}'`);
    }
    const posixTimestamp = Math.floor(dateObject.getTime() / 1000);
    return posixTimestamp;
}

// Produces a printable european style date and 24 hour time
export function posixToDateAndTime(posix: number): string {
    if (typeof posix !== "number" || !Number.isFinite(posix) || posix <= 0) {
        return "";
    }
    try {
        const obj = new Date(posix * 1000);
        const str = new Intl.DateTimeFormat("de-DE", {
            dateStyle: "medium",
            timeStyle: "short",
        }).format(obj);
        const time = str.split(", ")[1];
        const date = str.split(", ")[0];
        return `${time} ${date}`;
    } catch {
        return "";
    }
}

// Produces a printable european style 24 hour time
export function posixToTime(posix: number): string {
    if (typeof posix !== "number" || !Number.isFinite(posix) || posix <= 0) {
        return "";
    }
    try {
        const obj = new Date(posix * 1000);
        const str = new Intl.DateTimeFormat("de-DE", {
        timeStyle: "short",
        }).format(obj);
        return str;
    } catch {
        return "";
    }
}

// Produces a long, localised date such as "June 15, 2026" in the local timezone
export function posixToLongDate(posix: number, language: string): string {
    if (typeof posix !== "number" || !Number.isFinite(posix) || posix <= 0) {
        return "";
    }
    try {
        return new Intl.DateTimeFormat(language, { dateStyle: "long" }).format(new Date(posix * 1000));
    } catch {
        return "";
    }
}

// Produces a date compatible with date input field value
export function posixToDate(posix: number): string {
    if (typeof posix !== "number" || !Number.isFinite(posix) || posix <= 0) {
        return "";
    }
    try {
        // Local date, to match posixToTime and dateAndTimeToPosix (toISOString would give the UTC date)
        const d = new Date(posix * 1000);         // POSIX to JS Date (ms)
        const pad = (n: number) => String(n).padStart(2, "0");
        return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;  // e.g. "2026-01-09"
    } catch {
        return "";
    }
}

// Returns current POSIX timestamp
export function posixNow(): number {
    const d = new Date();
    return d.getTime()/1000;
}

// Returs true, if given POSIX is in the past
export function isPast(time: number): boolean {
    const now = posixNow();
    return time < now;
}

export function cycleDay(endTT: number) {
    endTT = endTT + SECONDS_IN_DAY;
    return endTT;
}

export function countSlots(timeslots: Map<number, { Size: number; Reserved: number; }>) {
    let totalSlots = 0;
    let totalReservedSlots = 0;
    for (const data of timeslots.values()) {
        totalSlots = totalSlots + data.Size;
        // A slot lowered below its bookings (to 0 it is closed) keeps them,
        // but has no free places: count at most its size as taken.
        totalReservedSlots = totalReservedSlots + Math.min(data.Reserved, data.Size);
    }
    return { totalSlots, totalReservedSlots };
}

/**
 * CSS class that colors a free-places count: green when more than half of
 * the places are free, red when none are.
 */
export function freeCountClass(total: number, free: number): string | undefined {
    if (total <= 0) return undefined;
    if (free <= 0) return "free-count-none";
    if (free * 2 > total) return "free-count-plenty";
    return undefined;
}

/**
 * CSS class that colors a staff count: red when nobody is signed up as staff,
 * orange when only one is.
 */
export function staffCountClass(staff: number): string | undefined {
    if (staff <= 0) return "staff-count-none";
    if (staff === 1) return "staff-count-low";
    return undefined;
}

export function validEmail(email: string): boolean {
    try {
        const [local, domain] = email.split('@');
        if (local.length < 1 || local.length > 64 || domain.length > 63) {
            return false
        }
        const splitDomain = domain.split('.');
        if (splitDomain.length < 2) {
            return false
        }
        for (const elem of splitDomain) {
            if ( elem.length === 0 ) {
                return false;
            }
        }
    } catch (error) {
        console.warn(`Invalid email: '${email}' ; ${error}`)
        return false;
    }
    return true
}
