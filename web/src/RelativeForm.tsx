import { type SubmitEvent, useEffect, useId, useRef, useState } from "react";
import { CheckboxButton, CheckboxField, CheckboxGroup, Label, RadioGroup } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { Choice } from "./Choice";
import { FormButtons } from "./FormButtons";
import { KindSelect } from "./KindSelect";
import { MainName } from "./MainName";
import { NameFields } from "./NameFields";
import { emptyName, type NameValues } from "./nameValues";
import {
  newPerson,
  type NewRelative,
  type ParentageKind,
  type Relatives,
  type SexValue,
  useAddRelative,
  useRelatives,
} from "./people";
import { ReadingProblem } from "./ReadingProblem";
import { SexField } from "./SexField";
import { personFormTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree } from "./trees";
import "./trees.css";

/** What the buttons in the tree add (KIN-028). The button in the panel adds "any" relative. */
export type RelativeLink = "parent" | "partner" | "child" | "any";

/** The words that the user chooses from. Most of them say the sex too (GEN-018). */
const relations = {
  father: { link: "parent", sex: "male", text: "relative.father" },
  mother: { link: "parent", sex: "female", text: "relative.mother" },
  son: { link: "child", sex: "male", text: "relative.son" },
  daughter: { link: "child", sex: "female", text: "relative.daughter" },
  brother: { link: "sibling", sex: "male", text: "relative.brother" },
  sister: { link: "sibling", sex: "female", text: "relative.sister" },
  partner: { link: "partner", sex: null, text: "relative.partner" },
} as const;

type RelationWord = keyof typeof relations;
const words = Object.keys(relations) as RelationWord[];

const headings = {
  parent: "relative.addParent",
  partner: "relative.addPartner",
  child: "relative.addChild",
  any: "relative.add",
} as const satisfies Record<RelativeLink, string>;

// React Aria needs a text for each choice, and this can't be an ID.
const notKnown = "notKnown";

interface Props {
  tree: Tree;
  /** The person from whom the form was opened. */
  personId: string;
  link: RelativeLink;
  /** Tells if the form holds something that is not saved. */
  onTyped: (hasTyped: boolean) => void;
  /** Prepares the page for the new person, and gives the function that shows them. */
  onAdded: (personId: string) => Promise<() => void>;
  onCancel: () => void;
}

/** The form that adds a new relative of a person in one step (GEN-010). */
export function RelativeForm(props: Props) {
  const { tree, personId, link } = props;
  // The form suggests parents from these.
  const { data: relatives, isError, refetch } = useRelatives(tree.id, personId);
  const headingId = useId();
  const heading = useRef<HTMLHeadingElement>(null);
  useEffect(() => {
    heading.current?.focus();
  }, []);

  return (
    <>
      <h3 id={headingId} ref={heading} tabIndex={-1} className="form-heading">
        <FormattedMessage id={headings[link]} />
      </h3>
      {relatives !== undefined && <Fields {...props} relatives={relatives} headingId={headingId} />}
      {relatives === undefined && isError && <ReadingProblem onTryAgain={() => void refetch()} />}
      {relatives === undefined && !isError && (
        <p>
          <FormattedMessage id="reading.waiting" />
        </p>
      )}
    </>
  );
}

function Fields({
  tree,
  personId,
  link,
  relatives,
  headingId,
  onTyped,
  onAdded,
  onCancel,
}: Props & { relatives: Relatives; headingId: string }) {
  const intl = useIntl();
  const add = useAddRelative({ treeId: tree.id, personId });
  const offered = words.filter((word) => link === "any" || relations[word].link === link);
  const [word, setWord] = useState<RelationWord | null>(offered.length === 1 ? (offered[0] ?? null) : null);
  const [isWordMissing, setIsWordMissing] = useState(false);
  const [kind, setKind] = useState<ParentageKind>("birth");
  // GEN-024: the partners are in the order in which they were added, and the last one is suggested.
  const [otherParent, setOtherParent] = useState(relatives.partners.at(-1)?.personId ?? notKnown);
  // GEN-011: a brother or a sister has the same parents, until the user says something else.
  const [shared, setShared] = useState(() => relatives.parents.map((parent) => parent.personId));
  const [name, setName] = useState<NameValues>(() => emptyName(tree));
  const [sex, setSex] = useState<SexValue | null>(null);
  // A second press must not add the person twice. The state of the request reaches the page a moment after the press, and
  // the form is still there for a moment after the answer, so the form remembers by itself that it has sent the person.
  const isSent = useRef(false);
  const isOpen = useRef(false);
  const problem = add.error?.problem;
  // A button in the tree says the link already, and then only the word is missing.
  const relation = word !== null ? relations[word].link : link === "any" ? null : link;

  useEffect(() => {
    isOpen.current = true;
    return () => {
      isOpen.current = false;
      // Nothing in the form can be lost any more.
      onTyped(false);
    };
  }, [onTyped]);

  // Another window can change the relatives while the form is open. Only people who are in the lists now are sent.
  const otherParents = [
    ...new Set([
      ...relatives.partners.map((partner) => partner.personId),
      ...relatives.children.flatMap((child) => child.otherParents.map((parent) => parent.personId)),
    ]),
  ];
  const chosenOther = otherParents.includes(otherParent) ? otherParent : notKnown;
  const parents = relatives.parents.map((parent) => parent.personId);
  const chosenShared = parents.filter((id) => shared.includes(id));

  /** Keeps a value that the user chose. */
  function edit<Value>(set: (value: Value) => void) {
    return (value: Value) => {
      set(value);
      onTyped(true);
    };
  }

  function chooseWord(next: RelationWord) {
    // A sex that only came from the word before goes away with it.
    const before = word === null ? null : relations[word].sex;
    setSex(relations[next].sex ?? (sex === before ? null : sex));
    setWord(next);
    setIsWordMissing(false);
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (isSent.current) {
      return;
    }
    if (word === null || relation === null) {
      setIsWordMissing(true);
      return;
    }
    isSent.current = true;
    const values: NewRelative = { relation, person: newPerson(name, sex) };
    if (relation === "parent" || relation === "child") values.kind = kind;
    if (relation === "child" && chosenOther !== notKnown) values.otherParentId = chosenOther;
    if (relation === "sibling" && parents.length > 0) values.sharedParentIds = chosenShared;
    add.mutate(values, {
      onSuccess: ({ id }) => {
        onTyped(false);
        void onAdded(id).then((show) => {
          // The user can leave the form before the tree is ready, and then the page stays where they went.
          if (isOpen.current) show();
        });
      },
      onError: () => {
        isSent.current = false;
      },
    });
  }

  const nameOf = (id: string) => {
    const person = relatives.people.find((someone) => someone.id === id);
    return <MainName forms={[person?.name, person?.secondName].filter((form) => form !== undefined)} />;
  };

  return (
    <form className="tree-form relative-form" aria-labelledby={headingId} onSubmit={submit}>
      {offered.length > 1 && (
        <RadioGroup
          className="react-aria-RadioGroup short-choices"
          value={word}
          onChange={edit((next: string) => {
            const chosen = offered.find((one) => one === next);
            if (chosen !== undefined) chooseWord(chosen);
          })}
        >
          <Label>
            <FormattedMessage id="relative.relation" />
          </Label>
          {offered.map((one) => (
            <Choice key={one} value={one}>
              <FormattedMessage id={relations[one].text} />
            </Choice>
          ))}
        </RadioGroup>
      )}
      {(relation === "parent" || relation === "child") && <KindSelect value={kind} onChange={edit(setKind)} />}
      {relation === "child" && (
        <RadioGroup value={chosenOther} onChange={edit(setOtherParent)}>
          <Label>
            <FormattedMessage id="relative.otherParent" />
          </Label>
          {otherParents.map((id) => (
            <Choice key={id} value={id}>
              {nameOf(id)}
            </Choice>
          ))}
          <Choice value={notKnown}>
            <FormattedMessage id="relative.notKnown" />
          </Choice>
        </RadioGroup>
      )}
      {relation === "sibling" && parents.length === 0 && (
        <p>
          <FormattedMessage id="relative.noParents" />
        </p>
      )}
      {relation === "sibling" && parents.length > 0 && (
        <CheckboxGroup value={chosenShared} onChange={edit(setShared)}>
          <Label>
            <FormattedMessage id="relative.sharedParents" />
          </Label>
          {parents.map((id) => (
            <CheckboxField key={id} value={id}>
              <CheckboxButton>
                <span>{nameOf(id)}</span>
              </CheckboxButton>
            </CheckboxField>
          ))}
        </CheckboxGroup>
      )}
      <NameFields
        values={name}
        onChange={edit(setName)}
        surnameLabel={intl.formatMessage({ id: "name.surnameAtBirth" })}
        startsWithFocus={false}
      />
      <SexField value={sex} onChange={edit(setSex)} />
      {isWordMissing && (
        <p role="alert" className="problem">
          <FormattedMessage id="relative.choose" />
        </p>
      )}
      {!isWordMissing && problem !== undefined && problem !== "changed" && (
        <TreeProblemText problem={problem} texts={personFormTexts} />
      )}
      <FormButtons onCancel={onCancel} />
    </form>
  );
}
