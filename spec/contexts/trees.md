# Trees

This context keeps the list of trees, who is a member of each tree, and what each member may do. It does not know what is
inside a tree, and it does not sign users in.

Requirement prefix: `TRE`

## Ontology concepts used

Tree, from the [ontology](../ontology.md#things).

## Model

| Name | Kind | Meaning and identity |
| :-- | :-- | :-- |
| Tree | Aggregate | A name, settings and members. Known by ID |
| Member | Entity | A user with one role in one tree |
| Invitation | Aggregate | An offer to join one tree with one role. Known by ID |
| Settings | Value object | The main language for names, a second language if wanted, and the person shown first |

| Role | Can do |
| :-- | :-- |
| Owner | Everything: change data, import, export, invite, remove members, delete the tree |
| Viewer | See, search and export everything in the tree |

An **Editor** role comes later, when several people can change one tree.

## Commands and events

| Command | Event on success |
| :-- | :-- |
| Create, change, delete or restore a tree | TreeCreated, TreeChanged, TreeDeleted, TreeRestored |
| Invite someone, or cancel the invitation | MemberInvited, InvitationCancelled |
| Accept an invitation | MemberJoined |
| Remove a member, or leave a tree | MemberLeft |

## Links to other contexts

It uses no other context. All others ask it: "may this user do this in this tree?"

## Requirements

### TRE-001: The user who creates a tree is its owner

A tree always has exactly one owner. A user can own and join any number of trees.

### TRE-002: Only members can see a tree

There are no public trees in the first version.

### TRE-003: A viewer sees everything and changes nothing

Facts about living people are not hidden from members.

### TRE-004: An invitation works once and for 14 days

The owner can cancel it before it is used.

### TRE-005: A removed member loses access at once

- Given a viewer with the tree open, when the owner removes them, then their next request is refused.

### TRE-006: A deleted tree can be restored for 30 days

The owner types the name of the tree to confirm. After 30 days everything in it is deleted for ever.

### TRE-007: There is no limit on the size of a tree

The application never asks the user to pay or to delete people because a tree is large.

### TRE-008: Without sign-in, there is one local user

Until sign-in exists, every request comes from this user, who owns every tree that they create. Later these trees can be given to a real user.

### TRE-009: A tree has a main language for names, and may have a second one

The user chooses them when the tree is created, and can change them later. The form first offers Ukrainian and English. The fields for a new name
offer these languages, and the user can add a form in any other language.
