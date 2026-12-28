"use server";

import { getAllSessions } from "@/lib/server/cookies";
import { setDeviceCodeCheckCookie } from "@/lib/server/device-code-check";
import { createLogger } from "@/lib/server/logger";
import { getServiceConfig } from "@/lib/server/service-url";
import { findValidSession } from "@/lib/server/session";
import {
  listSessions,
  ServiceConfig,
  getDeviceAuthorizationRequest as zitadelGetDeviceAuthorizationRequest,
} from "@/lib/server/zitadel";
import { headers } from "next/headers";

const logger = createLogger("device-code");

// Same rule as flow-initiation.ts for OIDC/SAML without a prompt: continue with a single valid
// session (consent is still asked on /device/consent), offer the account picker if this browser
// has other live sessions, otherwise start at /loginname.
async function getNextPath(serviceConfig: ServiceConfig, requestId: string): Promise<string> {
  const ids = (await getAllSessions()).map((s) => s.id).filter((id) => !!id);

  if (!ids.length) {
    return "/loginname?" + new URLSearchParams({ requestId });
  }

  try {
    const sessions = (await listSessions({ serviceConfig, ids }))?.sessions ?? [];

    if (!sessions.length) {
      return "/loginname?" + new URLSearchParams({ requestId });
    }

    if (sessions.length === 1) {
      const session = await findValidSession({ serviceConfig, sessions });
      if (session?.id) {
        return "/device/consent?" + new URLSearchParams({ requestId, sessionId: session.id });
      }
    }

    return "/accounts?" + new URLSearchParams({ requestId });
  } catch (error) {
    logger.warn("Failed to load sessions for device flow, falling back to loginname", { error });
    return "/loginname?" + new URLSearchParams({ requestId });
  }
}

export async function getDeviceAuthorizationRequest(userCode: string) {
  const _headers = await headers();
  const { serviceConfig } = getServiceConfig(_headers);

  const { deviceAuthorizationRequest } = await zitadelGetDeviceAuthorizationRequest({ serviceConfig, userCode });

  if (!deviceAuthorizationRequest) {
    return { deviceAuthorizationRequest: undefined, nextUrl: undefined };
  }

  await setDeviceCodeCheckCookie(userCode);

  // authenticate first (single valid session, picker or loginname), consent is asked for on /device/consent
  const nextUrl = await getNextPath(serviceConfig, `device_${userCode}`);

  return { deviceAuthorizationRequest, nextUrl };
}
