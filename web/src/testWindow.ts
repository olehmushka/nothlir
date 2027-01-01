// The tests have no real page, so nothing in it has a size. This gives one to the window of the tree, because only the
// cards near its visible part are drawn. Some tests have no page at all, and need nothing from here.
if (typeof HTMLElement !== "undefined") {
  const sizes = { clientWidth: 1280, clientHeight: 720 };
  for (const [name, size] of Object.entries(sizes)) {
    Object.defineProperty(HTMLElement.prototype, name, {
      configurable: true,
      get(this: HTMLElement) {
        return this.classList.contains("tree-window") ? size : 0;
      },
    });
  }

  // In a browser, each event of the mouse knows its window. The events of the tests do not, and d3 needs it.
  Object.defineProperty(UIEvent.prototype, "view", { configurable: true, get: () => window });
  // The events of user-event even say that they have no window. In a browser, d3 stops this event in the tree as well.
  const stopWithoutWindow = (event: MouseEvent) => {
    if (event.view === null && (event.target as Element).closest(".tree-window")) event.stopPropagation();
  };
  window.addEventListener("mousedown", stopWithoutWindow, true);

  // The size never changes here.
  globalThis.ResizeObserver = class {
    observe() {
      return undefined;
    }
    unobserve() {
      return undefined;
    }
    disconnect() {
      return undefined;
    }
  };
}
