import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { render, screen } from '@testing-library/react';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

import type { EventResponse } from '../../api/api';
import { show, user } from '../../state/appState';
import EventList from './EventList';

const start = 4102444800;

function event(id: number, size: number, reserved: number): EventResponse {
    return {
        ID: id,
        Name: `Event ${id}`,
        ShortDescription: 'Short',
        LongDescription: 'Long',
        Draft: false,
        DtStart: start + id,
        DtEnd: start + id + 3600,
        StaffSlots: 0,
        Staff: 0,
        Timeslots: { [start + id]: { Size: size, Reserved: reserved } },
    };
}

function renderCount(size: number, reserved: number) {
    render(<EventList items={[event(1, size, reserved)]} show={show} user={user} update={async () => {}} />);
    return screen.getByText(`${size - reserved}/${size}`);
}

describe('EventList free count', () => {
    test('shows free over total with a Free label', () => {
        const count = renderCount(10, 3);
        expect(count.parentElement).toHaveTextContent('event.free: 7/10');
    });

    test('colors the count green when more than half the places are free', () => {
        expect(renderCount(10, 4)).toHaveClass('free-count-plenty');
    });

    test('leaves the count uncolored at exactly half free', () => {
        const count = renderCount(10, 5);
        expect(count).not.toHaveClass('free-count-plenty');
        expect(count).not.toHaveClass('free-count-none');
    });

    test('colors the count red when no places are free', () => {
        expect(renderCount(10, 10)).toHaveClass('free-count-none');
    });
});
