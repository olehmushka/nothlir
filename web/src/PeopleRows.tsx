import { Collection, ListBox, ListBoxItem, ListBoxLoadMoreItem, ListLayout, Virtualizer } from "react-aria-components";
import { FormattedMessage, useIntl } from "react-intl";

import { MainName } from "./MainName";
import type { ListedPerson, usePeople } from "./people";
import { ReadingProblem } from "./ReadingProblem";
import "./people.css";

interface Props {
  treeId: string;
  people: ListedPerson[];
  list: Pick<
    ReturnType<typeof usePeople>,
    "fetchNextPage" | "hasNextPage" | "isFetchingNextPage" | "isFetchNextPageError"
  >;
}

// A long name takes more than one line, so each row is measured when it is drawn. Until then this is its height.
const layoutOptions = { estimatedRowSize: 48 };

/** The rows of the list. Only the visible ones are drawn, and the next part is read when the user comes near the end. */
export function PeopleRows({ treeId, people, list }: Props) {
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
        <ListBox className="react-aria-ListBox people-list" aria-label={intl.formatMessage({ id: "people.heading" })}>
          <Collection items={people} dependencies={[intl, treeId]}>
            {(person) => {
              const forms = [person.name, person.secondName].filter((form) => form !== undefined);
              return (
                <ListBoxItem
                  href={`/trees/${treeId}/people/${person.id}`}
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
