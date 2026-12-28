## Purpose

Turns speech in audio and video files into text that can be searched.

## ADDED Requirements

### Requirement: Recordings
`tbuk ingest` SHALL transcribe audio and video files by their extension and index the text, alone or in a folder.

#### Scenario: Video
- **WHEN** an `.mp4` is ingested
- **THEN** its speech is indexed

#### Scenario: Audio
- **WHEN** an `.m4a` is ingested
- **THEN** its speech is indexed

#### Scenario: No sound
- **WHEN** the file has no audio track
- **THEN** it fails with an error that says so, and no document is made

#### Scenario: Large recording
- **WHEN** the file is over the limit for text files but under `transcribe.max_file_size`
- **THEN** it is ingested

#### Scenario: Long recording
- **WHEN** transcription starts
- **THEN** a line says how many minutes of audio there are

### Requirement: Engines
The engine SHALL be `transcribe.provider`: `apple`, `whispercpp` or `openai`. A new config SHALL name `apple` on macOS and `whispercpp` elsewhere.

#### Scenario: Not set up
- **WHEN** the config has no `transcribe`
- **THEN** a recording fails, and the error names the setting

#### Scenario: Program missing
- **WHEN** the engine or `ffmpeg` is not installed
- **THEN** the error names it and says where to get it

#### Scenario: Apple elsewhere
- **WHEN** the config names `apple` on Linux
- **THEN** the error names `whispercpp` instead

#### Scenario: Hosted limit
- **WHEN** the audio is over the size a hosted service takes
- **THEN** it fails with the size and the limit

#### Scenario: Interrupted
- **WHEN** the user presses Ctrl-C
- **THEN** the engine is stopped, and no temporary file is left

### Requirement: Structure
The transcript SHALL be turned into Markdown with a title, a summary and headings with times, by the language model. It SHALL be indexed as paragraphs with times when `--no-structure` is given, `transcribe.structure` is off, or no model answers.

#### Scenario: With a model
- **WHEN** a recording is ingested
- **THEN** the text has headings with times

#### Scenario: Without
- **WHEN** it runs with `--no-structure`
- **THEN** the text is the transcript with times, and no model is asked

#### Scenario: Model down
- **WHEN** the language model does not answer
- **THEN** the plain transcript is indexed

### Requirement: What is kept
The store SHALL hold the transcript as heard, the Markdown and the times of each part, named by the SHA-256 of the recording. It SHALL NOT hold a copy of the recording.

#### Scenario: No copy
- **WHEN** a recording is ingested
- **THEN** no copy of it is under the data folder

#### Scenario: Once only
- **WHEN** the Markdown is made again, and the transcript is there
- **THEN** the engine does not run

#### Scenario: No raw copy
- **WHEN** it runs with `--no-raw`
- **THEN** the transcript as heard is not kept, and the text is still indexed

#### Scenario: Unchanged
- **WHEN** the recording is ingested again as it was
- **THEN** it is skipped
