import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import Page from "./page";

vi.mock("@/lib/server/zitadel", () => ({
  getActiveIdentityProviders: vi.fn(),
  getBrandingSettings: vi.fn(),
  getDefaultOrg: vi.fn(),
  getLoginSettings: vi.fn(),
}));

vi.mock("@/lib/server/service-url", () => ({
  getServiceConfig: vi.fn(() => ({ serviceConfig: { baseUrl: "https://example.com" } })),
}));

vi.mock("@/components/dynamic-theme", () => ({
  DynamicTheme: ({ children }: any) => <div>{children}</div>,
}));

vi.mock("@/components/alert", () => ({
  Alert: ({ children }: any) => <div role="alert">{children}</div>,
}));

vi.mock("@/components/translated", () => ({
  Translated: ({ i18nKey }: any) => <span>{i18nKey}</span>,
}));

vi.mock("@/components/username-form", () => ({
  UsernameForm: () => <div data-testid="username-form" />,
}));

vi.mock("@/components/sign-in-with-idp", () => ({
  SignInWithIdp: () => <div />,
}));

vi.mock("next-intl/server", () => ({
  getTranslations: vi.fn(async () => (key: string) => key),
}));

vi.mock("next/headers", () => ({
  headers: vi.fn(() => new Headers()),
}));

describe("loginname page", () => {
  beforeEach(async () => {
    vi.clearAllMocks();
    const zitadel = await import("@/lib/server/zitadel");

    vi.mocked(zitadel.getDefaultOrg).mockResolvedValue(null);
    vi.mocked(zitadel.getLoginSettings).mockResolvedValue({ allowLocalAuthentication: true } as any);
    vi.mocked(zitadel.getActiveIdentityProviders).mockResolvedValue({ identityProviders: [] } as any);
    vi.mocked(zitadel.getBrandingSettings).mockResolvedValue({} as any);
  });

  afterEach(cleanup);

  test.each([
    ["shows", { requestExpired: "true" }, "errors.requestExpired"],
    ["does not show", {}, null],
  ])("%s the expired sign-in alert", async (_, searchParams, expectedAlert) => {
    render(await Page({ searchParams: Promise.resolve(searchParams) }));

    expect(screen.queryByRole("alert")?.textContent ?? null).toBe(expectedAlert);
    expect(screen.getByTestId("username-form")).toBeTruthy();
  });
});
