/* eslint-disable react-refresh/only-export-components */
import { beforeEach, describe, expect, test } from "@jest/globals";
import { fireEvent, render, screen } from "@testing-library/react";

import LanguageSelector from "../components/LanguageSelector/LanguageSelector";
import { TranslationProvider } from "./TranslationContext";
import { useTranslation } from "./useTranslation";

function LanguageConsumer() {
    const { language, t, availableLanguages } = useTranslation();

    return (
        <div>
            <span data-testid="language">{language}</span>
            <span data-testid="cancel">{t("common.cancel")}</span>
            <span data-testid="available">{availableLanguages.join(",")}</span>
        </div>
    );
}

function renderProvider(defaultLanguage: "en" | "fi" | "sv") {
    return render(
        <TranslationProvider defaultLanguage={defaultLanguage}>
            <LanguageConsumer />
            <LanguageSelector />
        </TranslationProvider>
    );
}

describe("translation provider", () => {
    beforeEach(() => {
        localStorage.clear();
        document.documentElement.lang = "";
    });

    test("stored locale overrides the default language on startup", () => {
        localStorage.setItem("locale", "sv");

        renderProvider("fi");

        expect(screen.getByTestId("language").textContent).toBe("sv");
        expect(screen.getByTestId("cancel").textContent).toBe("Avbryt");
        expect(document.documentElement.lang).toBe("sv");
    });

    test("falls back to the default language when no locale is stored", () => {
        renderProvider("fi");

        expect(screen.getByTestId("language").textContent).toBe("fi");
        expect(screen.getByTestId("cancel").textContent).toBe("Peruuta");
        expect(document.documentElement.lang).toBe("fi");
    });

    test("ignores an unknown stored locale", () => {
        localStorage.setItem("locale", "de");

        renderProvider("en");

        expect(screen.getByTestId("language").textContent).toBe("en");
        expect(document.documentElement.lang).toBe("en");
    });

    test("loads every locale dictionary once at module scope", () => {
        renderProvider("en");

        expect(screen.getByTestId("available").textContent).toBe("en,fi,sv");
    });

    test("switching language updates translations, storage and document lang", () => {
        renderProvider("en");

        fireEvent.change(screen.getByRole("combobox"), { target: { value: "sv" } });

        expect(screen.getByTestId("language").textContent).toBe("sv");
        expect(screen.getByTestId("cancel").textContent).toBe("Avbryt");
        expect(localStorage.getItem("locale")).toBe("sv");
        expect(document.documentElement.lang).toBe("sv");
    });
});
