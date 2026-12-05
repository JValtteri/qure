import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { fireEvent, render, screen } from '@testing-library/react';

import GenericTable from './GenericTable';

jest.mock('../../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

interface Row {
    Id: string;
    Name: string;
    Count: number;
}

const columns: (keyof Row)[] = ['Name', 'Count'];
const rows: Row[] = [
    { Id: 'b', Name: 'Beta', Count: 2 },
    { Id: 'a', Name: 'Alpha', Count: 1 },
];

function names(container: HTMLElement): (string | null)[] {
    return Array.from(container.querySelectorAll('tbody tr')).map(
        row => row.querySelector('td')?.textContent ?? null
    );
}

describe('GenericTable input changes', () => {
    test('turning sorting on re-sorts the current rows', () => {
        const { container, rerender } = render(
            <GenericTable data={rows} columns={columns} rowKey="Id" sortable={false} defaultSortColumn="Name" />
        );
        expect(names(container)).toEqual(['Beta', 'Alpha']);

        rerender(
            <GenericTable data={rows} columns={columns} rowKey="Id" sortable={true} defaultSortColumn="Name" />
        );

        expect(names(container)).toEqual(['Alpha', 'Beta']);
    });

    test('filtering narrows the rows by the first column', () => {
        render(
            <GenericTable data={rows} columns={columns} rowKey="Id" filterable={true} sortable={false} />
        );

        expect(screen.getByText('Beta')).toBeInTheDocument();
        expect(screen.getByText('Alpha')).toBeInTheDocument();

        fireEvent.change(screen.getByRole('textbox'), { target: { value: 'Bet' } });

        expect(screen.queryByText('Alpha')).not.toBeInTheDocument();
        expect(screen.getByText('Beta')).toBeInTheDocument();
    });
});
