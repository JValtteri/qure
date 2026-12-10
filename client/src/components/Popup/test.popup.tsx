import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react';

import Popup from './Popup';

// Jest resolves the browser (ESM) builds of signals; use their CJS builds instead.
jest.mock('@preact/signals-core', () => jest.requireActual('../../../node_modules/@preact/signals-core/dist/signals-core.js'));
jest.mock('@preact/signals-react', () => jest.requireMock('@preact/signals-core'));
jest.mock('@preact/signals-react/runtime', () => jest.requireActual('../../../node_modules/@preact/signals-react/runtime/dist/runtime.js'));

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

describe('Popup', () => {
    test('the close button label is translated', () => {
        const onHide = jest.fn();
        render(<Popup show={true} onHide={onHide}>Message</Popup>);

        fireEvent.click(screen.getByRole('button', { name: 'common.ok' }));

        expect(onHide).toHaveBeenCalled();
        expect(screen.queryByText('Ok')).not.toBeInTheDocument();
    });
});
