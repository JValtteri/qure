// src/context/TranslationContext.tsx
// Initial version generated with Devstral-small-2:24b

import { useEffect, useState, type ReactNode } from "react";

import { getLocalStorage } from "../utils/local_storage";
import { TranslationContext } from "./translationContext";
import {
    availableLanguages,
    isLanguage,
    translations,
    type Language,
    type TranslationNode,
} from "./translations";

interface Props {
    children: ReactNode,
    defaultLanguage?: Language
}

function initialLanguage(defaultLanguage: Language): Language {
    const storedLanguage = getLocalStorage("locale");
    return isLanguage(storedLanguage) ? storedLanguage : defaultLanguage;
}

export const TranslationProvider = ({ children, defaultLanguage = "en" }: Props) => {
    const [language, setLanguage] = useState<Language>(() => initialLanguage(defaultLanguage));

    // Keep the document language in sync with the selected UI language
    useEffect(() => {
        document.documentElement.lang = language;
    }, [language]);

    const t = (key: string, params: Record<string, string> = {}): string => {
        const keys = key.split(".");
        let current: TranslationNode | undefined = translations[language];

        for (const k of keys) {
            if (typeof current === "string" || current === undefined) {
                current = undefined;
                break;
            }
            current = current[k];
        }

        if (typeof current !== "string") {
            console.warn(`Translation key "${key}" not found in language "${language}"`);
            return key;
        }

        // Replace placeholders like {name} with actual values
        let result = current;
        Object.entries(params).forEach(([placeholder, value]) => {
            result = result.replace(`{${placeholder}}`, value);
        });

        return result;
    };

    return (
        <TranslationContext.Provider value={{ language, setLanguage, t, availableLanguages }}>
            {children}
        </TranslationContext.Provider>
    );
};
