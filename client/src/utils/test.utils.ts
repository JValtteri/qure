import { describe, expect, test } from '@jest/globals';
import { dateAndTimeToPosix, posixToDate, posixToDateAndTime, posixToLongDate, posixToTime, staffCountClass, validEmail, freeCountClass, countSlots } from '../utils/utils';

describe("dateAndTimeToPosix", () => {
    test("make date", () => {
        const date = "2025-11-10";
        const time = "21:19";
        const out = 1762809540 + timezoneOffset();
        expect(dateAndTimeToPosix(date, time)).toEqual(out);
    });
});

describe("posixToDateAndTime", () => {
    test("parse to date", () => {
        const posix = 1762809540 + timezoneOffset();
        const expected = "21:19 10.11.2025";
        expect(posixToDateAndTime(posix)).toEqual(expected);
    });
});

describe("posixToTime", () => {
    test("parse to time", () => {
        const posix = 1762809540 + timezoneOffset();
        const expected = "21:19";
        expect(posixToTime(posix)).toEqual(expected);
    });
});

describe("posixToDate", () => {
    test("returns the local date, matching dateAndTimeToPosix", () => {
        // Near midnight the local date differs from the UTC date in most timezones.
        for (const time of ["00:30", "23:30"]) {
            const posix = dateAndTimeToPosix("2025-11-10", time);
            expect(posixToDate(posix)).toEqual("2025-11-10");
            expect(dateAndTimeToPosix(posixToDate(posix), posixToTime(posix))).toEqual(posix);
        }
    });
});

describe("validEmail", () => {
    test("minimal valid", () => {
        const email = "a@b.c";
        expect(validEmail(email)).toEqual(true);
    });
    test("invalid domain", () => {
        const email = "a@bc";
        expect(validEmail(email)).toEqual(false);
    });
    test("invalid .. in domain", () => {
        const email = "a@b..c";
        expect(validEmail(email)).toEqual(false);
    });
    test("invalid .. after domain", () => {
        const email = "a@b.c..";
        expect(validEmail(email)).toEqual(false);
    });
    test("missing local", () => {
        const email = "@b.c";
        expect(validEmail(email)).toEqual(false);
    });
    test("missing domain", () => {
        const email = "a@";
        expect(validEmail(email)).toEqual(false);
    });
});

function timezoneOffset(): number {
    const now = new Date();
    const timezoneOffsetMinutes = now.getTimezoneOffset();
    const timezoneOffsetSeconds = timezoneOffsetMinutes*60;
    return timezoneOffsetSeconds;
}

describe("staffCountClass", () => {
    test("is red with no staff", () => {
        expect(staffCountClass(0)).toBe("staff-count-none");
    });
    test("is orange with one staff member", () => {
        expect(staffCountClass(1)).toBe("staff-count-low");
    });
    test("is uncolored with two or more", () => {
        expect(staffCountClass(2)).toBeUndefined();
        expect(staffCountClass(10)).toBeUndefined();
    });
});

describe("freeCountClass", () => {
    test("is uncolored for a closed timeslot with no seats", () => {
        expect(freeCountClass(0, 0)).toBeUndefined();
    });
    test("is red when no places are free", () => {
        expect(freeCountClass(4, 0)).toBe("free-count-none");
    });
});

describe("countSlots", () => {
    test("a closed timeslot adds no seats and no free places", () => {
        const timeslots = new Map([
            [1, { Size: 4, Reserved: 1 }],
            // Closed after two seats were booked: they stay, but the slot offers nothing.
            [2, { Size: 0, Reserved: 2 }],
        ]);
        const { totalSlots, totalReservedSlots } = countSlots(timeslots);
        expect(totalSlots).toBe(4);
        expect(totalSlots - totalReservedSlots).toBe(3);
    });
});

describe("posixToLongDate", () => {
    // Noon UTC is the same calendar day from UTC-11 to UTC+11.
    const noonUtc = Date.UTC(2026, 5, 15, 12) / 1000;

    test("formats the date in the given language", () => {
        expect(posixToLongDate(noonUtc, "en")).toEqual("June 15, 2026");
        expect(posixToLongDate(noonUtc, "fi")).toEqual("15. kesäkuuta 2026");
        expect(posixToLongDate(noonUtc, "sv")).toEqual("15 juni 2026");
    });

    test("returns nothing for a missing time", () => {
        expect(posixToLongDate(0, "en")).toEqual("");
    });
});
