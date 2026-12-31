import createClient from "openapi-fetch";

import type { paths } from "./api.gen";

export type Health = "works" | "databaseUnavailable" | "noConnection";

// The server gives the database 2 seconds to answer, so a working server is always faster than this.
const timeoutInMilliseconds = 10_000;

const client = createClient<paths>({
  baseUrl: window.location.origin,
  // Without this, the client would keep the fetch that exists now, and tests could not replace it.
  fetch: (request) => fetch(request),
});

/** Asks the server for its health. It never fails: any answer that we do not know means "noConnection". */
export async function askHealth(signal: AbortSignal): Promise<Health> {
  const request = new AbortController();
  const stop = () => {
    request.abort();
  };
  const timer = setTimeout(stop, timeoutInMilliseconds);
  signal.addEventListener("abort", stop);
  try {
    const { data, error, response } = await client.GET("/api/health", { signal: request.signal });
    if (data?.status === "ok") {
      return "works";
    }
    // The types promise only known answers, but something else than our server can answer too.
    const code = error && "status" in error ? error.status : undefined;
    if (response.status === 503 && code === "database unavailable") {
      return "databaseUnavailable";
    }
    return "noConnection";
  } catch {
    return "noConnection";
  } finally {
    clearTimeout(timer);
    signal.removeEventListener("abort", stop);
  }
}
