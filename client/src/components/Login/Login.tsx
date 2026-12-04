import './Login.css';

import { useState } from 'react';
import { Signal } from '@preact/signals-react';
import { useSignals } from "@preact/signals-react/runtime";

import { login, registerUser } from '../../api/api';
import { useTranslation } from '../../context/TranslationContext';
import { closeLoginDialog, loginSucceeded } from '../../state/appState';

import Dialog from '../common/Dialog/Dialog';
import PolicyAccept from '../PolicyAccept/PolicyAccept';



interface Props {
    showLogin: Signal<boolean>;
}

function LoginDialog({showLogin}: Props) {
  useSignals();
  const {t} = useTranslation();

  const [username, setUsername] = useState("");
  const [password, setPassword] = useState("");
  const [password2, setPassword2] = useState("");
  const [newAccount, setNewAccount] = useState(false);
  const [registerErr, setRegisterErr] = useState("");
  const [policyAccepted, setPolicyAccepted] = useState(false);

  const emailInput = document.getElementById("email");
  const passInput = document.getElementById("password");
  const passInput2 = document.getElementById("password-confirm");

  const submit = async () => {
    let auth = null;
    try {
        auth = await login(username, password);
    } catch (error: unknown) {
        console.warn(error instanceof Error ? error.message : String(error));
    }
    if ( auth != null ) {
      loginSucceeded(username, auth.Role);
      removeWrongLabelFromCredentials(emailInput, passInput);
      setPassword("");
    } else {
      labelWrongCredentials(emailInput, passInput);
    }
  };

  const signUp = async () => {
      if (password != password2) {
          passInput2?.classList.add("wrong");
          return;
      }
      if (!policyAccepted) {
        setRegisterErr(t("error.concent.full")); //Please accept the privacy policy"));
        return;
      }
      passInput2?.classList.remove("wrong");

      try {
        const reg = await registerUser(username, password);
        setRegisterErr(t(reg.Error));
        if (reg.Error) {
            return;
        }
        loginSucceeded(username, "");
        setNewAccount(false);
      } catch (error: unknown) {
        const message = error instanceof Error ? error.message : String(error);
        setRegisterErr(t(message));
        console.warn(message);
      }
  }

  const handleNewAccount = (e: React.ChangeEvent<HTMLInputElement>) => {
    setNewAccount(e.target.checked);
    setRegisterErr("");
  }

  const handleSubmit = (e: React.FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    if (newAccount) {
      void signUp();
    } else {
      void submit();
    }
  }

  return(
    <Dialog hidden={ showLogin.value===false }>
      <form className='login grid' onSubmit={handleSubmit} autoComplete="on" noValidate>
        <label id='email-label' htmlFor="email">{t("common.email")}:</label>
        <input
          type="text"
          id="email"
          name="username"
          autoComplete="username"
          value={username}
          onChange={e => setUsername(e.target.value)}
          required
        />
        <label id='password-label' htmlFor="password">{t("common.password")}:</label>
        <input
          type="password"
          id="password"
          name="password"
          autoComplete={newAccount ? "new-password" : "current-password"}
          className='password'
          value={password}
          onChange={e => setPassword(e.target.value)}
          required
        />
        <label id='password-confirm-label' htmlFor="password-confirm" hidden={!newAccount}>{t("user.confirm-password")}:</label>
        <input
          type="password"
          id="password-confirm"
          name="password-confirm"
          autoComplete="new-password"
          value={password2}
          onChange={e => setPassword2(e.target.value)}
          hidden={!newAccount}
        />
        <div className='new-account'>
          <label htmlFor="new-account">{t("login.new account")}:</label>
          <input id="new-account" type="checkbox" checked={newAccount} onChange={handleNewAccount} ></input>
        </div>
        <PolicyAccept id="policy-accept" hidden={!newAccount} onChange={setPolicyAccepted} />
        <div className='buttons'>
          <button type="submit" hidden={newAccount} className='selected'>{t("login.login")}</button>
          <button type="submit" hidden={!newAccount} className='selected'>{t("login.signup")}</button>
          <button type="button" onClick={ closeLoginDialog }>{t("common.cancel")}</button>
        </div>
        <div id="register-error">{registerErr}</div>
      </form>
    </Dialog>
  )
}

export default LoginDialog;

function labelWrongCredentials(emailInput: HTMLElement | null, passInput: HTMLElement | null) {
  emailInput?.classList.add("wrong");
  passInput?.classList.add("wrong");
}

function removeWrongLabelFromCredentials(emailInput: HTMLElement | null, passInput: HTMLElement | null) {
  emailInput?.classList.remove("wrong");
  passInput?.classList.remove("wrong");
}
