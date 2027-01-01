# Genealogy

This context keeps everything we claim about people, unions and events. It finds conflicts and lets the user resolve them. It
does not calculate relations such as "cousin" (Kinship does), and it does not describe sources or places.

Requirement prefix: `GEN`

## Ontology concepts used

Person, Union, Event, and all [claims](../ontology.md#claims). All `ONT` rules apply here and are not repeated.

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Person | Aggregate | A person with their names, sex, parentages, attributes, associations and absences. Known by ID |
| Union | Aggregate | Two people and the kind of their union. Known by ID, and unique for the two people |
| Event | Aggregate | One event with its type, dates, locations and participants. Known by ID |
| Claim | Entity | One statement with a status and links to citations. It lives inside one of the three aggregates |
| Conflict | Calculated | Claims of one kind about one thing that can't all be true |
| Merge | Aggregate | Which two people were merged and what each one had, so that it can be undone |

A claim has one status: **open**, **accepted** or **rejected**.

## Commands and events

Every command comes from a user or from Exchange. Every event also carries the tree, the user and the time.

| Command | Event on success |
| :-- | :-- |
| Add, change or delete a person | PersonAdded, PersonChanged, PersonDeleted |
| Restore a deleted person | PersonRestored |
| Add or change a union, or delete it | UnionAdded, UnionChanged, UnionDeleted |
| Add, change or delete an event | EventAdded, EventChanged, EventDeleted |
| Add, change or delete a claim | The "changed" event of its person, union or event |
| Accept, reject or reopen a claim | ConflictResolved or ConflictOpened, if that is the result |
| Merge two people, or undo it | PeopleMerged, MergeUndone |
| Mark two people as different | PeopleMarkedDifferent |
| Dismiss a warning | WarningDismissed |

## Links to other contexts

It uses Sources, Places and Trees, and offers people, unions and events to Kinship, Search and Exchange. The details are in
the [context map](../context-map.md).

## Requirements: claims and conflicts

### GEN-001: A new claim is open

It becomes accepted or rejected only when the user decides, or when an import says so (EXC-006, EXC-013). A claim without a conflict can stay open for ever.

### GEN-002: Accepting a claim rejects only the claims that disagree with it

- Given birth dates "1901", "12 March 1901" and "5 May 1901", when "12 March 1901" is accepted, then only "5 May 1901" is rejected.

### GEN-003: When claims agree, the most precise one is shown

- Given birth dates "1901" and "12 March 1901", then "12 March 1901" is shown, and is not marked as disputed.

### GEN-004: A rejected claim takes no part in anything calculated

It does not cause conflicts or warnings, and Kinship does not use it. The user can still see it and reopen it.

### GEN-005: Changing a claim checks for conflicts again

The user changes a claim to correct a typing mistake. For a different opinion or source, the user adds a new claim.

### GEN-006: "About" means up to two years earlier or later

This is used to compare dates. The original words stay as they are.

- Given a birth date "about 1901", when "1903" is added, then there is no conflict.

## Requirements: people and families

### GEN-010: A relative is added in one step

From a person, the user can add a parent, child, partner, brother or sister, or a person with another link (an association), either
new or already in the tree. The person and the needed links are created together, or none of them are.

### GEN-011: A brother or sister gets the same parents

The user chooses which parents are shared, so half-siblings are possible. If no parent is known, one parent without a
name is created for both.

### GEN-012: Two birth parents become a union

When the user gives a person a second birth parent, and the two parents have no union, one is created. Its kind is "not known", and it has
no marriage, because nobody entered one. The user can change the kind or delete the union, and the parents stay parents. A union
that the user deleted is not created again for the same two people.

This holds only for what a user enters. An import creates only the unions that are in the file.

- Given Ann with the father Bob, when Alice is added as her birth mother, then Alice and Bob have a union with the kind "not known".
- Given Ann with the father Bob, when Olena is added as her adoptive mother, then no union is created.

### GEN-013: The state of a union is calculated from its events

It is current, separated, divorced, annulled, or ended by death. It is never typed in.

- Given Ann and Antony with a marriage in 2001 and a divorce in 2010, when another marriage in 2015 is added, then the union is current.

### GEN-014: Undated items keep the order that the user chose

This applies to children, unions and events. Items with dates are ordered by date.

### GEN-015: One name is the main name

It is shown in the tree and in lists. The user chooses it. Until then it is the birth name, or the first name that was added.

### GEN-016: A person is living, dead or unknown

Dead means that a death, burial or cremation is known. A person born over 110 years ago without these events is shown as
"probably dead". A person without a birth date is unknown, unless the user says that they are living.

### GEN-017: Deleting a person deletes their links, and nobody else

The application first shows the links that will be lost, then asks. The person is deleted together with their parentages, unions and
associations. All other people stay, also those who then have no links.

- Given the family in ONT-027, when Antony is deleted, then eight people stay, and Ann has one union.

### GEN-018: The form for a new person asks how they are related

The user chooses a person in the tree and the link, such as father, daughter, wife or friend. "No relation" is also possible. When the form is
opened from a person, that person is already chosen. A link that says the sex, such as "father", fills in the sex, and the user can
change it.

- Given Ann, when the user adds her daughter Maya, then Maya is saved as female and as a child of Ann.

### GEN-019: The sex may be left out

It is then shown as unknown. The application never guesses it from a name.

### GEN-024: A partner is suggested as the other parent

When the user adds a child, the form already has the partner of the person as the other parent. The user can choose another person or "not known" before
saving. With several partners, the last one whose union has not ended is suggested.

- Given Ann with the former husband Antony and the husband David, when a child is added to Ann, then David is suggested.
- Given the same family, when the user chooses "not known", then the child is linked only to Ann.

### GEN-025: A person who joins two parts of a tree can stay without a name

When a delete would leave some people with no path to the others, the application says so. It offers to remove only the names and facts of the person.
The person without a name then keeps the links.

To find this out can mean reading much of a very large tree. The application stops after a limit, says that some people may lose their path, and makes
the same offer.

- Given Bob, his son Chen and Chen's daughter Maya, when Chen is deleted in this way, then Bob is still the grandfather of Maya.

### GEN-026: A deleted person can be restored with the same links

There is a list of deleted people, and no time limit. A link comes back when the other person is not deleted. When that person is
restored later, the link comes back then. A link that would now break a rule, such as ONT-022, does not come back, and the application says which one.

- Given Ann and Antony, both deleted, when Ann is restored, then she has no union with him. When Antony is restored too, then the union is back.

## Requirements: names

### GEN-040: The user types a given name and a surname

The application makes the full name from them, with the given name first. The user can correct the full name, and then it stays as the user
wrote it. Every part can be left out, and a person can be saved without any name.

The form does not ask for a patronymic, because it comes from the father. A patronymic from an import is kept.

### GEN-041: The surname at birth and the surname after marriage are different names

The form for a new person asks for the birth name, and says that the surname is the one at birth. A married name is added as another name.

- Given Olena, born Koval and married Bondar, then she has the birth name "Olena Koval" and the married name "Olena Bondar". The birth name is the
  main name until the user chooses the other one.

### GEN-042: One name can have several forms in the same language

Records spell a name in different ways. Where one form is needed, the first one that was added in that language is shown.

- Given the form "Oleh Koval", when "Oleg Koval" is added in the same language, then both are kept, and "Oleh Koval" is shown.

## Requirements: list of people

### GEN-050: The people of a tree are in a list

It is sorted by surname and then by given name, and it is loaded in parts. Each person is shown once, with the main name in the main language of
the tree. People without a surname come last. When two people have equal names, their order stays the same each time.

### GEN-051: The list can be filtered by the start of a name

The filter looks at the given name and the surname in every form of every name. Upper case does not matter. The rules for finding similar names are in [Search](search.md).

- Given Olena, born Koval and married Bondar, when the user types "bon", then she is in the list.

## Requirements: duplicates

### GEN-020: The application suggests duplicates, and the user decides

It compares names in all forms, dates, places and relatives. It never merges by itself. People marked as different are not
suggested again.

### GEN-021: A merge keeps everything

All claims of both people stay, so new conflicts may appear. Both IDs lead to the merged person. Two births become one birth
with the claims of both, and two unions with the same partner become one union.

### GEN-022: A merge that breaks a rule is refused

- Given Bob is a parent of Ann, when the user merges Bob and Ann, then it is refused with the reason.

### GEN-023: Undoing a merge gives each person their own claims back

Claims added after the merge stay with the person whose record was kept, and the user is told about them.

## Requirements: warnings

### GEN-030: These facts give a warning

| Warning | Limit |
| :-- | :-- |
| A child is born after the mother's death | Any time |
| A child is born after the father's death | Over 10 months |
| A birth parent is very young or old at a birth | Under 12. Mother over 55, father over 80 |
| A person is very old | Over 120 years |
| An event is before birth or after death | Any time, but burial, cremation and probate can be after death |
| A person marries very young | Under 14 |
| Two marriages of one person overlap | Any time |

### GEN-031: A vague date gives a warning only when every possible day breaks the limit

- Given a mother who died in 1890 and a child born "between 1889 and 1892", then there is no warning.

### GEN-032: A dismissed warning stays dismissed

It comes back only when one of the facts behind it changes.

## Open questions

None.
