import { describe, expect, test } from '@jest/globals';

import { temporaryAccountOf } from './temporaryAccount';

const base = { User: 'guest@example.com', Authenticated: true, Role: 'guest', Error: '' };

describe('temporaryAccountOf', () => {
    test('maps a temporary account reply', () => {
        expect(temporaryAccountOf({ ...base, IsTemporary: true, ExpiresDt: 1799687717, GeneratedPassword: true }))
            .toEqual({ expiresDt: 1799687717, generatedPassword: true });
    });

    test('a temporary account without GeneratedPassword has a chosen password', () => {
        expect(temporaryAccountOf({ ...base, IsTemporary: true, ExpiresDt: 1799687717 }))
            .toEqual({ expiresDt: 1799687717, generatedPassword: false });
    });

    test('a normal account reply has no temporary account', () => {
        expect(temporaryAccountOf(base)).toBeUndefined();
    });
});
