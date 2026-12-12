import { useEffect, useRef } from 'react';

/*
 * Esc closes the topmost open layer only: a popup over the reservation form
 * closes first, and the next Esc closes the form. Layers stack in the order
 * they became active.
 */
type Handler = { current: () => void };

const stack: Handler[] = [];

function onKeyDown(event: KeyboardEvent) {
    if (event.key !== 'Escape' || event.defaultPrevented || event.isComposing) {
        return;
    }
    const top = stack[stack.length - 1];
    if (top === undefined) {
        return;
    }
    event.preventDefault();
    top.current();
}

/** Calls `onEscape` when Esc is pressed while `active` and on top of the stack. */
export function useEscape(active: boolean, onEscape: (() => void) | undefined) {
    const handler = useRef(onEscape ?? (() => {}));
    useEffect(() => {
        handler.current = onEscape ?? (() => {});
    });

    const enabled = active && onEscape !== undefined;
    useEffect(() => {
        if (!enabled) {
            return;
        }
        if (stack.length === 0) {
            document.addEventListener('keydown', onKeyDown);
        }
        stack.push(handler);
        return () => {
            const index = stack.lastIndexOf(handler);
            if (index !== -1) {
                stack.splice(index, 1);
            }
            if (stack.length === 0) {
                document.removeEventListener('keydown', onKeyDown);
            }
        };
    }, [enabled]);
}
