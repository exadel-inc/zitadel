import { createServiceForHost } from "@/lib/server/service";
import { createHumanUser, startIdentityProviderFlow } from "@/lib/server/zitadel";
import { TextQueryMethod } from "@zitadel/proto/zitadel/object/v2/object_pb";
import { getLocale } from "next-intl/server";
import { beforeEach, describe, expect, test, vi } from "vitest";

vi.mock("@/lib/server/service", () => ({
  createServiceForHost: vi.fn(),
}));

vi.mock("next-intl/server", () => ({
  getLocale: vi.fn(),
  getTranslations: vi.fn(() => (key: string) => key),
}));

vi.mock("@/lib/server/fingerprint", () => ({
  getUserAgent: vi.fn(),
}));

describe("createHumanUser", () => {
  const createUser = vi.fn().mockResolvedValue({ id: "user123" });
  const addHumanUser = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(createServiceForHost).mockResolvedValue({ createUser, addHumanUser } as any);
  });

  test("registers the user through the non-deprecated CreateUser endpoint", async () => {
    vi.mocked(getLocale).mockResolvedValue("en");

    const res = await createHumanUser({
      serviceConfig: { baseUrl: "https://api.example.com" },
      email: "user@example.com",
      firstName: "Test",
      lastName: "User",
      password: "Secret1!",
      organization: "test-org",
    });

    expect(res).toEqual({ id: "user123" });
    expect(addHumanUser).not.toHaveBeenCalled();
    expect(createUser).toHaveBeenCalledWith(
      expect.objectContaining({
        organizationId: "test-org",
        username: "user@example.com",
        userType: {
          case: "human",
          value: expect.objectContaining({
            email: expect.objectContaining({
              email: "user@example.com",
              verification: { case: "isVerified", value: false },
            }),
            passwordType: { case: "password", value: expect.objectContaining({ password: "Secret1!" }) },
          }),
        },
      }),
    );
  });

  test("creates a user without password when none is given", async () => {
    await createHumanUser({
      serviceConfig: { baseUrl: "https://api.example.com" },
      email: "user@example.com",
      firstName: "Test",
      lastName: "User",
      organization: "test-org",
    });

    expect(createUser.mock.calls[0][0].userType.value.passwordType).toEqual({ case: undefined });
  });

  test.each(["de", "fr"])("saves the selected %s locale as the user's preferred language", async (locale) => {
    vi.mocked(getLocale).mockResolvedValue(locale);

    await createHumanUser({
      serviceConfig: { baseUrl: "https://api.example.com" },
      email: "user@example.com",
      firstName: "Test",
      lastName: "User",
      organization: "test-org",
    });

    expect(createUser).toHaveBeenCalledWith(
      expect.objectContaining({
        userType: expect.objectContaining({
          value: expect.objectContaining({
            profile: expect.objectContaining({ givenName: "Test", familyName: "User", preferredLanguage: locale }),
          }),
        }),
      }),
    );
  });
});

describe("zitadel queries are case insensitive", () => {
  const serviceConfig = { serviceUrl: "https://api.example.com" } as any;
  let mockCreateServiceForHost: any;

  beforeEach(async () => {
    vi.clearAllMocks();
    const { createServiceForHost } = await import("./service");
    mockCreateServiceForHost = vi.mocked(createServiceForHost);
  });

  describe("getOrgsByDomain", () => {
    test("should look up the organization domain ignoring case", async () => {
      // Regression test for: https://github.com/zitadel/zitadel/issues/12025
      // Domain discovery for "jackson@Example.com" must find the org owning "example.com".
      const listOrganizations = vi.fn().mockResolvedValue({ result: [] });
      mockCreateServiceForHost.mockResolvedValue({ listOrganizations });

      const { getOrgsByDomain } = await import("./zitadel");
      await getOrgsByDomain({ serviceConfig, domain: "Example.com" });

      expect(listOrganizations).toHaveBeenCalledWith(
        {
          queries: [
            {
              query: {
                case: "domainQuery",
                value: { domain: "Example.com", method: TextQueryMethod.EQUALS_IGNORE_CASE },
              },
            },
          ],
        },
        {},
      );
    });
  });

  describe("listUsers", () => {
    test("should search login names ignoring case", async () => {
      const listUsersMock = vi.fn().mockResolvedValue({ result: [], details: {} });
      mockCreateServiceForHost.mockResolvedValue({ listUsers: listUsersMock });

      const { listUsers } = await import("./zitadel");
      await listUsers({ serviceConfig, loginName: "Jackson@Example.com" });

      const { queries } = listUsersMock.mock.calls[0][0];
      expect(queries[0].query.case).toBe("loginNameQuery");
      expect(queries[0].query.value.method).toBe(TextQueryMethod.EQUALS_IGNORE_CASE);
    });

    test("should search user names and emails ignoring case", async () => {
      const listUsersMock = vi.fn().mockResolvedValue({ result: [], details: {} });
      mockCreateServiceForHost.mockResolvedValue({ listUsers: listUsersMock });

      const { listUsers } = await import("./zitadel");
      await listUsers({ serviceConfig, userName: "Jackson", email: "Jackson@Example.com" });

      const { queries } = listUsersMock.mock.calls[0][0];
      const orQueries = queries[0].query.value.queries;
      const methods = orQueries.map((q: any) => q.query.value.method);
      expect(orQueries.map((q: any) => q.query.case)).toEqual(["userNameQuery", "emailQuery"]);
      expect(methods).toEqual([TextQueryMethod.EQUALS_IGNORE_CASE, TextQueryMethod.EQUALS_IGNORE_CASE]);
    });
  });
});

describe("startIdentityProviderFlow", () => {
  const serviceConfig = {
    baseUrl: "https://api.example.com",
    instanceHost: "instance.example.com",
    publicHost: "login.example.com",
  };
  let startIdentityProviderIntent: ReturnType<typeof vi.fn>;
  let getSecuritySettings: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    vi.clearAllMocks();
    const { createServiceForHost } = await import("@/lib/server/service");
    startIdentityProviderIntent = vi.fn().mockResolvedValue({
      nextStep: { case: "authUrl", value: "https://idp.example.com/auth" },
    });
    getSecuritySettings = vi.fn().mockResolvedValue({});
    vi.mocked(createServiceForHost).mockResolvedValue({ startIdentityProviderIntent, getSecuritySettings } as any);
  });

  test("forwards the login hint to the API", async () => {
    const result = await startIdentityProviderFlow({
      serviceConfig,
      idpId: "idp123",
      urls: {
        successUrl: "https://login.example.com/success",
        failureUrl: "https://login.example.com/failure",
        loginHint: "user@example.com",
      },
    });

    expect(result).toEqual({ url: "https://idp.example.com/auth" });
    expect(startIdentityProviderIntent).toHaveBeenCalledWith({
      idpId: "idp123",
      content: {
        case: "urls",
        value: {
          successUrl: "https://login.example.com/success",
          failureUrl: "https://login.example.com/failure",
          loginHint: "user@example.com",
        },
      },
    });
  });

  test("drops a login hint the API would reject instead of failing the IdP flow", async () => {
    const loginHint = "a".repeat(201);

    const result = await startIdentityProviderFlow({
      serviceConfig,
      idpId: "idp123",
      urls: { successUrl: "https://login.example.com/success", failureUrl: "https://login.example.com/failure", loginHint },
    });

    expect(result).toEqual({ url: "https://idp.example.com/auth" });
    expect(startIdentityProviderIntent).toHaveBeenCalledWith({
      idpId: "idp123",
      content: {
        case: "urls",
        value: { successUrl: "https://login.example.com/success", failureUrl: "https://login.example.com/failure" },
      },
    });
  });

  test("does not set an empty login hint", async () => {
    await startIdentityProviderFlow({
      serviceConfig,
      idpId: "idp123",
      urls: {
        successUrl: "https://login.example.com/success",
        failureUrl: "https://login.example.com/failure",
        loginHint: "",
      },
    });

    const value = startIdentityProviderIntent.mock.calls[0][0].content.value;
    expect(value).not.toHaveProperty("loginHint");
  });

  test("has the API check the public host before starting the flow without it", async () => {
    await startIdentityProviderFlow({
      serviceConfig,
      idpId: "idp123",
      urls: { successUrl: "https://login.example.com/success", failureUrl: "https://login.example.com/failure" },
    });

    // the check sends the public host, the intent itself must not (it would change the IdP callback URL)
    expect(vi.mocked(createServiceForHost).mock.calls.map(([, config]) => config.publicHost)).toEqual([
      "login.example.com",
      "",
    ]);
    // the check is its own call to the settings service, a cached result would not be checked by the API
    expect(vi.mocked(createServiceForHost).mock.calls.map(([service]) => service.typeName)).toEqual([
      "zitadel.settings.v2.SettingsService",
      "zitadel.user.v2.UserService",
    ]);
    expect(getSecuritySettings).toHaveBeenCalledTimes(1);
    expect(getSecuritySettings.mock.invocationCallOrder[0]).toBeLessThan(
      startIdentityProviderIntent.mock.invocationCallOrder[0],
    );
  });

  test("does not start the flow when the API rejects the public host", async () => {
    getSecuritySettings.mockRejectedValue(new Error("public domain not trusted"));

    await expect(
      startIdentityProviderFlow({
        serviceConfig: { ...serviceConfig, publicHost: "other.example" },
        idpId: "idp123",
        urls: { successUrl: "https://other.example/success", failureUrl: "https://other.example/failure" },
      }),
    ).rejects.toThrow();

    expect(startIdentityProviderIntent).not.toHaveBeenCalled();
  });

  test.each([
    ["success", { successUrl: "https://other.example/success", failureUrl: "https://login.example.com/failure" }],
    ["failure", { successUrl: "https://login.example.com/success", failureUrl: "https://other.example/failure" }],
    ["missing", { successUrl: "https://login.example.com/success" }],
  ])("rejects a %s URL that is not on the public host of the request", async (_name, urls) => {
    await expect(startIdentityProviderFlow({ serviceConfig, idpId: "idp123", urls })).rejects.toThrow();

    expect(getSecuritySettings).not.toHaveBeenCalled();
    expect(startIdentityProviderIntent).not.toHaveBeenCalled();
  });

  test("rejects when the request has no public host", async () => {
    await expect(
      startIdentityProviderFlow({
        serviceConfig: { baseUrl: "https://api.example.com" },
        idpId: "idp123",
        urls: { successUrl: "https://login.example.com/success", failureUrl: "https://login.example.com/failure" },
      }),
    ).rejects.toThrow("No public host");

    expect(getSecuritySettings).not.toHaveBeenCalled();
    expect(startIdentityProviderIntent).not.toHaveBeenCalled();
  });

  // the URLs are built from the public host, so both sides of the comparison would point to other.example
  test.each([
    ["a user part", "login.example.com:@other.example", "https://login.example.com:@other.example"],
    ["a backslash", "other.example\\.login.example.com", "https://other.example\\.login.example.com"],
    ["a path", "login.example.com/x", "https://login.example.com/x"],
    ["a list", "login.example.com, other.example", "https://login.example.com"],
  ])("rejects a public host with %s", async (_name, publicHost, origin) => {
    await expect(
      startIdentityProviderFlow({
        serviceConfig: { ...serviceConfig, publicHost },
        idpId: "idp123",
        urls: { successUrl: `${origin}/success`, failureUrl: `${origin}/failure` },
      }),
    ).rejects.toThrow("not a plain host");

    expect(getSecuritySettings).not.toHaveBeenCalled();
    expect(startIdentityProviderIntent).not.toHaveBeenCalled();
  });

  test("accepts a public host in upper case and with the default port", async () => {
    const result = await startIdentityProviderFlow({
      serviceConfig: { ...serviceConfig, publicHost: "LOGIN.example.com:443" },
      idpId: "idp123",
      urls: { successUrl: "https://login.example.com/success", failureUrl: "https://login.example.com/failure" },
    });

    expect(result).toEqual({ url: "https://idp.example.com/auth" });
  });

  test("accepts a localhost public host with a port over http", async () => {
    const result = await startIdentityProviderFlow({
      serviceConfig: { ...serviceConfig, publicHost: "localhost:3000" },
      idpId: "idp123",
      urls: { successUrl: "http://localhost:3000/success", failureUrl: "http://localhost:3000/failure" },
    });

    expect(result).toEqual({ url: "https://idp.example.com/auth" });
  });
});
