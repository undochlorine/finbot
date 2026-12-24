import { describe, expect, it } from "vitest";
import { knownLocale } from "./locale";

describe("knownLocale", () => {
  it.each([
    ["en", true],
    ["ru", true],
    ["uk", true],
    ["md", true],
    ["", false],
    ["fr", false],
    ["EN", false],
  ])("%s → %s", (value, want) => {
    expect(knownLocale(value)).toBe(want);
  });
});
