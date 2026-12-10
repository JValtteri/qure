import { useCallback, useEffect, useId, useRef, useState } from 'react';
import { createPortal } from 'react-dom';

import { useTranslation } from '../../context/useTranslation';
import MarkdownRenderer from '../MarkdownRenderer/MarkdownRenderer';
import './PrivacyPolicy.css'

/**
 * Inline "privacy policy" link that opens the policy in a modal sheet.
 *
 * The sheet is portaled to <body> so that it is not clipped or repositioned by
 * a transformed ancestor (every Dialog is centered with a CSS transform).
 * Opening is a tap/click rather than hover, so it works on touch devices.
 */
function PrivacyPolicy() {
    const {t} = useTranslation();
    const [open, setOpen] = useState(false);
    const triggerRef = useRef<HTMLButtonElement>(null);
    const closeRef = useRef<HTMLButtonElement>(null);
    const titleId = useId();

    const close = useCallback(() => {
        setOpen(false);
        triggerRef.current?.focus();
    }, []);

    useEffect(() => {
        if (!open) return;

        closeRef.current?.focus();

        const onKeyDown = (e: KeyboardEvent) => {
            if (e.key === "Escape") {
                e.preventDefault();
                close();
            } else if (e.key === "Tab") {
                // The close button is the only focusable control: keep focus in the sheet.
                e.preventDefault();
                closeRef.current?.focus();
            }
        };
        document.addEventListener("keydown", onKeyDown);

        // Stop the page behind the sheet from scrolling (notably on mobile).
        const previousOverflow = document.body.style.overflow;
        document.body.style.overflow = "hidden";

        return () => {
            document.removeEventListener("keydown", onKeyDown);
            document.body.style.overflow = previousOverflow;
        };
    }, [open, close]);

    return (
        <>
            <button
                type="button"
                ref={triggerRef}
                className="policy-link"
                aria-haspopup="dialog"
                onClick={() => setOpen(true)}
            >
                {t("policy.name")}
            </button>
            {open && createPortal(
                <div
                    className="policy-backdrop"
                    onClick={(e) => { e.stopPropagation(); close(); }}
                >
                    <div
                        className="policy-sheet"
                        role="dialog"
                        aria-modal="true"
                        aria-labelledby={titleId}
                        onClick={(e) => e.stopPropagation()}
                    >
                        <h2 id={titleId} className="policy-title">{t("policy.title")}</h2>
                        <MarkdownRenderer className="policy-body" content={t("policy.text")} />
                        <div className="policy-footer">
                            <button type="button" ref={closeRef} className="selected" onClick={close}>
                                {t("common.close")}
                            </button>
                        </div>
                    </div>
                </div>,
                document.body
            )}
        </>
    )
}

export default PrivacyPolicy;
