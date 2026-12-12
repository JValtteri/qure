import type { AuthResponse } from "./api";
import type { TemporaryAccount } from "../state/appState";

/** The temporary account an auth reply describes, if it is one. Kept out of
 * api.ts so tests that mock the API calls still get the real mapping. */
export function temporaryAccountOf(auth: AuthResponse): TemporaryAccount | undefined {
    if (!auth.IsTemporary) {
        return undefined;
    }
    return { expiresDt: auth.ExpiresDt ?? 0, generatedPassword: auth.GeneratedPassword ?? false };
}
