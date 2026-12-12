import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

import { signal } from '@preact/signals-react';
import TimeslotList from './TimeslotList';

const start = 4102444800;

function renderSlot(size: number, reserved: number) {
    const timeslots = new Map([[start, { Size: size, Reserved: reserved }]]);
    render(<TimeslotList timeslots={timeslots} selectedSlot={signal(0)} />);
    return screen.getByText(`${size - reserved}/${size}`);
}

describe('TimeslotList free count', () => {
    test('shows free over total with a Free label', () => {
        expect(renderSlot(10, 3).parentElement).toHaveTextContent('event.free: 7/10');
    });

    test('colors the count green when more than half the places are free', () => {
        expect(renderSlot(10, 4)).toHaveClass('free-count-plenty');
    });

    test('colors the count red when no places are free', () => {
        expect(renderSlot(10, 10)).toHaveClass('free-count-none');
    });

    test('a closed timeslot shows 0/0 even when it still holds reservations', () => {
        const timeslots = new Map([[start, { Size: 0, Reserved: 2 }]]);
        render(<TimeslotList timeslots={timeslots} selectedSlot={signal(0)} />);
        expect(screen.getByText('0/0').parentElement).toHaveTextContent('event.free: 0/0');
    });
});

describe('TimeslotList closed timeslots', () => {
    function renderSlots() {
        const open = start + 1200;
        const timeslots = new Map([
            [start, { Size: 0, Reserved: 0 }],
            [open, { Size: 5, Reserved: 0 }],
        ]);
        const selectedSlot = signal(-1);
        render(<TimeslotList timeslots={timeslots} selectedSlot={selectedSlot} />);
        const [closedCard, openCard] = Array.from(document.querySelectorAll('.timeslot-list-card'));
        return { selectedSlot, closedCard, openCard, open };
    }

    test('is marked disabled and labelled closed', () => {
        const { closedCard, openCard } = renderSlots();
        expect(closedCard).toHaveAttribute('aria-disabled', 'true');
        expect(closedCard).toHaveClass('timeslot-closed');
        expect(closedCard).toHaveTextContent('event.closed');
        expect(openCard).not.toHaveAttribute('aria-disabled');
        expect(openCard).not.toHaveTextContent('event.closed');
    });

    test('cannot be selected, while an open one can', () => {
        const { selectedSlot, closedCard, openCard, open } = renderSlots();
        fireEvent.click(closedCard);
        expect(selectedSlot.value).toBe(-1);
        fireEvent.click(openCard);
        expect(selectedSlot.value).toBe(open);
    });

    test('stays selectable when it holds the user\'s own reservation', () => {
        const timeslots = new Map([[start, { Size: 0, Reserved: 2 }]]);
        const selectedSlot = signal(-1);
        render(<TimeslotList timeslots={timeslots} selectedSlot={selectedSlot} ownSlots={new Set([start])} />);
        const card = document.querySelector('.timeslot-list-card')!;
        expect(card).not.toHaveAttribute('aria-disabled');
        expect(card).toHaveTextContent('event.your reservation');
        fireEvent.click(card);
        expect(selectedSlot.value).toBe(start);
    });
});
