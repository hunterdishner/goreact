const configured = import.meta.env.VITE_APP_BASE_URL?.replace(/\/$/, "");
const appBase = configured !== undefined && configured !== "" ? configured : "";

let csrfToken: string | null = null;

function apiURL(path: string): string {
  if (path.startsWith("http://") || path.startsWith("https://")) {
    return path;
  }
  const p = path.startsWith("/") ? path : `/${path}`;
  return `${appBase}${p}`;
}

async function ensureCsrf(): Promise<string> {
  if (csrfToken) {
    return csrfToken;
  }
  const res = await fetch(apiURL("/auth/csrf-token"), {
    credentials: "include",
  });
  if (!res.ok) {
    throw new Error("Failed to fetch CSRF token");
  }
  const data = (await res.json()) as { token: string };
  csrfToken = data.token;
  return csrfToken;
}

export function apiAppBase(): string {
  return appBase;
}

export function googleSignInURL(next?: string): string {
  const base = "/auth/google";
  if (next && next.startsWith("/")) {
    return `${base}?next=${encodeURIComponent(next)}`;
  }
  return base;
}

export async function apiFetch(
  path: string,
  init: RequestInit = {},
): Promise<Response> {
  const headers = new Headers(init.headers);
  const method = (init.method ?? "GET").toUpperCase();
  if (method !== "GET" && method !== "HEAD") {
    headers.set("X-CSRF-Token", await ensureCsrf());
  }
  if (
    init.body &&
    !(init.body instanceof FormData) &&
    !headers.has("Content-Type")
  ) {
    headers.set("Content-Type", "application/json");
  }

  return fetch(apiURL(path), {
    ...init,
    headers,
    credentials: "include",
  });
}

export async function apiGet(path: string): Promise<Response> {
  return fetch(apiURL(path), { credentials: "include" });
}

export function clearCsrfCache(): void {
  csrfToken = null;
}

export const API_UNAVAILABLE_MSG =
  "Could not reach the Go API. Make sure the server is running.";

export function isNetworkError(err: unknown): boolean {
  return err instanceof TypeError;
}

export type ApiErrorBody = {
  error: string;
};

export async function readApiError(
  res: Response,
  fallback: string,
): Promise<string> {
  const contentType = res.headers.get("Content-Type") ?? "";
  try {
    if (contentType.includes("application/json")) {
      const body = (await res.json()) as ApiErrorBody;
      const msg = body.error?.trim();
      return msg || fallback;
    }
    const text = (await res.text()).trim();
    return text || fallback;
  } catch {
    return fallback;
  }
}
