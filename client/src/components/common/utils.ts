import { Signal } from "@preact/signals-react";
import { authenticate, fetchEvent, type EventResponse } from "../../api/api";
import { sessionRestored } from "../../state/appState";


export function loadDetails(
    show: Signal<{ eventID: string; view: string}>,
    loadingEvents: Signal<boolean>,
    setEventDetails: React.Dispatch<React.SetStateAction<EventResponse>>
) {
    return async () => {
        // If no event is selected, don't make a request
        if (show.value.eventID === "none") {
            return;
        }
        if (loadingEvents.value == true) {
            return;
        }
        loadingEvents.value = true;

        try {
            const details = await fetchEvent(`${show.value.eventID}`);
            setEventDetails(details);
        } catch (error: any) {
            console.warn(error.message);
        }
        loadingEvents.value = false;
    };
}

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
