# Search

This context finds people, places and sources in one tree. It keeps an index, which is made from the data of the other contexts
and can be rebuilt (MAP-005).

Requirement prefix: `SEA`

## Ontology concepts used

Person, Name, Event, Place and Source, from the [ontology](../ontology.md).

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Query | Value object | The text and the filters |
| Filter | Value object | A period, an event type, a place, or a relative's name |
| Result | Value object | One person, place or source, and why it was found |

## Links to other contexts

It listens to the events of Genealogy, Sources and Places, and asks Trees for access. Genealogy uses its own rules to suggest
duplicates (GEN-020), not this context.

## Requirements

### SEA-001: All names of a person are searched

This covers every name and every form of it: birth, married, nickname, in any language.

- Given Olena, born Koval and married Bondar, when the user searches "Koval", then she is found.

### SEA-002: A name is found from another alphabet

- Given a person with only the form "Коваль", when the user searches "Koval", then the person is found.

### SEA-003: Small differences in spelling do not matter

Upper case, accents, apostrophes and one wrong letter do not stop a match. Exact matches come first.

### SEA-004: The male and female forms of a surname match

- Given Ivan Kovalskyi and Mariia Kovalska, when the user searches either surname, then both are found.

### SEA-005: A result says why it was found

- Given Olena Bondar, found by "Koval", then the result shows "birth name: Koval".

### SEA-006: Filters can be combined

The user can filter people by period, event type, place and the name of a parent or partner.

- Given many people called Ivan Koval, when the user filters by "born 1880 to 1890" and "mother Mariia", then only those people are shown.

### SEA-007: A place filter includes smaller places and old names

- Given a birth in a village near Lviv, when the user filters by the region of Lviv, then the person is found.

### SEA-008: A vague date matches when it may fit

- Given a birth "about 1901", when the user filters by "1902 to 1910", then the person is found.

### SEA-009: Results are fast and fresh

In a tree with one million people, the first results appear in under one second. A change can be found within five
seconds.
