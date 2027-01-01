import { type APIRequestContext, expect } from "@playwright/test";

import { addPerson } from "./people";

/** The nine people of the family in ONT-027. */
export const family = {
  ann: { ukrainian: "Ганна Коваль", english: "Ann Koval" },
  alice: { ukrainian: "Аліса Коваль", english: "Alice Koval" },
  bob: { ukrainian: "Богдан Коваль", english: "Bob Koval" },
  chen: { ukrainian: "Чен Коваль", english: "Chen Koval" },
  kevin: { ukrainian: "Кевін Шевчук", english: "Kevin Shevchuk" },
  elizabeth: { ukrainian: "Єлизавета Шевчук", english: "Elizabeth Shevchuk" },
  antony: { ukrainian: "Антон Шевчук", english: "Antony Shevchuk" },
  nicole: { ukrainian: "Ніколь Шевчук", english: "Nicole Shevchuk" },
  david: { ukrainian: "Давид Мельник", english: "David Melnyk" },
};

type Member = keyof typeof family;

const women: Member[] = ["ann", "alice", "elizabeth", "nicole"];

/** Adds the family in ONT-027 without the page. Ann is the first person of the tree. It gives the ID of each one. */
export async function addFamily(request: APIRequestContext, tree: string) {
  const ids = new Map<Member, string>();
  for (const member of Object.keys(family) as Member[]) {
    const { id } = await addPerson(request, tree, family[member], women.includes(member) ? "female" : "male");
    ids.set(member, id);
  }
  const link = async (person: Member, kind: "parentages" | "unions", data: object) => {
    const answer = await request.post(`/api/trees/${tree}/people/${ids.get(person) ?? ""}/${kind}`, { data });
    expect(answer.status()).toBe(201);
  };
  // The second birth parent of a child also makes the couple (GEN-012).
  const parents: [Member, Member[]][] = [
    ["chen", ["alice", "bob"]],
    ["ann", ["alice", "bob"]],
    ["antony", ["kevin", "elizabeth"]],
    ["nicole", ["kevin", "elizabeth"]],
  ];
  for (const [child, both] of parents) {
    for (const parent of both) {
      await link(child, "parentages", { parentId: ids.get(parent), kind: "birth" });
    }
  }
  await link("chen", "unions", { partnerId: ids.get("nicole") });
  await link("ann", "unions", { partnerId: ids.get("antony") });
  await link("ann", "unions", { partnerId: ids.get("david") });
  return ids;
}
