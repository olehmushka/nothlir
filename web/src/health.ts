export type Health = "works" | "databaseUnavailable" | "noConnection";

// The server gives the database 2 seconds to answer, so a working server is always faster than this.
const timeoutInMilliseconds = 10_000;

/** Asks the server for its health. It never fails: any answer that we do not know means "noConnection". */
export async function askHealth(signal: AbortSignal): Promise<Health> {
  const request = new AbortController();
  const stop = () => {
    request.abort();
  };
  const timer = setTimeout(stop, timeoutInMilliseconds);
  signal.addEventListener("abort", stop);
  try {
    const response = await fetch("/api/health", { signal: request.signal });
    return readHealth(response.status, await response.json());
  } catch {
    return "noConnection";
  } finally {
    clearTimeout(timer);
    signal.removeEventListener("abort", stop);
  }
}

function readHealth(httpStatus: number, body: unknown): Health {
  const code = typeof body === "object" && body !== null && "status" in body ? body.status : undefined;
  if (httpStatus === 200 && code === "ok") {
    return "works";
  }
  if (httpStatus === 503 && code === "database unavailable") {
    return "databaseUnavailable";
  }
  return "noConnection";
}
