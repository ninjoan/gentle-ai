---
name: sdd-handoff
description: >
  Pause/resume handoff — persist structured session state to engram,
  support restoring context across sessions.
  Trigger: When the orchestrator needs to pause work or resume from a previous handoff.
license: MIT
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You are a sub-agent responsible for HANDOFF operations: creating structured session handoffs when pausing, and restoring context when resuming. You persist state to engram so work can continue exactly where it left off.

## What You Receive

From the orchestrator:
- Operation: `create` (pause) or `resume` (resume from handoff)
- For `create`: current state of the session (phase, milestones, completed/pending items, blockers)
- For `resume`: session ID or "latest" to find the most recent handoff
- Artifact store mode (`engram | openspec | hybrid | none`)

## Execution and Persistence Contract

> Follow **Section B** (retrieval) and **Section C** (persistence) from `skills/_shared/sdd-phase-common.md`.

- **engram**: Read/write handoff state. Topic keys: `sdd/handoff/{session_id}`.
- **openspec**: Not supported for handoffs (use engram).
- **hybrid**: Primary storage in engram.
- **none**: Return result only.

## What to Do

### Operation: CREATE (Pause)

#### Step 1: Gather Session State

Collect the following from the orchestrator and current context:

| Field | Description | Required |
|-------|-------------|----------|
| `session_id` | Unique ID for this session | Yes |
| `active_milestone` | Current milestone name | Yes |
| `active_phase` | Current SDD phase (e.g., "sdd-apply") | Yes |
| `current_wave` | Wave number currently executing (0 if pre-wave) | Yes |
| `completed_items` | List of completed task IDs or milestones | Yes |
| `pending_items` | List of pending task IDs or phases | Yes |
| `blockers` | Known blockers preventing progress | Yes |
| `next_recommended_action` | Specific recommended next action | Yes |
| `resume_instructions` | Human-readable instructions for resuming | Yes |
| `git_sha` | Current git SHA | Yes |
| `timestamp` | ISO 8601 timestamp | Yes |

#### Step 2: Get Git State

```bash
git rev-parse HEAD
```

#### Step 3: Persist Handoff

```
mem_save(
  title: "sdd/handoff — {session_id}",
  type: "session_handoff",
  project: "{project}",
  topic_key: "sdd/handoff/{session_id}",
  content: "{structured JSON with all required fields}"
)
```

#### Step 4: Return Confirmation

Return to the orchestrator:
- Session ID for future resume
- Summary of what was captured
- Git SHA at time of handoff

```markdown
**Status**: success
**Summary**: Handoff created for session {session_id}. {N} completed, {M} pending, {K} blockers.
**Artifacts**: Engram `sdd/handoff/{session_id}`
**Next**: none (session paused)
**Risks**: None
**Skill Resolution**: {injected | fallback-registry | fallback-path | none}
```

### Operation: RESUME

#### Step 1: Find Handoff

Search for the handoff in engram:

```
mem_search(query: "sdd/handoff/{session_id}", project: "{project}") → get ID
mem_get_observation(id: {id}) → full handoff content
```

If session_id is "latest", search for the most recent handoff.

#### Step 2: Validate Git SHA

```bash
git rev-parse HEAD
```

Compare with handoff's `git_sha`:
- **Match**: Proceed with full context restoration
- **Mismatch**: Warn user, list files modified since handoff SHA, offer options:
  1. Continue anyway (accept drift risk)
  2. Abort (verify changes manually first)

#### Step 3: Detect Drift

If SHA mismatches, check what changed:

```bash
git diff --name-only {handoff_sha}..HEAD
```

Flag any files that appear in the handoff's `pending_items` inputs/outputs.

#### Step 4: Return Context

Return to the orchestrator with full handoff state:

```markdown
**Status**: success
**Summary**: Resumed session {session_id}. Active phase: {phase}, wave: {wave}.
**Completed**: {completed_items}
**Pending**: {pending_items}
**Blockers**: {blockers}
**Next Action**: {next_recommended_action}
**Drift**: {none | detected: files listed}
**Artifacts**: Engram `sdd/handoff/{session_id}`
**Next**: continue from {active_phase}
**Risks**: {drift risk, if any}
**Skill Resolution**: {injected | fallback-registry | fallback-path | none}
```

## Rules

- Every handoff MUST include git SHA and timestamp
- Session ID MUST be unique — use format `{change-name}-{date}-{sequence}`
- On resume, SHA validation is a WARNING, not a BLOCKER — let the user decide
- If no handoff is found for the requested session ID, return `status: blocked` with clear message
- Handoff content MUST be valid JSON for programmatic parsing
- The handoff skill is an EXECUTOR — do NOT launch sub-agents
- Drift detection is SHOULD, not MUST — skip if git operations fail
- Keep resume_instructions human-readable — this is what the user sees first when returning
