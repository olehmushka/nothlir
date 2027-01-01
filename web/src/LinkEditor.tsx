import type { UseMutationResult } from "@tanstack/react-query";
import { type ReactNode, type SubmitEvent, useEffect, useId, useRef, useState } from "react";
import { Button } from "react-aria-components";
import { FormattedMessage } from "react-intl";

import { DeleteLinkDialog } from "./DeleteLinkDialog";
import { FormButtons } from "./FormButtons";
import { KindSelect } from "./KindSelect";
import {
  type Parentage,
  type Union,
  unionKindMessageIds,
  useChangeParentage,
  useChangeUnionKind,
  useDeleteParentage,
  useDeleteUnion,
} from "./links";
import { NewerValue } from "./NewerValue";
import { kindMessageIds } from "./people";
import { personButtonTexts, TreeProblemText } from "./TreeProblemText";
import type { TreeError } from "./trees";
import { UnionKindField } from "./UnionKindField";
import "./trees.css";

interface Shared {
  treeId: string;
  /** What the relative is to the chosen person, with their name. */
  heading: ReactNode;
  /** Tells if the form holds something that is not saved. */
  onTyped: (hasTyped: boolean) => void;
  onClose: () => void;
  onDeleted: () => void;
}

interface ParentageProps extends Shared {
  parentage: Parentage;
  child: ReactNode;
  parent: ReactNode;
}

/** The form that changes the kind of a link between a child and a parent, or deletes the link (ONT-020). */
export function ParentageEditor({ parentage, child, parent, ...shared }: ParentageProps) {
  return (
    <LinkForm
      {...shared}
      link={parentage}
      valueOf={({ kind }) => kind}
      textOf={(kind) => kindMessageIds[kind]}
      field={(value, onChange) => <KindSelect value={value} onChange={onChange} />}
      change={useChangeParentage(shared.treeId)}
      remove={useDeleteParentage(shared.treeId)}
      deleteText="link.delete"
      question={<FormattedMessage id="link.deleteQuestion" values={{ child, parent }} />}
      whatStays="link.bothStay"
    />
  );
}

interface UnionProps extends Shared {
  union: Union;
  person: ReactNode;
  partner: ReactNode;
}

/** The form that changes the kind of a couple, or deletes the couple (GEN-012). */
export function UnionEditor({ union, person, partner, ...shared }: UnionProps) {
  return (
    <LinkForm
      {...shared}
      link={union}
      valueOf={({ kind }) => kind?.value ?? null}
      textOf={(kind) => (kind === null ? "union.notKnown" : unionKindMessageIds[kind])}
      field={(value, onChange) => <UnionKindField value={value} onChange={onChange} />}
      // The application makes some couples by itself, and the user must not take them for a marriage.
      note={({ kind }) => kind === undefined && <FormattedMessage id="union.noMarriage" />}
      change={useChangeUnionKind(shared.treeId)}
      remove={useDeleteUnion(shared.treeId)}
      deleteText="union.delete"
      question={<FormattedMessage id="union.deleteQuestion" values={{ person, partner }} />}
      whatStays="union.bothStay"
    />
  );
}

interface FormProps<Link, Value> extends Shared {
  link: Link;
  valueOf: (link: Link) => Value;
  /** The ID of the text for a value. */
  textOf: (value: Value) => string;
  field: (value: Value, onChange: (value: Value) => void) => ReactNode;
  /** What the user should know about the link that they saw. */
  note?: (link: Link) => ReactNode;
  change: UseMutationResult<unknown, TreeError<Link>, { seen: Link; value: Value }>;
  remove: UseMutationResult<unknown, TreeError<Link>, { seen: Link }>;
  deleteText: string;
  question: ReactNode;
  /** The ID of the text that says what a deletion does not delete. */
  whatStays: string;
}

function LinkForm<Link, Value>({
  heading,
  onTyped,
  onClose,
  onDeleted,
  link,
  valueOf,
  textOf,
  field,
  note,
  change,
  remove,
  deleteText,
  question,
  whatStays,
}: FormProps<Link, Value>) {
  // A newer link from the server does not change the form or the version (MAP-009).
  const [seen, setSeen] = useState(link);
  const [value, setValue] = useState(() => valueOf(link));
  const [isDeleting, setIsDeleting] = useState(false);
  const headingId = useId();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const problem = change.error?.problem;
  const newer = change.error?.newer;
  const noteText = note?.(seen);

  useEffect(() => {
    headingRef.current?.focus();
  }, []);
  // When the form is gone in any way, nothing in it can be lost any more.
  useEffect(
    () => () => {
      onTyped(false);
    },
    [onTyped],
  );

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (change.isPending) {
      return;
    }
    change.mutate(
      { seen, value },
      {
        onSuccess: onClose,
        onError: ({ problem, newer }) => {
          if (newer !== undefined) {
            // The page shows the newer kind now, so the next save may replace it.
            setSeen(newer);
          } else if (problem !== "noConnection") {
            // The server will refuse the same kind again, so the form shows what is true (ONT-021).
            setValue(valueOf(seen));
            onTyped(false);
          }
        },
      },
    );
  }

  return (
    <section className="person-section" aria-labelledby={headingId}>
      <h3 id={headingId} ref={headingRef} tabIndex={-1} className="form-heading">
        {heading}
      </h3>
      <form className="tree-form" onSubmit={submit}>
        {Boolean(noteText) && <p>{noteText}</p>}
        {field(value, (next) => {
          setValue(() => next);
          onTyped(true);
        })}
        {newer !== undefined && (
          <NewerValue text={<FormattedMessage id="link.changed" />} onTake={onClose}>
            <p>
              <FormattedMessage id={textOf(valueOf(newer))} />
            </p>
          </NewerValue>
        )}
        {problem !== undefined && problem !== "changed" && (
          <TreeProblemText problem={problem} texts={personButtonTexts} />
        )}
        <FormButtons onCancel={onClose} />
        <Button
          onPress={() => {
            if (!change.isPending) setIsDeleting(true);
          }}
        >
          <FormattedMessage id={deleteText} />
        </Button>
      </form>
      {isDeleting && (
        <DeleteLinkDialog
          link={seen}
          kindOf={(one) => <FormattedMessage id={textOf(valueOf(one))} />}
          remove={remove}
          question={question}
          whatStays={<FormattedMessage id={whatStays} />}
          onDeleted={onDeleted}
          onClose={() => {
            remove.reset();
            setIsDeleting(false);
          }}
        />
      )}
    </section>
  );
}
