# Spec

What Nothlir must do, and what its words mean. Sync and Organizations, the two later contexts, are not written yet.

## Layout

| Path | What it holds |
| :-- | :-- |
| `ontology.md` | The concepts of the domain, the links between them, and rules that hold everywhere |
| `glossary.md` | Each term in English, Ukrainian and Hebrew. The definitions are in the ontology |
| `context-map.md` | The bounded contexts and how they depend on each other |
| `contexts/<name>.md` | One bounded context: its model, requirements and events |

The **ontology** describes the real world: what a thing is and how it may relate to other things. A **bounded
context** describes the part of it that one area of the software handles, as entities, value objects,
aggregates, commands and events. A context must name the ontology concepts it uses, and may not give them a
new meaning.

Start a context from [the template](../docs/templates/context.md). Split its file into a folder when it
becomes hard to read.

## Requirements

A requirement is a level 3 heading with an ID, followed by one rule and its examples:

```markdown
### ABC-001: A library card expires after one year

A card is valid for one year from the day it was issued. An expired card cannot borrow books.

- Given a card issued on 1 March 2025, when its owner borrows a book on 2 March 2026, then the loan is refused.
```

- The prefix is 2 to 6 capital letters and belongs to one file. The number has 3 digits.
- One requirement holds one rule that can be tested. Use "must" only for rules.
- Never reuse or renumber an ID. To retire one, keep its heading and end it with `(retired)`.
- Rules in the ontology have IDs in the same form.
- Put open questions under "Open questions" in the same file. No task may depend on an open question.
