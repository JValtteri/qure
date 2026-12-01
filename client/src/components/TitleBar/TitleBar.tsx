import { Suspense } from 'react';
import { Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import Frame from '../common/Frame/Frame';
import Spinner from '../Spinner/Spinner';
import LanguageSelector from '../LanguageSelector/LanguageSelector';

import { logout } from '../../api/api';
import { clearCookie } from '../../utils/cookie';
import { useTranslation } from '../../context/TranslationContext';

import './TitleBar.css';


interface Props {
    title?: string;
    icon?: string;
    showLogin: Signal<boolean>;
    user: Signal<{username: string, loggedIn: boolean, role: string}>;
    show: Signal<{eventID: string, view: string}>;
}


function TitleBar({title, icon, showLogin, user, show: show}: Props) {
    useSignals();
    const { t } = useTranslation();

    const handleLogout = async () => {
        try {
            const resp = await logout();
            if (resp.Error) {
                console.warn(resp.Error);
                return;
            }
            clearCookie("sessionKey");
            // eslint-disable-next-line react-hooks/immutability -- preact signal
            user.value = { username: "", loggedIn: false, role: ""};
            // eslint-disable-next-line react-hooks/immutability -- preact signal
            show.value = {eventID: "none", view: ""};
        } catch (error: unknown) {
            const message = error instanceof Error ? error.message : String(error);
            console.warn(message);
        }
    };

    const handleLogin = () => {
        // eslint-disable-next-line react-hooks/immutability -- preact signal
        showLogin.value = true;
    };

    const handleHamburgerMenu = () => {
        // eslint-disable-next-line react-hooks/immutability -- preact signal
        show.value = {
            "eventID": "none",
            "view": show.value.view == "account" ? "" : "account",
        };
    };

    return (
        <Frame className='title'>
            <Suspense fallback={<Spinner />}>
                <img id="logo" src={ icon ? icon : './logo.png' } fetchPriority='low' />
            </Suspense>
            <div />
            <span id='title'>
                {title ? title : "< Title >"}
            </span>

            <LanguageSelector />

            <div hidden={user.value.loggedIn} />
            <button
                id='menu-button'
                onClick={ handleHamburgerMenu }
                hidden={!user.value.loggedIn}
                className={show.value.view == "account" ? 'selected' : ''
            }>
                <div id='user'>
                    {user.value.username.split('@')[0]}
                    {user.value.role === "admin" && "(admin)"}
                    {user.value.role === "staff" && "⭐"}
                </div>
            </button>
            <button hidden={user.value.loggedIn === false} className='mobile' onClick={ handleLogout }>{"🔒"}</button>
            <button hidden={user.value.loggedIn === false} className='no-wrap desktop' onClick={ handleLogout }>{t("login.logout")}</button>
            <button hidden={user.value.loggedIn === true} className='no-wrap' onClick={ handleLogin }>{t("login.login")}</button>
        </Frame>
    )
}

export default TitleBar;
