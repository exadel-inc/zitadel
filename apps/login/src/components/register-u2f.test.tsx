import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, test, vi } from "vitest";
import { RegisterU2f } from "./register-u2f";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("next-intl", () => ({
  useTranslations: () => (key: string) => key,
}));

vi.mock("@/lib/actions/u2f", () => ({
  addU2F: vi.fn(),
  verifyU2F: vi.fn(),
}));

vi.mock("@/lib/actions/flow", () => ({
  completeFlowOrGetUrl: vi.fn(),
}));

const buffer = new Uint8Array([1, 2, 3]).buffer;

describe("RegisterU2f", () => {
  let addU2F: any;
  let verifyU2F: any;

  beforeEach(async () => {
    vi.clearAllMocks();
    const actions = await import("@/lib/actions/u2f");
    addU2F = vi.mocked(actions.addU2F);
    verifyU2F = vi.mocked(actions.verifyU2F);
    Object.defineProperty(navigator, "credentials", {
      configurable: true,
      value: {
        create: vi.fn().mockResolvedValue({
          id: "cred-1",
          type: "public-key",
          rawId: buffer,
          response: { attestationObject: buffer, clientDataJSON: buffer },
        }),
      },
    });
  });

  afterEach(cleanup);

  test("shows a translated error when the registration fails", async () => {
    addU2F.mockRejectedValue(new Error("network"));

    render(<RegisterU2f sessionId="session-1" checkAfter={false} />);
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => expect(screen.getByText("set.errors.couldNotRegister")).toBeInTheDocument());
  });

  test("shows a translated error when the verification fails", async () => {
    addU2F.mockResolvedValue({
      u2fId: "u2f-1",
      publicKeyCredentialCreationOptions: { publicKey: { challenge: "Y2hhbGxlbmdl", user: { id: "dXNlcg" } } },
    });
    verifyU2F.mockRejectedValue(new Error("network"));

    render(<RegisterU2f sessionId="session-1" checkAfter={false} />);
    fireEvent.click(screen.getByTestId("submit-button"));

    await waitFor(() => expect(screen.getByText("set.errors.couldNotVerify")).toBeInTheDocument());
  });
});
