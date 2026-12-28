## 1. Engines

- [ ] 1.1 `internal/transcribe`: `Transcriber`, `Transcript`, `Segment`, the factory
- [ ] 1.2 Audio through `ffmpeg`, tested with a fake one on `PATH`
- [ ] 1.3 `whispercpp`, then `openai`, each with a fake
- [ ] 1.4 `transcribe` in the config, its checks and its default for each system

## 2. Ingestion

- [ ] 2.1 Audio and video types, `PathExtractor`, and a size limit for each extractor
- [ ] 2.2 Write the transcript, the Markdown and the times; read them again instead of transcribing
- [ ] 2.3 The `transcript` template, `--no-structure`, and the plain rendering without a model
- [ ] 2.4 Progress line, metadata, and the section in `tbuk doctor`

## 3. Apple

- [ ] 3.1 `tools/tbuk-speech`, a Swift package, with its own macOS job and release file
- [ ] 3.2 The `apple` engine, and its error on other systems

## 4. Documents

- [ ] 4.1 User guide, and `internal/transcribe` in `AGENTS.md`
