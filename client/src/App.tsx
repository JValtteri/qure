import './App.css'

import { lazy, Suspense, useEffect, useRef, useState } from 'react';
import { signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import { fetchEvents, type EventResponse } from './api/api';

import Spinner from './components/Spinner/Spinner';
import TitleBar from './components/TitleBar/TitleBar'
import { resumeSession } from './components/common/utils';

const EventList = lazy( () => import('./components/EventList/EventList'));
const DetailCard = lazy(() => import('./components/DetailCard/DetailCard'));
const LoginDialog = lazy(() => import('./components/Login/Login'));
const EventCreation = lazy(() => import('./components/EventCreation/EventCreation'));
const UserForm = lazy( () => import('./components/UserForm/UserForm'));
const Popup = lazy(() => import('./components/Popup/Popup'));


const showLogin = signal( false );
const show = signal({eventID: "none", view: ""});
const user = signal({username: "", loggedIn: false, role: ""});
const requestedUpdate = signal(true);


function App() {
    useSignals();

    const [errorVisible, setErrorVisible] = useState(false);
    const [serverError, setServerError] = useState("");
    const [events, setEvents] = useState(new Array<EventResponse>());
    const eventsGeneration = useRef(0);
    const previousAuth = useRef("");

    const authKey = `${user.value.loggedIn}|${user.value.username}|${user.value.role}`;

    const updateEventsHandler = () => {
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
    };

    useEffect(() => {
        resumeSession(setServerError, setErrorVisible, user, showLogin);
    }, []);

    useEffect(() => {
        if (previousAuth.current && previousAuth.current !== authKey) {
            eventsGeneration.current += 1;
            setEvents([]);
        }
        previousAuth.current = authKey;
        void updateEventsHandler();
        // requestedUpdate.value is a preact signal read via useSignals(); it must trigger refetch.
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [requestedUpdate.value, authKey]);

    const visibleEvents = canSeeDrafts(user.value.role)
        ? events
        : events.filter(event => !event.Draft);

    return (
        <>
            <div className='view'>
                <TitleBar title='' showLogin={showLogin} user={user} show={show}/>
                <Suspense fallback={<Spinner />}>
                    <EventList show={show} items={visibleEvents} user={user} update={ updateEventsHandler } />
                </Suspense>
                <Suspense fallback={<Spinner />}>
                    {(show.value.eventID != "none" && show.value.view == "" ) &&
                        <DetailCard show={show} user={user} requestedUpdate={requestedUpdate} />}
                    {["account", "inspect"].includes(show.value.view) &&
                        <UserForm user={user} show={show} requestedUpdate={requestedUpdate} />}
                    {show.value.view == "editor" &&
                        <EventCreation show={show} update={ updateEventsHandler } />}
                </Suspense>
            </div>
            <Suspense>
                { showLogin &&
                    <LoginDialog showLogin={showLogin} user={user}/> }
                { errorVisible &&
                    <Popup show={errorVisible} onHide={() => setErrorVisible(false)} className='error'>
                        {serverError}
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
