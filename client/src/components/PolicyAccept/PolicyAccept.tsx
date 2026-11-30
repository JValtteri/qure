import './PolicyAccept.css';

import { useTranslation } from "../../context/TranslationContext"
import PrivacyPolicy from "../PrivacyPolicy/PrivacyPolicy"

interface Props {
    hidden?: boolean
    onChange: (e: boolean)=>void
    id?: string
    className?: string
}

function PolicyAccept({hidden, onChange, id, className}: Props) {
    const {t} = useTranslation();
    const handleChanged = (e: React.ChangeEvent<HTMLInputElement>) => {
        onChange(e.target.checked)
    }

    return (
        <div id={id} className={`gdpr-label ${className}`} hidden={hidden}>
            <label htmlFor="gdpr-accept">
                {t("login.policy")} <input id="gdpr-accept" type="checkbox" onChange={handleChanged}></input>
            </label>
            <PrivacyPolicy />
        </div>
    )
}

export default PolicyAccept;
