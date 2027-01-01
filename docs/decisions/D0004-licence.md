---
id: D0004
title: AGPL-3.0-or-later as the licence
status: accepted
---

## Context

The project is open source. The web version comes first, so most people will use Nothlir over a network. The
desktop client uses Qt, and some Qt modules are GPL only for open source projects.

## Decision

All code and documents in this repository are under `AGPL-3.0-or-later`. A dependency must have a licence
that fits it. MIT, BSD, Apache-2.0, MPL-2.0, LGPL-3.0 and GPL-3.0 fit. A licence that is GPL-2.0 only does not fit.
A font under OFL-1.1 fits too, because a font file is a separate work.

## Alternatives

- **GPL-3.0-or-later.** A company could run a changed version as a website and not share its code.
- **Apache-2.0.** Anyone could use the code in a closed product, and we would have to avoid the GPL-only Qt modules.

## Consequences

- Anyone who runs a changed version for users over a network must offer them its source code.
- Some companies do not use AGPL software.
- App stores may have terms that conflict with this licence. Check this before the first mobile release.
- Once other people contribute code, a licence change needs their agreement too.
