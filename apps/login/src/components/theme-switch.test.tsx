import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, describe, expect, test, vi } from "vitest";
import ThemeSwitch from "./theme-switch";

vi.mock("next-intl", () => ({
  useTranslations: () => (key: string) => key,
}));

vi.mock("next-themes", () => ({
  useTheme: () => ({ theme: "system", setTheme: vi.fn() }),
}));

describe("ThemeSwitch", () => {
  afterEach(cleanup);

  test("uses translated accessible names for the theme buttons", () => {
    render(<ThemeSwitch />);

    expect(screen.getByRole("button", { name: "themeSwitch.light" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "themeSwitch.system" })).toBeInTheDocument();
    expect(screen.getByRole("button", { name: "themeSwitch.dark" })).toBeInTheDocument();
  });
});
