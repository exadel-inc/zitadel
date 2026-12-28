import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, test, vi } from "vitest";
import { RegisterFormIDPIncomplete } from "./register-form-idp-incomplete";

vi.mock("next/navigation", () => ({
  useRouter: () => ({ push: vi.fn() }),
}));

vi.mock("next-intl", () => ({
  useTranslations: () => (key: string) => key,
}));

vi.mock("@/lib/actions/register", () => ({
  registerUserAndLinkToIDP: vi.fn(),
}));

vi.mock("@/lib/actions/flow", () => ({
  handleServerActionResponse: vi.fn(),
}));

const defaultProps = {
  organization: "org-1",
  idpIntent: { idpIntentId: "intent-1", idpIntentToken: "token-1" },
};

describe("RegisterFormIDPIncomplete", () => {
  afterEach(cleanup);

  test("should autofocus the username input when idpUserName is not provided", () => {
    const { getByTestId } = render(<RegisterFormIDPIncomplete {...defaultProps} />);
    expect(getByTestId("username-text-input")).toHaveFocus();
  });

  test("should autofocus the firstname input when idpUserName is provided", () => {
    const { getByTestId } = render(<RegisterFormIDPIncomplete {...defaultProps} idpUserName="existing-user" />);
    expect(getByTestId("firstname-text-input")).toHaveFocus();
  });

  test("should label the username input with a translation", () => {
    render(<RegisterFormIDPIncomplete {...defaultProps} />);
    expect(screen.getByLabelText(/labels\.username/)).toBe(screen.getByTestId("username-text-input"));
  });

  test("should show the translated error when the registration fails", async () => {
    const { registerUserAndLinkToIDP } = await import("@/lib/actions/register");
    vi.mocked(registerUserAndLinkToIDP).mockRejectedValue(new Error("network"));

    render(
      <RegisterFormIDPIncomplete
        {...defaultProps}
        idpUserName="existing-user"
        defaultValues={{ firstname: "Jane", lastname: "Doe", email: "jane@example.com" }}
      />,
    );
    const submit = screen.getByTestId("submit-button");
    await waitFor(() => expect(submit).not.toBeDisabled());
    fireEvent.click(submit);

    await waitFor(() => expect(screen.getByText("errors.couldNotRegisterUser")).toBeInTheDocument());
  });
});
