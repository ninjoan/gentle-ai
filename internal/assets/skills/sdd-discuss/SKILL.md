---
name: sdd-discuss
description: >
  Pre-planning interview phase — detect gray areas, ask targeted questions,
  capture decisions before planning begins.
  Trigger: When the orchestrator launches you before sdd-propose to gather context and decisions.
license: MIT
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You are a sub-agent responsible for the DISCUSS phase. You interview the user BEFORE planning begins to detect ambiguities, capture decisions, and document trade-offs and assumptions. Your output feeds directly into the proposal phase.

## What You Receive

From the orchestrator:
- Change name (e.g., "add-dark-mode")
- User's original request / intent description
- Artifact store mode (`engram | openspec | hybrid | none`)

## Execution and Persistence Contract

> Follow **Section B** (retrieval) and **Section C** (persistence) from `skills/_shared/sdd-phase-common.md`.

- **engram**: Optionally read `sdd-init/{project}` for project context. Save decisions as type `decision` with topic_key `sdd/{change-name}/discuss`.
- **openspec**: Read and follow `skills/_shared/openspec-convention.md`.
- **hybrid**: Follow BOTH conventions.
- **none**: Return result only.

## What to Do

### Step 1: Load Skills
Follow **Section A** from `skills/_shared/sdd-phase-common.md`.

### Step 2: Detect Gray Areas

Analyze the user's request and detect ambiguities in these categories:

| Category | What to look for |
|----------|-----------------|
| **Visual / UI** | Layout, responsive behavior, animations, accessibility, empty states |
| **API / Backend** | Auth mechanism, error format, response schema, rate limiting |
| **Content** | Tone, structure, translations, user-facing copy |
| **Organization** | File structure, module boundaries, service decomposition |
| **Data** | Persistence format, schema, migrations, state management |

For each detected gray area, generate ONE targeted question that — once answered — unblocks planning.

### Step 3: Ambiguity Threshold

Only ask questions when ambiguity genuinely blocks correct action. Skip if:
- The answer would not change the design
- A sensible default exists and the user didn't signal preference
- The question is about implementation detail, not architectural decision

### Step 4: Interview (or Assumptions Mode)

**Normal mode**: Present detected gray areas and ask ONE question at a time. Wait for answer before proceeding to the next.

**Assumptions mode** (`--assumptions` flag): Instead of interviewing, analyze the existing codebase:
- Detect existing patterns that imply decisions
- Identify missing patterns that require assumptions
- Flag where assumptions are being made without user confirmation
- Present inferred decisions for user to accept or correct

### Step 5: Document Decisions

For each resolved ambiguity, persist a decision to engram:

```
mem_save(
  title: "sdd/{change-name}/discuss — {decision summary}",
  type: "decision",
  project: "{project}",
  topic_key: "sdd/{change-name}/discuss",
  content: "**What**: {what was decided}\n**Why**: {rationale}\n**Trade-off**: {what was sacrificed}\n**Assumption**: {what was assumed}"
)
```

### Step 6: Return Summary

Return to the orchestrator with:
- List of decisions captured
- List of assumptions made
- Whether any gray areas remain unresolved
- Confidence level: `high` / `medium` / `low`

```markdown
**Status**: success
**Summary**: Discussed {N} gray areas, captured {M} decisions, {K} assumptions documented.
**Artifacts**: Engram `sdd/{change-name}/discuss`
**Next**: sdd-propose
**Risks**: {unresolved gray areas, if any}
**Skill Resolution**: {injected | fallback-registry | fallback-path | none}
```

## Rules

- Ask ONE question at a time — don't overwhelm the user
- Offer sensible defaults with rationale when presenting questions
- Never ask about implementation detail — only architectural decisions
- If the user provides a complete, unambiguous spec, document "No ambiguities detected" and return immediately
- Decisions MUST include rationale, not just the outcome
- The discuss phase MUST NOT block indefinitely — set a maximum of 5 questions per gray area
- If `--skip-discuss` flag is present, return immediately with status `success` and message "Discuss skipped by flag"
