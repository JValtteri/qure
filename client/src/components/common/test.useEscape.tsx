import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render } from '@testing-library/react';

import ConfirmDialog from './ConfirmDialog/ConfirmDialog';
import Dialog from './Dialog/Dialog';

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

function pressEscape() {
    fireEvent.keyDown(document, { key: 'Escape' });
}

describe('Esc on dialogs', () => {
    test('Esc cancels an open confirmation dialog', () => {
        const onCancel = jest.fn();
        const onConfirm = jest.fn();
        render(<ConfirmDialog hidden={false} onCancel={onCancel} onConfirm={onConfirm}>Sure?</ConfirmDialog>);

        pressEscape();

        expect(onCancel).toHaveBeenCalledTimes(1);
        expect(onConfirm).not.toHaveBeenCalled();
    });

    test('a hidden confirmation dialog ignores Esc', () => {
        const onCancel = jest.fn();
        render(<ConfirmDialog hidden={true} onCancel={onCancel} onConfirm={() => {}}>Sure?</ConfirmDialog>);

        pressEscape();

        expect(onCancel).not.toHaveBeenCalled();
    });

    test('other keys do nothing', () => {
        const onCancel = jest.fn();
        render(<ConfirmDialog hidden={false} onCancel={onCancel} onConfirm={() => {}}>Sure?</ConfirmDialog>);

        fireEvent.keyDown(document, { key: 'Enter' });

        expect(onCancel).not.toHaveBeenCalled();
    });

    test('Esc closes only the dialog opened last', () => {
        const onBottom = jest.fn();
        const onTop = jest.fn();
        const view = (topOpen: boolean) => (
            <>
                <Dialog onEscape={onBottom}>Bottom</Dialog>
                <Dialog hidden={!topOpen} onEscape={onTop}>Top</Dialog>
            </>
        );
        const { rerender } = render(view(false));
        rerender(view(true));

        pressEscape();
        expect(onTop).toHaveBeenCalledTimes(1);
        expect(onBottom).not.toHaveBeenCalled();

        rerender(view(false));
        pressEscape();
        expect(onBottom).toHaveBeenCalledTimes(1);
        expect(onTop).toHaveBeenCalledTimes(1);
    });

    test('a dialog without an Esc handler does not take Esc from the one below', () => {
        const onBottom = jest.fn();
        render(
            <>
                <Dialog onEscape={onBottom}>Bottom</Dialog>
                <Dialog>No handler</Dialog>
            </>
        );

        pressEscape();

        expect(onBottom).toHaveBeenCalledTimes(1);
    });
});
