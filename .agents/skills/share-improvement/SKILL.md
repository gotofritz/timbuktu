---
name: share-improvement
description: >
  Share what was learned in this repository with every repository frip manages.
  Use for /share-improvement, "every repository should get this", "share this
  rule", or once the user agrees to your proposal to change a shared file.
---

Turn a lesson from this session into a change to a shared file, in a pull
request here. After the merge, the user copies it to their other repositories.

## How files are shared

The user has many repositories, and some files are the same in all of them:
rules and skills for coding agents, make targets, linter settings, CI workflows.
`frip` (short for fripouille) is the command-line tool that copies those files
around. The user runs it on their own computer. You don't need it, and it is
probably not installed where you are.

`.fripouille.yml`, in the top folder, says which files here are shared. Each
line under `synced` is one of them, or a file with its helpers:

```yaml
components:
  .: {tags: [htmx]}        # the frameworks used here
synced:
  .:
    agents/python: {version: 1, path: .agents/rules/python.md}
    make/python: {version: 2, path: mk/python.mk}
```

`agents/python` is the name frip knows the file by. Its commands take it as two
words: `frip adopt agents python`. The `.` above it is the top folder. For a line
under another folder, such as `server`, the user runs the commands in that folder.

A change travels in three steps:

1. You edit the shared file in this repository, and the user merges that.
2. `frip adopt`, run here, makes this copy the new version for everyone.
3. `frip update` opens a pull request with it in each repository that has the
   file, or should have it.

If there is no `.fripouille.yml`, this repository shares nothing: say so, and
stop.

## Before you start

If the user asked for this, they agreed to the change to the shared file, also
where the file says not to edit it here. If it is your own idea, propose it in one
sentence and wait.

## 1. Find the lesson

Take it from the conversation and the diff. Don't ask the user to explain it
again. Ask only when there are several and you can't tell which one they mean.

## 2. Choose the file

| The lesson is about | File | frip's name for it |
|---|---|---|
| a language or framework | `.agents/rules/<name>.md` | `agents/<name>` |
| how agents work in any repository | `.agents/rules/common.md` | `agents/common` |
| a shared skill, or its hook | `.agents/skills/<name>/SKILL.md`, `.claude/hooks/` | `agents/<name>` |
| a make target | `mk/<name>.mk` | `make/<name>` |
| a linter, CI or anything else shared | the `path` under `synced` | the name on that line |

Use the narrowest file that fits: a lesson about HTMX goes in `htmx.md`, not in
the rule for the language.

**The file may exist elsewhere and not here yet.** That is so when this
repository has the language, or the framework under `tags`, but `synced` has no
line for it: above, `htmx` is a tag and there is no `agents/htmx`. Don't write the
file or copy it from elsewhere, because `frip adopt` would refuse it. Ask the user
to run this here and merge the pull request it opens:

```bash
frip update agents <name> --pr
```

Show them the text you would add, so that the lesson is not lost. The pull request
in progress does not wait for this, and its description says nothing about it yet.
Once frip's is merged, go on with step 3, from the default branch as it is then.
Add the line `@.agents/rules/<name>.md` to `AGENTS.md` if it is not there.

If frip says there is no such name, or the subject is neither a language, a tag
nor in the table, **no shared file fits**. Put the lesson in this repository's
`AGENTS.md`, and tell the user that frip has no shared file for it yet.

## 3. Write it

- Read the whole file first. Change a line that is nearly right, rather than add
  another.
- Say what to do, and why if that is not obvious. One or two lines in a rule.
- Make it true in every repository that has the file. Name no repository, and
  none of its files, classes or functions.
- What is true only here goes in this repository's `AGENTS.md`.

> In this repository: `test_day_log` fails after midnight, because `session.py`
> calls `datetime.now()`.
>
> Shared: Tests never read the real clock: pass the time in.

## 4. Put it in a pull request

Use the one in progress, if the lesson comes from it and it is still open.
Otherwise open one of its own. Commit and push the change, and add to the
description:

````text
## After the merge

This changes a file shared with my other repositories: `<file>`. <The lesson in one sentence>.

1. Here: `git switch <default branch> && git pull && frip adopt <name, as two words> --pr`, which makes it the version for all of them. If it says to update first, run `frip update <name, as two words> --pr`, merge that, and try again
2. When that is merged, in the folder with all the repositories: `frip update --pr`, which opens a pull request in each one that has the file
````

## 5. Tell the user

Give them the new text, the pull request and the two commands, with the names
filled in.

Don't run `frip adopt` or `frip update` yourself: they affect every repository.
