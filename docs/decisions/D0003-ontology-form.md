---
id: D0003
title: The ontology is a written model, with RDF export only if needed
status: proposed
---

## Context

We need one precise meaning for each concept. It can be a written model, or a formal standard such as OWL and RDF.

## Decision

The ontology is Markdown in `spec/ontology.md`. Each concept has a stable name and each rule has an ID. If someone
needs to share data as RDF, we add an export that maps these names.

## Alternatives

- **OWL and RDF as the core.** They are a standard, and tools can find new facts by themselves. But they are harder to
  learn, a poor fit for conflicting claims and vague dates, and a heavy base for millions of people.
- **The GEDCOM model as the core.** Import and export would be simple. But it links children to a family record, not to each
  parent, and has no way to resolve a conflict. GEDCOM stays an import and export format.
- **Reuse the go-oikumenea model.** Its separate parent links, kinds of parentage and names in several languages
  informed this one. Its code is not reused, because it keeps one value per fact and is built around organizations and permissions.

## Consequences

- Only our tests enforce the rules.
- Renaming a concept later means changing the spec, the code and any export.
