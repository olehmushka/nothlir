# Kinship

This context answers two questions: how are two people related, and what does the tree around a person look like? It
calculates everything from parentages and unions, and stores no facts of its own.

Requirement prefix: `KIN`

## Ontology concepts used

Person, Parentage and Union, from the [ontology](../ontology.md). The family in ONT-027 is the main test case.

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Path | Value object | The steps from one person to another: up to a parent, down to a child, or across a union |
| Relation | Value object | One path with its type and a name in the user's language |
| Generation | Value object | A number relative to the centre person: parents are -1, children are +1 |
| Tree view | Value object | People, links and generations around a centre person, ready to be drawn |

Relations have three types:

- **Blood:** the path uses only birth or genetic parentages.
- **Legal or social:** the path uses at least one other parentage, such as adoptive or step, and no union.
- **By marriage:** the path crosses at least one union.

## Questions it answers

| Question | Answer |
| :-- | :-- |
| How are these two people related? | All relations between them, or "no relation found" |
| Show the ancestors of a person | Tree view |
| Show the descendants of a person | Tree view |
| Show the family of a person | Tree view with ancestors, descendants, brothers, sisters and partners |

## Links to other contexts

It asks Genealogy for people and links, and asks Trees for access. It listens to the events of Genealogy.

## Requirements: relations

### KIN-001: Every different relation between two people is found

Two paths are different when they go through different parents or unions. The closest is shown first. Among equally close
ones, blood comes first, and current unions come before ended ones.

- Given the family in ONT-027, when Ann and Nicole are compared, then two relations are shown: "brother's wife", and "former husband's sister".

### KIN-002: Double relations are named

- Given Chen and Nicole have Maya, and Ann and Antony have Leo, when Maya and Leo are compared, then they are "double first cousins".

### KIN-003: An ended union still counts, and is marked as former

- Given the family in ONT-027, when Ann and Antony are compared, then he is her former husband, and also her brother's wife's brother.

### KIN-004: Half relations are different from full relations

- Given two people who share one birth parent and have different second birth parents, then they are half-siblings.
- Given two people who share one birth parent, when a second parent is unknown, then they are siblings, marked "full or half is unknown".

### KIN-005: The name of a relation comes from the language of the user

Languages split relations differently. In Ukrainian, a wife's brother is "шурин" and a husband's brother is "дівер".
Each language has its own rules from the path to a name. When it has no name for a path, the steps are described, such as "wife of the brother of the husband".

### KIN-006: An unknown sex does not stop the answer

A neutral name is used, such as "parent" or "child of a brother or sister".

### KIN-007: A relation based on a disputed claim is marked as disputed

Kinship uses the claims that Genealogy shows. The user can open the disputed claim from the answer.

### KIN-008: The search for relations has limits

It looks up to 20 generations back and crosses at most two unions. When nothing is found, the answer says what the limits were.

## Requirements: tree views

### KIN-020: A person is drawn once in a view

When families are joined more than once, or relatives marry each other, more lines go to the same person. The person is not
copied.

- Given the family in ONT-027, when the user opens every branch from Ann, then nine people are drawn, each one once. Nicole has lines to
  Chen and to her parents.

### KIN-021: A view starts with four generations

The user can open more generations, branch by branch. A person with hidden relatives has a mark that shows it.

### KIN-022: All partners and all children are shown

Children are grouped by their parents. Ended unions look different from current ones.

- Given Ann with the former husband Antony and the husband David, then both are shown next to her, each with their own children.

### KIN-023: The kind of parentage is visible

An adoptive, foster, step or guardian link looks different from a birth link. A child with birth and adoptive parents
shows both, and the user can hide one of them.

### KIN-024: A person can be shown in two languages

The user can choose a second language. Then each person shows the name in both, when both exist.

### KIN-025: The view follows the direction of the language

In Hebrew and Arabic, the order of people goes from right to left.

### KIN-026: The tree view is the main page of a tree

Opening a tree shows the tree view around the person who is shown first. Until the user chooses this person, it is the first one that was added. The list of
people is a second page. An empty tree offers to add the first person.

### KIN-027: The chosen person is shown next to the tree

A click on a person in the tree shows their names, relatives and events in a panel, and the tree stays visible. On a phone, the panel
covers the lower part of the screen. From the panel the user can show the tree around this person.

### KIN-028: Relatives are added from the tree

The chosen person has buttons in the tree to add a parent, a partner or a child. The form opens in the panel with this link already chosen, and the
new person appears in the tree after saving.

### KIN-029: A birth parent is always above the child

People of one generation are in one row, and the rows are numbered as generations. A birth or genetic parent is always in a higher row than the
child. Partners are in one row when this is possible. Other kinds of parentage do not decide the row.

- Given Alice with the sons Bob and Chen, and Chen's daughter Nina, when Bob and Nina are a couple, then they are in one row, with Chen in the
  row above and Alice above Chen.
