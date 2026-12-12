import { authenticate } from "../../api/api";
import { temporaryAccountOf } from "../../api/temporaryAccount";
import { sessionRestored } from "../../state/appState";


export async function resumeSession(
    onError?: (error: unknown) => void,
): Promise<void> {
    try {
        const auth = await authenticate();
        if ( auth != null ) {
            sessionRestored(auth.User, auth.Role, temporaryAccountOf(auth));
        }
    } catch (error: unknown) {
        console.warn(error instanceof Error ? error.message : String(error));
        onError?.(error);
    }
}
