import en from "../locales/en.json";
import fi from "../locales/fi.json";
import sv from "../locales/sv.json";

export type Language = "en" | "fi" | "sv";

export type TranslationNode = string | { [key: string]: TranslationNode };

export type Translations = { [key: string]: TranslationNode };

// Dictionaries are imported statically, so they are loaded exactly once.
export const translations: Record<Language, Translations> = { en, fi, sv };

export const availableLanguages: Language[] = ["en", "fi", "sv"];

export function isLanguage(value: string): value is Language {
    return availableLanguages.includes(value as Language);
}
