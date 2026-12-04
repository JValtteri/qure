import { createContext } from "react";

import type { Language } from "./translations";

export interface TranslationContextValue {
    language: Language;
    setLanguage: (language: Language) => void;
    t: (key: string, params?: Record<string, string>) => string;
    availableLanguages: Language[];
}

export const TranslationContext = createContext<TranslationContextValue | undefined>(undefined);
