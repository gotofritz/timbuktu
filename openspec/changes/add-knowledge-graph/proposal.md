> Not accepted yet. This was plan 33, from before OpenSpec (#153, #154, #155). It needs `add-topics`.

## Why

Search finds passages that resemble a question. It cannot find what a passage names, or how two things
in different documents are related: who operates a turbine that another document places at a site.

## What Changes

- `ontology.yaml`, which the user writes, names the kinds of things and relations that matter.
- `tbuk graph build` finds where those names appear in the chunks, with no model. With `--llm` it also
  asks a model for the relations, and keeps only those the file allows.
- `tbuk entity` shows a thing, its relations and the passages that say so, and `tbuk digest --entity`
  writes an overview of it.
- `tbuk graph suggest` prints names the documents use often and the file lacks. It writes nothing.
- `--expand-entities` adds the passages behind related things to a search. It is off, and stays only
  if it is measured to help.
- A knowledge base without the file works as before.

Not included: a graph database, rules that infer relations, relations in the prompt itself, and
chunks cut by entity.

## Capabilities

### New Capabilities

- `knowledge-graph`: the vocabulary, building the graph, and browsing it.
- `entity-expansion`: using the graph in a search.

### Modified Capabilities

- `digest`: an overview of an entity.
