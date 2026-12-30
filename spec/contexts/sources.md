# Sources

This context keeps where our information comes from: archives, documents, the exact entry in a document, and links to scans. It
does not know which claims use a citation. Genealogy knows that.

Requirement prefix: `SRC`

## Ontology concepts used

Repository, Source, Citation and Media, from the [ontology](../ontology.md#things).

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Repository | Aggregate | Who keeps sources: name, type, address, website. Known by ID |
| Source | Aggregate | Title, type, author, period and place it covers, and where it is kept. Known by ID |
| Citation | Aggregate | One exact part of one source, with its text and reliability. Known by ID |
| Media | Aggregate | A link to a file, with a title and type. Known by ID |
| Archive reference | Value object | The repository and its own code for the source, such as fond, inventory and file |
| Reliability | Value object | One of the four levels in SRC-004 |

## Commands and events

| Command | Event on success |
| :-- | :-- |
| Add, change or delete a repository, source or citation | RepositoryAdded, SourceChanged, CitationDeleted and so on |
| Change the reliability of a citation | CitationReliabilityChanged |
| Merge two sources, or undo it | SourcesMerged, SourceMergeUndone |
| Add, change or delete a media link | MediaAdded, MediaChanged, MediaDeleted |

## Links to other contexts

It uses Trees, and offers citations to Genealogy, and all its data to Search and Exchange.

## Requirements

### SRC-001: One citation can support many claims

- Given one baptism entry, then the same citation supports the child's birth date, both parents and the godparents.

### SRC-002: A source can be saved with only a title

Everything else can be added later. The same source may be kept in several repositories, each with its own archive reference.

### SRC-003: A citation keeps the original text and a translation apart

The text is copied as it is in the source, with its language. Translations are added next to it, each with its language.

### SRC-004: A citation has one of four levels of reliability

| Level | Meaning |
| :-- | :-- |
| Direct | Written at the time by someone who knew, such as a birth register |
| Later | An official record made some time after the event |
| Doubtful | May contain mistakes, such as a census age or a family story |
| Unreliable | A guess, or a tree without sources |

The user chooses the level. Without a choice it is "not set", and counts as lower than Doubtful and higher than Unreliable.

### SRC-005: Merging two sources keeps all citations

The citations of both sources stay, and point to the merged source. The merge can be undone.

### SRC-006: A media link that does not work is kept

The application shows that the file can't be opened. It never removes the link by itself.
