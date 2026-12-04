// src/components/LanguageSelector.tsx
// Initial version generated with Devstral-small-2:24b

import "./LanguageSelector.css";
import { useTranslation } from "../../context/useTranslation";
import { isLanguage } from "../../context/translations";
import { setLocalStorage } from "../../utils/local_storage";

function LanguageSelector() {
    const { language, setLanguage } = useTranslation();

    return (
        <div>
            <select
                id="language-selector"
                value={language}
                onChange={e => {
                    const nextLanguage = e.target.value;
                    if (!isLanguage(nextLanguage)) {
                        return;
                    }
                    setLanguage(nextLanguage);
                    setLocalStorage("locale", nextLanguage);
                }}
            >
                <option value="fi">🇫🇮</option>
                <option value="sv">🇸🇪</option>
                <option value="en">🇬🇧</option>
            </select>
        </div>
    );
};

export default LanguageSelector;
