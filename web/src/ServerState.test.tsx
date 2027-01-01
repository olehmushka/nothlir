import { act, cleanup, render, screen } from "@testing-library/react";
import { userEvent } from "@testing-library/user-event";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { App } from "./App";
import { languages } from "./languages";

const texts = {
  en: {
    waiting: "Asking the server…",
    works: "Everything works",
    databaseUnavailable: "The database is unavailable",
    noConnection: "No connection to the server",
  },
  uk: {
    waiting: "Запитуємо сервер…",
    works: "Усе працює",
    databaseUnavailable: "База даних недоступна",
    noConnection: "Немає з’єднання із сервером",
  },
  he: {
    waiting: "פונים לשרת…",
    works: "הכול עובד",
    databaseUnavailable: "מסד הנתונים אינו זמין",
    noConnection: "אין חיבור לשרת",
  },
};

const answers = {
  works: () => Promise.resolve(Response.json({ status: "ok" })),
  databaseUnavailable: () => Promise.resolve(Response.json({ status: "database unavailable" }, { status: 503 })),
  noConnection: () => Promise.reject(new TypeError("Failed to fetch")),
};

const fetchMock = vi.fn<typeof fetch>();

beforeEach(() => {
  localStorage.clear();
  // The state is in the frame of every page. This page asks the server for nothing else.
  window.history.replaceState(null, "", "/no/such/page");
  fetchMock.mockReset();
  // The client sends one Request. The tests need only its address and its signal.
  vi.stubGlobal("fetch", (request: Request) =>
    fetchMock(new URL(request.url).pathname, { signal: request.signal }),
  );
});

afterEach(() => {
  cleanup();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

// Every test reads the state from the element with the role "status", because a screen reader reads changes in it aloud.
function shownState() {
  return screen.getByRole("status").textContent;
}

function neverAnswer(_input: unknown, init?: RequestInit) {
  return new Promise<Response>((_resolve, reject) => {
    init?.signal?.addEventListener("abort", () => {
      reject(new DOMException("The request was stopped", "AbortError"));
    });
  });
}

test("the page asks the server for its health", async () => {
  fetchMock.mockImplementation(answers.works);

  render(<App />);

  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.works);
  });
  expect(fetchMock.mock.calls.map(([address]) => address)).toEqual(["/api/health"]);
});

const states = ["works", "databaseUnavailable", "noConnection"] as const;

test.each(languages.flatMap(({ code }) => states.map((state) => [code, state] as const)))(
  "MAP-011: in the language %s the page shows the state %s",
  async (code, state) => {
    localStorage.setItem("nothlir.language", code);
    fetchMock.mockImplementation(answers[state]);

    render(<App />);

    expect(shownState()).toBe(texts[code].waiting);
    await vi.waitFor(() => {
      expect(shownState()).toBe(texts[code][state]);
    });
  },
);

test.each([
  ["status 500 from Vite", () => new Response("", { status: 500 })],
  ["a page instead of JSON", () => new Response("<!doctype html>")],
  ["a code that the client does not know", () => Response.json({ status: "other" })],
  ["status 503 with a code that the client does not know", () => Response.json({ status: "other" }, { status: 503 })],
  ["status 503 with an error code", () => Response.json({ code: "internal_error" }, { status: 503 })],
  ["status 503 with a page instead of JSON", () => new Response("<!doctype html>", { status: 503 })],
  ["JSON that is not an object", () => Response.json(null)],
  ["the code ok with status 500", () => Response.json({ status: "ok" }, { status: 500 })],
])("%s means that there is no connection", async (_name, answer) => {
  fetchMock.mockImplementation(() => Promise.resolve(answer()));

  render(<App />);

  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.noConnection);
  });
});

test("a server that does not answer in 10 seconds means that there is no connection", async () => {
  vi.useFakeTimers();
  fetchMock.mockImplementation(neverAnswer);
  render(<App />);

  await act(() => vi.advanceTimersByTimeAsync(9_999));
  expect(shownState()).toBe(texts.en.waiting);

  await act(() => vi.advanceTimersByTimeAsync(1));
  expect(shownState()).toBe(texts.en.noConnection);
});

test("the user asks again, and a screen reader is told about each change", async () => {
  const user = userEvent.setup();
  fetchMock.mockImplementationOnce(answers.noConnection);
  render(<App />);
  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.noConnection);
  });
  const status = screen.getByRole("status");
  const button = screen.getByRole("button", { name: "Ask again" });

  let answer: (response: Response) => void = () => undefined;
  fetchMock.mockImplementationOnce(() => new Promise((resolve) => (answer = resolve)));
  await user.click(button);

  expect(status.textContent).toBe(texts.en.waiting);
  // The button stays in place, so a user of the keyboard does not lose the focus.
  expect(document.activeElement).toBe(button);

  answer(Response.json({ status: "ok" }));
  await vi.waitFor(() => {
    expect(status.textContent).toBe(texts.en.works);
  });
  // A screen reader follows the element. If the page made a new one, the change could be lost.
  expect(screen.getByRole("status")).toBe(status);
});

test("an old answer does not replace the answer to a newer question", async () => {
  const user = userEvent.setup();
  let answerFirst: (response: Response) => void = () => undefined;
  fetchMock.mockImplementationOnce(() => new Promise((resolve) => (answerFirst = resolve)));
  fetchMock.mockImplementationOnce(answers.works);
  render(<App />);

  await user.click(screen.getByRole("button", { name: "Ask again" }));
  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.works);
  });
  await act(async () => {
    answerFirst(Response.json({ status: "database unavailable" }, { status: 503 }));
    await new Promise((resolve) => setTimeout(resolve, 0));
  });

  expect(shownState()).toBe(texts.en.works);
});

test("on the page of a tree, only a problem with the server takes space", async () => {
  const user = userEvent.setup();
  window.history.replaceState(null, "", "/trees/0199a000-0000-7000-8000-000000000001");
  fetchMock.mockImplementation(answers.noConnection);
  render(<App />);
  const isQuiet = () => screen.getByRole("status").parentElement?.hasAttribute("data-quiet");
  // Nothing is known yet, so the page does not show a box that goes away a moment later.
  expect(isQuiet()).toBe(true);

  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.noConnection);
  });
  expect(isQuiet()).toBe(false);
  fetchMock.mockImplementation(answers.works);
  await user.click(screen.getByRole("button", { name: "Ask again" }));
  await vi.waitFor(() => {
    expect(shownState()).toBe(texts.en.works);
  });
  expect(isQuiet()).toBe(true);
});
