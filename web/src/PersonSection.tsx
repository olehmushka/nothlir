import { type ReactNode, useId } from "react";

/** A part of the panel with the name of its heading, so that a screen reader says what a button in it changes. */
export function PersonSection({ heading, children }: { heading: ReactNode; children: ReactNode }) {
  const id = useId();
  return (
    <section className="person-section" aria-labelledby={id}>
      <h3 id={id}>{heading}</h3>
      {children}
    </section>
  );
}
