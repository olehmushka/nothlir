import { type SubmitEvent, useEffect, useId, useRef, useState } from "react";
import { Button, CheckboxButton, CheckboxField, CheckboxGroup, Label, RadioGroup } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { Choice } from "./Choice";
import { FormButtons } from "./FormButtons";
import { KindSelect } from "./KindSelect";
import { MainName } from "./MainName";
import { NameFields } from "./NameFields";
import { emptyName, type NameValues } from "./nameValues";
import {
  formsOf,
  type ListedPerson,
  newPerson,
  type NewRelative,
  type ParentageKind,
  type Relatives,
  type SexValue,
  useAddRelative,
  useRelatives,
} from "./people";
import { PersonChoice } from "./PersonChoice";
import { ReadingProblem } from "./ReadingProblem";
import { SexField } from "./SexField";
import { personFormTexts, TreeProblemText } from "./TreeProblemText";
import type { Tree, TreeProblem } from "./trees";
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

/** With another kind of link, the server can accept these two people (ONT-020, ONT-021). */
const kindProblems: (TreeProblem | undefined)[] = [
  "parentageExists",
  "secondBirthFather",
  "secondBirthMother",
  "thirdBirthParent",
  "thirdGeneticParent",
];

/** A brother or a sister gets the kinds of links from the shared parents, so there the user can't choose another kind. */
const siblingTexts = {
  ...personFormTexts,
  parentageExists: "relative.siblingLinked",
  secondBirthFather: "relative.siblingHasParents",
  secondBirthMother: "relative.siblingHasParents",
  thirdBirthParent: "relative.siblingHasParents",
  thirdGeneticParent: "relative.siblingHasParents",
} as const;

interface Props {
  tree: Tree;
  /** The person from whom the form was opened. */
  personId: string;
  link: RelativeLink;
  /** Tells if the form holds something that is not saved. */
  onTyped: (hasTyped: boolean) => void;
  /** Prepares the page for the new relative, and gives the function that shows them. */
  onAdded: (personId: string) => Promise<() => void>;
  onCancel: () => void;
}

/** The form that adds a relative of a person in one step (GEN-010). They are new, or already in the tree. */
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
  const [isInTree, setIsInTree] = useState(false);
  const [existing, setExisting] = useState<ListedPerson | null>(null);
  const [missing, setMissing] = useState<"word" | "person" | null>(null);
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
  const kindButton = useRef<HTMLButtonElement>(null);
  const problem = add.error?.problem;
  // A button in the tree says the link already, and then only the word is missing.
  const relation = word !== null ? relations[word].link : link === "any" ? null : link;
  // The word only adds the sex to the link of the button, and someone in the tree has their own.
  const needsWord = offered.length > 1 && !(isInTree && link !== "any");
  const isKindProblem = kindProblems.includes(problem) && (relation === "parent" || relation === "child");

  useEffect(() => {
    isOpen.current = true;
    return () => {
      isOpen.current = false;
      // Nothing in the form can be lost any more.
      onTyped(false);
    };
  }, [onTyped]);

  // Without a known parent, there is no shared parent to choose. Then the one from the tree has parents (GEN-011).
  const textsForSibling =
    relatives.parents.length === 0 ? { ...siblingTexts, noSharedParent: "relative.siblingParentsKnown" } : siblingTexts;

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

  /** Takes the reason away when it was about another person. */
  function forgetProblem() {
    setMissing(null);
    // While the server has not answered, a reset would also lose the answer.
    if (add.isError) add.reset();
  }

  function chooseWord(next: RelationWord) {
    // A sex that only came from the word before goes away with it.
    const before = word === null ? null : relations[word].sex;
    setSex(relations[next].sex ?? (sex === before ? null : sex));
    setWord(next);
    setMissing(null);
  }

  /** Shows the relative in the tree, and this closes the form. */
  function show(id: string) {
    onTyped(false);
    void onAdded(id).then((showAdded) => {
      // The user can leave the form before the tree is ready, and then the page stays where they went.
      if (isOpen.current) showAdded();
    });
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (isSent.current) {
      return;
    }
    if (relation === null || (needsWord && word === null)) {
      setMissing("word");
      return;
    }
    if (isInTree && existing === null) {
      setMissing("person");
      return;
    }
    setMissing(null);
    isSent.current = true;
    const values: NewRelative = {
      relation,
      ...(isInTree && existing !== null ? { personId: existing.id } : { person: newPerson(name, sex) }),
    };
    if (relation === "parent" || relation === "child") values.kind = kind;
    if (relation === "child" && chosenOther !== notKnown) values.otherParentId = chosenOther;
    if (relation === "sibling" && parents.length > 0) values.sharedParentIds = chosenShared;
    add.mutate(values, {
      onSuccess: ({ id }) => {
        show(id);
      },
      onError: (error) => {
        isSent.current = false;
        // The reason is next to this button, which offers another kind.
        if (kindProblems.includes(error.problem)) kindButton.current?.focus();
      },
    });
  }

  const nameOf = (id: string) => {
    const person = relatives.people.find((someone) => someone.id === id);
    return <MainName key={id} forms={person === undefined ? [] : formsOf(person)} />;
  };

  // ONT-023: the answer holds the union that exists.
  const couplePartner = add.error?.newer?.partnerIds.find((id) => id !== personId);
  const problemText = problem !== undefined && problem !== "changed" && (
    <TreeProblemText problem={problem} texts={relation === "sibling" ? textsForSibling : personFormTexts} />
  );

  return (
    <form className="tree-form relative-form" aria-labelledby={headingId} onSubmit={submit}>
      <RadioGroup
        className="react-aria-RadioGroup short-choices"
        value={isInTree ? "inTree" : "new"}
        onChange={(next) => {
          setIsInTree(next === "inTree");
          forgetProblem();
        }}
      >
        <Label>
          <FormattedMessage id="relative.who" />
        </Label>
        <Choice value="new">
          <FormattedMessage id="relative.newPerson" />
        </Choice>
        <Choice value="inTree">
          <FormattedMessage id="relative.inTree" />
        </Choice>
      </RadioGroup>
      {needsWord && (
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
      {(relation === "parent" || relation === "child") && (
        <KindSelect value={kind} onChange={edit(setKind)} buttonRef={kindButton} />
      )}
      {missing === null && isKindProblem && problemText}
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
      {isInTree ? (
        <PersonChoice
          treeId={tree.id}
          exceptId={personId}
          value={existing}
          onChange={edit((person) => {
            setExisting(person);
            forgetProblem();
          })}
        />
      ) : (
        <>
          <NameFields
            values={name}
            onChange={edit(setName)}
            surnameLabel={intl.formatMessage({ id: "name.surnameAtBirth" })}
            startsWithFocus={false}
          />
          <SexField value={sex} onChange={edit(setSex)} />
        </>
      )}
      {missing !== null && (
        <p role="alert" className="problem">
          <FormattedMessage id={missing === "word" ? "relative.choose" : "relative.choosePerson"} />
        </p>
      )}
      {missing === null && !isKindProblem && problemText}
      {missing === null && couplePartner !== undefined && existing !== null && (
        <Button
          onPress={() => {
            show(couplePartner);
          }}
        >
          <FormattedMessage
            id="relative.showCouple"
            values={{ person: nameOf(personId), partner: <MainName key="partner" forms={formsOf(existing)} /> }}
          />
        </Button>
      )}
      <FormButtons onCancel={onCancel} />
    </form>
  );
}
