> Not accepted yet. This was plan 21, from before OpenSpec.

## Why

Talks, interviews and meetings are knowledge too, and `tbuk` cannot read a recording.

## What Changes

- `tbuk ingest interview.mp4` and `tbuk ingest standup.m4a` transcribe the speech, turn it into
  Markdown with headings and times, and index that. No other command or flag is needed.
- The engine is a setting, like the language model: Apple's on macOS, whisper.cpp elsewhere, or
  any server that speaks OpenAI's API.
- The recording is never copied. The transcript is.
- `tbuk doctor` says what the chosen engine still needs.
- `ffmpeg` and an engine are programs beside `tbuk`, never linked into it.

Not included: YouTube and other addresses, telling speakers apart, translation, and splitting a long
recording for a hosted service's size limit.

## Capabilities

### New Capabilities

- `transcription`: how a recording becomes text, and what is kept.

### Modified Capabilities

- `health-check`: what the engine needs.
