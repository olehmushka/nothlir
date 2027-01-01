import createClient from "openapi-fetch";

import type { paths } from "./api.gen";

// The server gives the database 2 seconds to answer, so a working server is always faster than this.
const timeoutInMilliseconds = 10_000;

export const client = createClient<paths>({
  baseUrl: window.location.origin,
  // Without this, the client would keep the fetch that exists now, and tests could not replace it.
  fetch: (request) => fetch(request),
});

/** Stops the request when the given signal says so, or when the server does not answer in time. */
export async function withTimeout<T>(
  signal: AbortSignal | undefined,
  send: (signal: AbortSignal) => Promise<T>,
): Promise<T> {
  const request = new AbortController();
  const stop = () => {
    request.abort();
  };
  const timer = setTimeout(stop, timeoutInMilliseconds);
  signal?.addEventListener("abort", stop);
  try {
    return await send(request.signal);
  } finally {
    clearTimeout(timer);
    signal?.removeEventListener("abort", stop);
  }
}
