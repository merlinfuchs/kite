import { QueryCache, QueryClient } from "@tanstack/react-query";
import { toast } from "sonner";
import { APIResponse } from "./response";
import env from "@/lib/env/client";
import { BundleGetResponse } from "../types/wire.gen";

const queryClient = new QueryClient({
  queryCache: new QueryCache({
    onError: (err) => {
      toast.error(errorMessage(err));
    },
  }),
  defaultOptions: {
    queries: {
      refetchOnWindowFocus: false,
      retry: (failureCount, err: any) => {
        if (failureCount >= 3) {
          return false;
        }
        return err.status >= 500;
      },
      staleTime: 1000 * 60 * 3,
    },
  },
});

export default queryClient;

export function getApiUrl(path?: string) {
  const baseUrl = env.NEXT_PUBLIC_API_PUBLIC_BASE_URL;
  if (!path) {
    return baseUrl;
  }

  return baseUrl + path;
}

// loginUrlTo logs in and comes back to the path.
export function loginUrlTo(path: string) {
  return getApiUrl(`/v1/auth/login?redirect=${encodeURIComponent(path)}`);
}

export const loginUrl = loginUrlTo("/apps");

// installUrl logs in and adds the Kite bot to a server on one page of
// Discord. The query can pick the server with guild_id, and the rest goes to
// the setup page, like templates=verification,giveaway.
export function installUrl(query?: string) {
  return getApiUrl(`/v1/auth/install${query ? `?${query}` : ""}`);
}

// errorMessage is the text of an error for a toast, without the "Error:" it
// starts with as a string.
export function errorMessage(err: unknown) {
  return err instanceof Error ? err.message : String(err);
}

// React Query holds requests while the browser is offline, so one that fails
// without an answer while offline was cut off by the connection dropping. The
// server has no navigator.onLine.
function fetchOrOffline(...args: Parameters<typeof fetch>) {
  return fetch(...args).catch((err) => {
    if (typeof window !== "undefined" && !navigator.onLine) {
      throw new Error("You're offline. Try again once you're back online.");
    }
    throw err;
  });
}

// requestBaseUrl is where requests go. Pages rendered on the server reach the
// API on the same machine when there is one, browsers use the public URL. The
// server env isn't imported, since this file is part of the browser bundle.
function requestBaseUrl() {
  if (typeof window === "undefined" && process.env.API_INTERNAL_BASE_URL) {
    return process.env.API_INTERNAL_BASE_URL;
  }
  return getApiUrl();
}

// The proxy in front of the API answers requests over its rate limits with a
// 429 that isn't JSON. They never reached the API, so they're sent again after
// the Retry-After it gives, writes too. 429s of the API itself are JSON and
// returned like other errors.
const proxyRateLimitRetries = 3;
const maxRetryAfterMs = 5000;

function proxyRetryAfterMs(res: Response) {
  if (
    res.status !== 429 ||
    res.headers.get("Content-Type")?.includes("application/json")
  ) {
    return null;
  }
  const seconds = Number(res.headers.get("Retry-After"));
  if (!Number.isFinite(seconds) || seconds <= 0) {
    return 1000;
  }
  return Math.min(seconds * 1000, maxRetryAfterMs);
}

export async function apiRequest<T>(
  path: string,
  options?: RequestInit,
  baseUrl = requestBaseUrl()
): Promise<APIResponse<T>> {
  for (let attempt = 0; ; attempt++) {
    const res = await fetchOrOffline(baseUrl + path, {
      ...options,
      credentials: "include",
    });

    const retryAfterMs = proxyRetryAfterMs(res);
    if (retryAfterMs !== null && attempt < proxyRateLimitRetries) {
      await new Promise((resolve) => setTimeout(resolve, retryAfterMs));
      continue;
    }

    try {
      return await res.json();
    } catch (err) {
      if (res.status === 429) {
        throw new Error("Rate limit exceeded, try again later");
      }
      throw new Error("Unexpected API error: " + res.statusText);
    }
  }
}

// fetchBundle gets a bundle as anyone without a session sees it, for what the
// server renders. It's null for bundles that don't exist or were taken down,
// other errors are thrown.
export async function fetchBundle(id: string) {
  const res = await apiRequest<BundleGetResponse>(
    `/v1/bundles/${encodeURIComponent(id)}`,
    { signal: AbortSignal.timeout(5000) }
  );
  if (res.success) return res.data;
  if (
    res.error.code === "unknown_bundle" ||
    res.error.code === "bundle_removed"
  )
    return null;
  throw new Error(res.error.message);
}
