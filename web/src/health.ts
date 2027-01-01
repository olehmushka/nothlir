import { client, withTimeout } from "./api";

export type Health = "works" | "databaseUnavailable" | "noConnection";

/** Asks the server for its health. It never fails: any answer that we do not know means "noConnection". */
export async function askHealth(signal: AbortSignal): Promise<Health> {
  try {
    const { data, error, response } = await withTimeout(signal, (stop) => client.GET("/api/health", { signal: stop }));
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
  }
}
