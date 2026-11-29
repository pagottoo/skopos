/** An error response from the API, carrying the backend's error envelope. */
export class ApiError extends Error {
  constructor(
    readonly status: number,
    readonly code: string,
    message: string,
  ) {
    super(message);
    this.name = "ApiError";
  }
}

/** GET a JSON resource under /api/v1. Throws ApiError on a non-2xx response. */
export async function getJSON<T>(path: string): Promise<T> {
  const res = await fetch(`/api/v1${path}`, { headers: { Accept: "application/json" } });
  const body = await res.json().catch(() => null);
  if (!res.ok) {
    throw new ApiError(res.status, body?.error?.code ?? "unknown", body?.error?.message ?? res.statusText);
  }
  if (body === null) {
    throw new ApiError(res.status, "invalid_response", "The server sent a response that is not JSON.");
  }
  return body as T;
}
