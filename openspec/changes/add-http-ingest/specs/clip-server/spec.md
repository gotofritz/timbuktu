## Purpose

Takes text from a browser on the same machine into the knowledge base.

## ADDED Requirements

### Requirement: This machine only
`tbuk serve` SHALL listen on a loopback address, and on another only with `--bind-non-loopback`, after saying what that means.

#### Scenario: Default
- **WHEN** `tbuk serve` starts
- **THEN** only programs on this machine can reach it

#### Scenario: Other address
- **WHEN** the config has another address and the flag is not given
- **THEN** it does not start

### Requirement: Who may send
Every request SHALL carry the token in `X-Tbuk-Token`. A request from a browser SHALL come from an origin on the list, compared exactly. The token SHALL NOT be printed in a log or an error.

#### Scenario: No token
- **WHEN** a request has no token or a wrong one
- **THEN** it is refused, and nothing is stored

#### Scenario: Other origin
- **WHEN** a web page that is not on the list sends a request
- **THEN** it is refused, and the server prints the origin to add

#### Scenario: Any origin
- **WHEN** the list has `*`
- **THEN** the config is refused

#### Scenario: Empty token
- **WHEN** the config has no token
- **THEN** the server does not start

### Requirement: Clips
`POST /v1/clips` SHALL store the clip and answer with the number of a job. The clip SHALL be kept from then on, even if the server stops.

#### Scenario: Accepted
- **WHEN** a clip with text is sent
- **THEN** the answer comes before it is ingested, with the job's number

#### Scenario: Server stopped
- **WHEN** the server is killed before the clip is ingested
- **THEN** the next start ingests it

#### Scenario: Same clip
- **WHEN** the same text is sent again with the same transforms
- **THEN** there is still one document

#### Scenario: Found
- **WHEN** the job is done
- **THEN** a search finds the text, and the document has the page's address and title

#### Scenario: HTML
- **WHEN** the clip has HTML with a script
- **THEN** the script is not in the text

#### Scenario: Too large
- **WHEN** the body is over the limit
- **THEN** it is refused

### Requirement: Jobs
`GET /v1/jobs/{id}` SHALL say whether the clip waits, is being ingested, is done or has failed, and why.

#### Scenario: Failed
- **WHEN** the embedding server is down
- **THEN** the job has failed, with a kind of error a program can test

### Requirement: Nothing opened by request
The server SHALL NOT open a file or an address because a request names it.

#### Scenario: A path
- **WHEN** a request has a path or a `file://` address
- **THEN** it is only text, and nothing is read

### Requirement: Health
`GET /v1/health` and `GET /v1/transforms` SHALL say that the server works, and which transforms there are with their variables.

#### Scenario: Transforms
- **WHEN** an extension asks
- **THEN** it gets each name and its variables
