/** The ids of the two password inputs of a NewPasswordDialog with the given id prefix. */
export function newPasswordFieldIds(idPrefix: string): [string, string] {
    return [`${idPrefix}-new-password`, `${idPrefix}-new-password2`];
}
