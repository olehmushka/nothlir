import { type APIRequestContext, expect } from "@playwright/test";

/** Adds a person with a birth name without the page, for a test that is not about adding them. */
export async function addPerson(
  request: APIRequestContext,
  tree: string,
  names: { ukrainian: string; english: string },
): Promise<{ id: string }> {
  const answer = await request.post(`/api/trees/${tree}/people`, {
    data: {
      names: [
        {
          type: "birth",
          forms: [
            { language: "uk", original: true, fullName: names.ukrainian },
            { language: "en", original: false, fullName: names.english },
          ],
        },
      ],
      sex: "female",
    },
  });
  expect(answer.status()).toBe(201);
  return (await answer.json()) as { id: string };
}
