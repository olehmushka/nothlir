import { type APIRequestContext, expect } from "@playwright/test";

/** Creates a tree without the page, for a test that is not about creating it. */
export async function createTree(request: APIRequestContext, name: string): Promise<{ id: string; name: string }> {
  const answer = await request.post("/api/trees", { data: { name, mainLanguage: "uk", secondLanguage: "en" } });
  expect(answer.status()).toBe(201);
  return (await answer.json()) as { id: string; name: string };
}

/** The database keeps the trees of earlier runs, so each test needs its own names. */
export function newName(name: string) {
  return `${name} ${crypto.randomUUID()}`;
}
