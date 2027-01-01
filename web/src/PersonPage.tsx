import { Fragment } from "react";
import { FormattedMessage } from "react-intl";
import { useParams } from "react-router";

import { useLanguage } from "./LanguageContext";
import { nameOfLanguage } from "./nameLanguages";
import { NameText } from "./NameText";
import { NotFoundPage } from "./NotFoundPage";
import { mainForms, type Name, type NameForm, type Person, usePerson } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import { useTree } from "./trees";
import "./person.css";

const typeMessageIds = {
  birth: "name.birth",
  married: "name.married",
  religious: "name.religious",
} as const;

const sexMessageIds = {
  female: "sex.female",
  male: "sex.male",
  other: "sex.other",
} as const;

// It also keeps two names apart for a screen reader.
const space = " ";

export function PersonPage() {
  const { treeId = "", personId = "" } = useParams();
  // The tree says in which languages the heading shows the name.
  const tree = useTree(treeId);
  const person = usePerson(treeId, personId);

  if (tree.data !== undefined && person.data !== undefined) {
    return <PersonDetails person={person.data} forms={mainForms(person.data, tree.data)} />;
  }
  const problems = [tree.error?.problem, person.error?.problem];
  // An address with a part that is not an ID at all is a bad request.
  if (problems.includes("notFound") || problems.includes("badRequest")) {
    return <NotFoundPage />;
  }
  if (tree.isError || person.isError) {
    return (
      <ReadingProblem
        onTryAgain={() => {
          for (const question of [tree, person]) {
            if (question.isError) {
              void question.refetch();
            }
          }
        }}
      />
    );
  }
  return (
    <p>
      <FormattedMessage id="reading.waiting" />
    </p>
  );
}

function PersonDetails({ person, forms }: { person: Person; forms: NameForm[] }) {
  return (
    <>
      <h1 className="person-heading">
        {forms.length === 0 && <FormattedMessage id="name.unknown" />}
        {forms.map(({ language, fullName }, index) => (
          // Both forms can be in the same language, when the original takes the place of a missing one.
          <Fragment key={index}>
            {index > 0 && space}
            <NameText language={language}>{fullName}</NameText>
          </Fragment>
        ))}
      </h1>
      {person.names.map((name) => (
        <NameForms key={name.id} name={name} />
      ))}
      <section>
        <h2>
          <FormattedMessage id="sex.heading" />
        </h2>
        <p>
          <FormattedMessage id={person.sex === undefined ? "sex.unknown" : sexMessageIds[person.sex.value]} />
        </p>
      </section>
    </>
  );
}

function NameForms({ name: { type, forms } }: { name: Name }) {
  const { language: pageLanguage } = useLanguage();

  return (
    <section>
      <h2>
        <FormattedMessage id={typeMessageIds[type]} />
      </h2>
      <dl className="name-forms">
        {forms.map(({ language, original, fullName }, index) => {
          const languageName = nameOfLanguage(pageLanguage.code, language);
          return (
            // One name can have several forms in the same language (GEN-042), and a form has no ID.
            <div key={index}>
              <dt>
                {original ? <FormattedMessage id="name.original" values={{ language: languageName }} /> : languageName}
              </dt>
              <dd>
                <NameText language={language}>{fullName}</NameText>
              </dd>
            </div>
          );
        })}
      </dl>
    </section>
  );
}
