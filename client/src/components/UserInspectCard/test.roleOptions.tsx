import '@testing-library/jest-dom/jest-globals';
import { describe, expect, jest, test } from '@jest/globals';
import { render, screen } from '@testing-library/react';

import type { ClientResponse } from '../../api/api';
import UserInspectCard from './UserInspectCard';

jest.mock('../../context/useTranslation', () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

function client(role: string): ClientResponse {
    return {
        Id: 'client-1',
        Email: 'person@example.com',
        Role: role,
        CreatedDt: 4102444800,
        ExpiresDt: 4102444800,
        IsTemporary: false,
    };
}

function renderCard(role: string) {
    render(
        <UserInspectCard
            client={client(role)}
            hidden={false}
            onDelete={jest.fn()}
            onRoleChange={jest.fn()}
            onChangePassword={jest.fn()}
            onClose={jest.fn()}
        />
    );
    return screen.getByRole('combobox') as HTMLSelectElement;
}

describe('UserInspectCard role options', () => {
    test('only exposes the roles the backend accepts', () => {
        const select = renderCard('admin');
        const values = Array.from(select.options).map((option) => option.value);

        expect(values.sort()).toEqual(['admin', 'guest', 'staff', 'user']);
    });

    test('an existing guest role is still displayed', () => {
        const select = renderCard('guest');

        expect(select.value).toBe('guest');
        expect(Array.from(select.options).map((option) => option.value)).toContain('guest');
    });
});
