# Places

This context keeps locations, what they were called, and what they were part of at different times. It does not know what
happened there. Genealogy knows that.

Requirement prefix: `PLC`

## Ontology concepts used

Place, from the [ontology](../ontology.md#things), with ONT-044.

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Place | Aggregate | A location with a type, names, "part of" links and maybe coordinates. Known by ID |
| Place name | Value object | The text, its language, and maybe the period when it was used |
| Part of | Value object | A link to a larger place, and maybe the period when it was true |

The types are country, region, district, city, town, village, parish, address, cemetery, building and other.

## Commands and events

| Command | Event on success |
| :-- | :-- |
| Add, change or delete a place | PlaceAdded, PlaceChanged, PlaceDeleted |
| Add, change or delete a "part of" link | PlaceMoved |
| Merge two places, or undo it | PlacesMerged, PlaceMergeUndone |

## Links to other contexts

It uses Trees, and offers places to Genealogy, Search and Exchange.

## Requirements

### PLC-001: The full name of a place depends on the date

It is the name of the place and of the larger places around it, as they were on the date of the event. Without a date, today's names are used.

- Given Lviv, part of Austria-Hungary until 1918 and of Ukraine today, when an event from 1900 is shown, then the full name is "Lemberg, Austria-Hungary", with "Lviv, Ukraine" next to it.

### PLC-002: A name is chosen by language

When several names fit the date, the one in the user's language is shown. If there is none, the first name that was added is shown.

### PLC-003: A place can be part of several larger places

A village can be in a district and in a parish at the same time. The user marks one of them as the main one for the full name.

### PLC-004: A place is never inside itself

Links that are true at the same time must not make a circle.

- Given a village that is part of a district, when the district is made part of that village for the same period, then it is refused.

### PLC-005: "Inside" is checked for the date of the event

When the date is unknown, one place is inside another if that was true at any time.

### PLC-006: Places with the same name can be different

The application suggests possible duplicates, but the user decides.

- Given two villages called Ivanivka in different regions, then both can be added.

### PLC-007: Merging two places keeps all names and links

Both IDs lead to the merged place. The merge can be undone.

### PLC-008: A place needs only a name

The first version has no ready list of the world's places. Places come from the user and from imports.
