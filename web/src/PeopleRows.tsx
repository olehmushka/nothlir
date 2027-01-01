import { Collection, ListBox, ListBoxItem, ListBoxLoadMoreItem, ListLayout, Virtualizer } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { MainName } from "./MainName";
import { formsOf, type ListedPerson, type usePeople } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import "./people.css";

interface Props {
  /** The address that a row opens. A list without addresses has onChoose. */
  addressOf?: (personId: string) => string;
  onChoose?: (person: ListedPerson) => void;
  people: ListedPerson[];
  list: Pick<
    ReturnType<typeof usePeople>,
    "fetchNextPage" | "hasNextPage" | "isFetchingNextPage" | "isFetchNextPageError"
  >;
}

// A long name takes more than one line, so each row is measured when it is drawn. Until then this is its height.
const layoutOptions = { estimatedRowSize: 48 };

/** The rows of the list. Only the visible ones are drawn, and the next part is read when the user comes near the end. */
export function PeopleRows({ addressOf, onChoose, people, list }: Props) {
  const intl = useIntl();

  function loadMore() {
    // After a problem, the user decides when to ask again.
    if (!list.isFetchingNextPage && !list.isFetchNextPageError) {
      void list.fetchNextPage();
    }
  }

  return (
    <>
      <Virtualizer layout={ListLayout} layoutOptions={layoutOptions}>
        <ListBox
          className="react-aria-ListBox people-list"
          aria-label={intl.formatMessage({ id: "people.heading" })}
          onAction={(id) => {
            const person = people.find((one) => one.id === id);
            if (person !== undefined) onChoose?.(person);
          }}
        >
          <Collection items={people} dependencies={[intl, addressOf]}>
            {(person) => {
              const forms = formsOf(person);
              return (
                <ListBoxItem
                  href={addressOf?.(person.id)}
                  textValue={
                    forms.map(({ fullName }) => fullName).join(" ") || intl.formatMessage({ id: "name.unknown" })
                  }
                >
                  <MainName forms={forms} />
                </ListBoxItem>
              );
            }}
          </Collection>
          {list.hasNextPage && (
            <ListBoxLoadMoreItem onLoadMore={loadMore} isLoading={list.isFetchingNextPage}>
              <FormattedMessage id="reading.waiting" />
            </ListBoxLoadMoreItem>
          )}
        </ListBox>
      </Virtualizer>
      {list.isFetchNextPageError && <ReadingProblem onTryAgain={() => void list.fetchNextPage()} />}
    </>
  );
}
