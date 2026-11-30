import { describe, expect, test } from "@jest/globals";
import fs from "node:fs";
import path from "node:path";

describe("checkbox CSS", () => {
  test("scopes text-input rules away from checkboxes and adds checkbox sizing", () => {
    const css = fs.readFileSync(path.resolve(__dirname, "index.css"), "utf8");

    expect(css).toContain('input:not([type="checkbox"]):not([type="radio"]), select, textarea');
    expect(css).toContain('input[type="checkbox"]');
    expect(css).toContain("accent-color");
    expect(css).toContain("color-scheme: dark");
    expect(css).toContain("width: 24px;");
  });
});
