> Not accepted yet. This was plan 14, from before OpenSpec (#177).

## Why

The user wants to select text on a web page and have it in the knowledge base, translated or
summarised on the way if they like. A browser extension needs something on the machine to send it to.

## What Changes

- `tbuk serve` listens on this machine only and takes clips, with a token and a list of allowed
  origins.
- A clip is on disk before it is acknowledged, and is ingested in the background.
- Transforms change a text before it is indexed: `translate`, `summarise` and `strip-code` to begin
  with, and any the user writes as a template.
- `tbuk ingest --transform` does the same for files, with no server.
- The server never reads a file or fetches an address that a request names.

Not included: searching or asking over HTTP, a web page, and use by more than one person or machine.
The extension, `tbuk-clipper`, has a repository and a plan of its own.

## Capabilities

### New Capabilities

- `clip-server`: what `tbuk serve` accepts, and from whom.
- `transforms`: changing a text before it is indexed.

### Modified Capabilities
