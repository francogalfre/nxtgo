@../.agents/AGENTS.md

# Claude Code notes

- Rules in `.claude/rules/` and skills in `.claude/skills/` are symlinks into `.agents/`. Edit the files in `.agents/`, never the symlinks.
- Read `apps/cli/documentation/context.md`, `product.md`, `requirements.md`, `testing.md`, `distribution.md` and `roadmap.md` on demand. They are not imported here to keep context small.
- Subagents get a self-contained brief: owned paths, the docs to read first, done criteria, and the instruction to run `make -C apps/cli check` before reporting.

@../apps/cli/documentation/code.md
@../apps/cli/documentation/engineering.md
@../apps/cli/documentation/workflow.md
