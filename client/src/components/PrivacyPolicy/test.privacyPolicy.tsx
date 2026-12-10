import { expect, jest, test } from "@jest/globals";
import { fireEvent, render, screen } from "@testing-library/react";

import PrivacyPolicy from "./PrivacyPolicy";

jest.mock("../../context/useTranslation", () => ({
    useTranslation: () => ({ t: (key: string) => key }),
}));

test("policy is hidden until the link is tapped", () => {
    render(<PrivacyPolicy />);

    expect(screen.queryByRole("dialog")).toBeNull();

    fireEvent.click(screen.getByRole("button", { name: "policy.name" }));

    const dialog = screen.getByRole("dialog", { name: "policy.title" });
    expect(dialog.textContent).toContain("policy.text");
});

test("policy opens outside the surrounding dialog so transforms cannot clip it", () => {
    const { container } = render(<div style={{ transform: "translate(-50%, -50%)" }}><PrivacyPolicy /></div>);

    fireEvent.click(screen.getByRole("button", { name: "policy.name" }));

    const dialog = screen.getByRole("dialog");
    expect(container.contains(dialog)).toBe(false);
    expect(document.body.contains(dialog)).toBe(true);
});

test("close button closes the policy and returns focus to the link", () => {
    render(<PrivacyPolicy />);
    const link = screen.getByRole("button", { name: "policy.name" });
    fireEvent.click(link);

    const closeButton = screen.getByRole("button", { name: "common.close" });
    expect(document.activeElement).toBe(closeButton);

    fireEvent.click(closeButton);

    expect(screen.queryByRole("dialog")).toBeNull();
    expect(document.activeElement).toBe(link);
});

test("Escape and tapping the backdrop close the policy", () => {
    render(<PrivacyPolicy />);
    const link = screen.getByRole("button", { name: "policy.name" });

    fireEvent.click(link);
    fireEvent.keyDown(document, { key: "Escape" });
    expect(screen.queryByRole("dialog")).toBeNull();

    fireEvent.click(link);
    fireEvent.click(screen.getByRole("dialog").parentElement!);
    expect(screen.queryByRole("dialog")).toBeNull();
});

test("tapping inside the policy does not close it", () => {
    render(<PrivacyPolicy />);
    fireEvent.click(screen.getByRole("button", { name: "policy.name" }));

    fireEvent.click(screen.getByRole("dialog"));

    expect(screen.getByRole("dialog")).toBeTruthy();
});

test("page scrolling is locked only while the policy is open", () => {
    render(<PrivacyPolicy />);
    fireEvent.click(screen.getByRole("button", { name: "policy.name" }));
    expect(document.body.style.overflow).toBe("hidden");

    fireEvent.click(screen.getByRole("button", { name: "common.close" }));
    expect(document.body.style.overflow).toBe("");
});

test("policy link does not submit a surrounding form", () => {
    const onSubmit = jest.fn((e: { preventDefault: () => void }) => e.preventDefault());
    render(<form onSubmit={onSubmit}><PrivacyPolicy /></form>);

    fireEvent.click(screen.getByRole("button", { name: "policy.name" }));
    fireEvent.click(screen.getByRole("button", { name: "common.close" }));

    expect(onSubmit).not.toHaveBeenCalled();
});
