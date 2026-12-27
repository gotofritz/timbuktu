# Command-line tools

Shared, and managed by frip: don't edit this file here.

- Keep commands thin; business logic belongs in CLI-agnostic services.
- stdout for results; stderr for diagnostics and prompts.
- Without a TTY, replace prompts with actionable errors naming the required flags.
- Confirm irreversible changes; provide `--yes` to bypass confirmation.
- Write self-contained help and actionable errors for agents with no prior context. Document side effects and what remains unchanged.
- Standardize flag names and semantics; use `--foo`/`--no-foo` for reversible boolean options.
- Share implementations of common options across commands.
- Global flags must work at any command depth.
