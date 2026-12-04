import { authenticate } from "../../api/api";
import { sessionRestored } from "../../state/appState";


export async function resumeSession(
    setServerError?: React.Dispatch<React.SetStateAction<string>>,
    setErrorVisible?: React.Dispatch<React.SetStateAction<boolean>>
): Promise<void> {
    try {
        const auth = await authenticate();
        if ( auth != null ) {
            sessionRestored(auth.User, auth.Role);
        }
    } catch (error: unknown) {
        const message = error instanceof Error ? error.message : String(error);
        if (setServerError) {
            setServerError(message);
        }
        if (setErrorVisible) {
            setErrorVisible(true);
        }
    }
}
