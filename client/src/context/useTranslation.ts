import { useContext } from "react";

import { TranslationContext, type TranslationContextValue } from "./translationContext";

export const useTranslation = (): TranslationContextValue => {
    const context = useContext(TranslationContext);
    if (context === undefined) {
        throw new Error("useTranslation must be used within a TranslationProvider");
    }
    return context;
};
