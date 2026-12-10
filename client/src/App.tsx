import './App.css'

import { lazy, Suspense, useCallback, useEffect, useRef, useState } from 'react';
import { useSignals } from "@preact/signals-react/runtime";

import { fetchEvents, type EventResponse } from './api/api';
import { requestErrorText } from './api/serverError';
import { useTranslation } from './context/useTranslation';
import { requestedUpdate, show, showLogin, user } from './state/appState';

import Spinner from './components/Spinner/Spinner';
import TitleBar from './components/TitleBar/TitleBar'
import { resumeSession } from './components/common/utils';

const EventList = lazy( () => import('./components/EventList/EventList'));
const DetailCard = lazy(() => import('./components/DetailCard/DetailCard'));
const LoginDialog = lazy(() => import('./components/Login/Login'));
const EventCreation = lazy(() => import('./components/EventCreation/EventCreation'));
const UserForm = lazy( () => import('./components/UserForm/UserForm'));
const Popup = lazy(() => import('./components/Popup/Popup'));


function App() {
    useSignals();
    const {t} = useTranslation();

    const [errorVisible, setErrorVisible] = useState(false);
    const [serverError, setServerError] = useState<unknown>(null);
    const [events, setEvents] = useState(new Array<EventResponse>());
    const eventsGeneration = useRef(0);
    const previousAuth = useRef("");

    const authKey = `${user.value.loggedIn}|${user.value.username}|${user.value.role}`;
    const refreshToken = requestedUpdate.value;

    const updateEventsHandler = useCallback(() => {
        const request = ++eventsGeneration.current;
        return fetchEvents()
            .then(value => {
                if (request == eventsGeneration.current && value != null) {
                    setEvents(value);
                }
            })
            .catch((error: unknown) => {
                const message = error instanceof Error ? error.message : String(error);
                console.warn(message);
            });
    }, []);

    useEffect(() => {
        void resumeSession(error => {
            setServerError(error);
            setErrorVisible(true);
        });
    }, []);

    useEffect(() => {
        if (previousAuth.current && previousAuth.current !== authKey) {
            eventsGeneration.current += 1;
            setEvents([]);
        }
        previousAuth.current = authKey;
        void updateEventsHandler();
    }, [refreshToken, authKey, updateEventsHandler]);

    const visibleEvents = canSeeDrafts(user.value.role)
        ? events
        : events.filter(event => !event.Draft);

    return (
        <>
            <div className='view'>
                <TitleBar title='' user={user} show={show}/>
                <Suspense fallback={<Spinner />}>
                    <EventList show={show} items={visibleEvents} user={user} update={ updateEventsHandler } />
                </Suspense>
                <Suspense fallback={<Spinner />}>
                    {(show.value.eventID != "none" && show.value.view == "" ) &&
                        <DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />}
                    {["account", "inspect"].includes(show.value.view) &&
                        <UserForm user={user} show={show} />}
                    {show.value.view == "editor" &&
                        <EventCreation
                            key={show.value.eventID}
                            show={show}
                            update={ updateEventsHandler }
                            requestedUpdate={requestedUpdate} />}
                </Suspense>
            </div>
            <Suspense>
                { showLogin &&
                    <LoginDialog showLogin={showLogin}/> }
                { errorVisible &&
                    <Popup show={errorVisible} onHide={() => setErrorVisible(false)} className='error'>
                        {requestErrorText(t, serverError)}
                    </Popup>
                }
            </Suspense>
        </>
    )
}

function canSeeDrafts(role: string): boolean {
    return role === "admin" || role === "staff";
}

export default App
