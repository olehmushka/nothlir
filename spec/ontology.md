# Ontology

What exists in the domain, how it is linked, and the rules that hold everywhere. It says nothing about screens,
storage or code. Words in Ukrainian and Hebrew are in the [glossary](glossary.md).

Requirement prefix: `ONT`

## The main idea

We never know the past. We only have **claims** about it. So the model has two layers:

- **Things** have an identity and few facts of their own: a person, a union, an event, a place, a source.
- **Claims** say something about a person, a union or an event: "was born in 1901", "is a child of Bob". A claim links
  to its evidence. Two claims may disagree, and both stay.

```mermaid
flowchart LR
  Claim -- "is about" --> Person & Union & Event
  Claim -- "may point to" --> Person & Place
  Claim -- "supported by" --> Citation
  Citation -- "points into" --> Source
  Source -- "kept in" --> Repository
  Union -- "has two partners" --> Person
  Event -- "may belong to" --> Union
  Place -- "part of" --> Place
```

## Things

| Name | What it is | What makes two of them the same |
| :-- | :-- | :-- |
| Tree | One collection of people and everything about them. People are invited to a tree | Its ID |
| Person | A human who lived or lives. The name may be unknown | The same human. Never the same name or date |
| Union | Two people as a couple, married or not | The same two people |
| Event | Something that happened at some time and place. If it belongs to a union, both partners took part | The same happening |
| Place | A location, such as a village, a parish or a cemetery | The same location, even when its name or country changed |
| Source | Something that gives information: a register, a book, a website, an interview | The same document or conversation |
| Repository | Where a source is kept: an archive, a library, a person's home | The same keeper |
| Citation | The exact part of a source: page, entry, text, and how reliable it is | Its ID |
| Media | A photo, a scan or another file | The same file content |

## Claims

"One value" means that only one can be true, so different values are a conflict. "Many" means that all can be true.

| Name | About | Says | Values |
| :-- | :-- | :-- | :-- |
| Name | Person | What the person was called, and the type: birth, married, religious, nickname, other | Many |
| Sex | Person | Male, female or other | One |
| Parentage | Person | Who a parent is, and the kind of link (ONT-020) | Many, with a limit (ONT-021) |
| Attribute | Person | What was true for a period: residence, occupation, education, religion, nationality, title, military service | Many |
| Association | Person | Another link to a person: friend, neighbour, other | Many |
| Absence | Person | A type of event did not happen, such as "never married" | Many |
| Union kind | Union | Marriage, civil partnership, living together or not known | One |
| Date | Event | When it happened | One |
| Location | Event | The place where it happened | One |
| Participation | Event | Who took part, and the role: main person, witness, godparent, officiant, informant, other | Many |

## Event types

| Group | Types |
| :-- | :-- |
| Life | birth, death, burial, cremation |
| Couple | engagement, banns, marriage, separation, divorce, annulment |
| Religion | baptism, circumcision, bar or bat mitzvah, confirmation, ordination |
| Family | adoption |
| Moving | emigration, immigration, deportation, naturalization |
| Work and study | graduation, enlistment, discharge, retirement |
| Records | census, will, probate |
| Other | any event that the user names |

## Rules for claims

### ONT-001: Conflicting claims coexist

Adding a claim never changes or removes another claim.

- Given a birth date of 1901 from a register, when 1903 is added from a gravestone, then both claims exist, each with its own citation.

### ONT-002: A claim may have no citation

The user can save a claim without evidence. It is always possible to see that the evidence is missing.

### ONT-003: Only values that can't both be true are a conflict

Two dates agree when they share at least one day. Two locations agree when one is inside the other.

- Given a birth date "1901", when "12 March 1901" is added, then there is no conflict.
- Given a birth date "1901", when "1903" is added, then there is a conflict.

### ONT-004: The user resolves a conflict, and can change it later

The user accepts one claim and may write why. The claims that disagree with it become rejected, but stay visible. New evidence that
disagrees opens the conflict again.

### ONT-005: An open conflict still shows one value

An accepted claim stays shown when new evidence disagrees with it. If no claim is accepted, the one with the most reliable
citation is shown, or the one recorded first when they are equal. The value is marked as disputed.

### ONT-006: Unlikely facts are warnings

Records contain mistakes, so the user can save any fact except those that ONT-022, ONT-030 and ONT-031 forbid.

- Given a mother who died in 1890, when her child's birth is set to 1895, then it is saved with a warning.

## Rules for people and families

### ONT-020: Each child is linked to each parent separately

A parentage has one kind: birth, genetic, adoptive, foster, step, guardian or other. "Birth" means what the records
say. "Genetic" means it was proved, for example by DNA. Siblings, half-siblings and families are found from
these links and are never stored.

- Given Ann with only one known parent, then nothing about the other parent needs to be entered.

### ONT-021: A third birth parent is a conflict

A person may have two birth parents and two genetic parents. One more of the same kind is a conflict to resolve. Two birth mothers,
or two birth fathers, are a conflict too. All of them are kept until the user decides, and the conflict is clearly marked on
the card of the person and on their page.

Until the application can resolve conflicts (M02), it refuses such a parent and gives the reason. It also refuses a change of sex that would
give a child two birth mothers or two birth fathers.

- Given Ann with the birth mother Alice, when Olena is added as another birth mother, then both are kept and Ann is marked as having a conflict.
- Given Ann with the birth mother Alice, when Olena is added as an adoptive mother, then there is no conflict.

### ONT-022: Nobody is their own ancestor

Parentages that are not rejected must not make a circle through birth or genetic links.

- Given Bob is a parent of Ann, when Ann is added as a birth parent of Bob, then it is refused.

### ONT-023: Two people have one union

Its events tell the story, so the same couple may marry, divorce and marry again in one union. Another partner means another
union. A person may have any number of unions, also at the same time. The partners may have any sex.

When the user adds a union that exists, it is refused and the existing one is shown. When an import brings the same couple twice,
the import is not refused: the two become one union with the events of both.

### ONT-024: An unknown partner is a person without a name

A union always has two partners, so a marriage to an unknown spouse can be recorded.

### ONT-025: A person has one birth and one death

Different accounts of the birth are claims about the same event. Other event types may repeat, such as a second burial.

### ONT-026: Merging duplicates can be undone

When two person records are the same human, they become one and keep all claims from both. The merge can be undone.

### ONT-027: Two families may be joined more than once

The same people may be related in several ways. Every way is found, and nobody is copied.

Alice and Bob have Chen and Ann. Kevin and Elizabeth have Antony and Nicole. Chen marries Nicole. Ann marries Antony, they
divorce, and Ann marries David.

- Then there are five unions and eight parentages for nine people, and Ann has two unions.
- Then Nicole is both the wife of Ann's brother and the sister of Ann's former husband.
- Then Antony is still linked to Ann's family through Nicole and Chen.
- Then a child of Chen and Nicole and a child of Ann and Antony share all four grandparents.

### ONT-030: Everything linked is in one tree

A person, claim or source never points to something in another tree.

### ONT-031: Nobody is their own partner or parent

This holds for every kind of union and parentage.

## Rules for names, dates and places

### ONT-040: A name can be written in several languages

One name has one or more forms. Each form has a language, a script, the full text and optional parts: given name,
patronymic, surname, prefix, suffix. One form is marked as the original. Several forms can be shown together.
When a language has no form, the original is shown.

- Given the name "Олена Коваль", when the form "Olena Koval" is added, then it is still one name with two forms.

### ONT-041: A surname is not calculated from relatives

Surnames change with sex, marriage and language. The application may suggest one, but the user decides.

### ONT-042: A date keeps what the record says

A date may be exact, only a month or a year, about, before, after, between, or a period. It keeps the original words
and its calendar: Gregorian, Julian, Hebrew or French Republican. Another calendar may be shown next to it, but never
replaces it. Dates of every form, also before year 1 (BCE), can be sorted and compared.

- Given the Julian date 1 March 1900, then it is stored as Julian, and agrees with the Gregorian date 14 March 1900.

### ONT-043: A Hebrew day covers parts of two civil days

It starts at sunset. When the time of day is unknown, a Hebrew date agrees with both civil days.

### ONT-044: A place keeps its history

Names and "part of" links have a language or a period. An event shows the place name used at that time, and today's name.

- Given a city called Lemberg until 1918 and Lviv today, when a birth there in 1900 is shown, then both names can be seen.

### ONT-045: Data can be in any language

The languages of the interface do not limit names, places, or text copied from sources.

### ONT-046: Media can be only a link to a file

The first version imports links to photos and scans, and keeps them for export. Uploading files comes later.

## Room for organizations

Military units and other organizations come later, as new things. People will join them through a new kind of claim with a role and a
period. Until then, military service is an attribute with text. Nothing above should need to change.
