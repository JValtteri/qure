import '@testing-library/jest-dom/jest-globals';
import { describe, expect, test } from '@jest/globals';
import { render, screen } from '@testing-library/react';

import MarkdownRenderer from './MarkdownRenderer';

describe('MarkdownRenderer', () => {
    test('renders markdown images inside a markdown-content wrapper', () => {
        render(<MarkdownRenderer content={'![big](https://example.com/big.png)'} />);

        const img = screen.getByRole('img', { name: 'big' });
        expect(img).toHaveAttribute('src', 'https://example.com/big.png');

        const wrapper = img.closest('.markdown-content');
        expect(wrapper).not.toBeNull();
    });
});
