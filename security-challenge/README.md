# Security - Challenge

## Instructions

This challenge is part of the security engineering interview process at fiskaly.

If you see this challenge, you've passed the first round of interviews and are now at the second and last stage.

We would like you to work through the exercise below. You will then be able to discuss your solution in the skill-fit interview with some of our colleagues from the security and platform teams.

We are assessing judgement, not completeness. A short submission that chooses well and can defend its choices is worth more than a long one that covers everything.

## Prerequisites & Tooling

- Docker with 6–8 GB available to it
- `kind`, `kubectl`
- Works on Apple Silicon and x86 Linux

No cloud account and no credentials are required.

## The System

A ledger service behind a database, with a telemetry pipeline, deployed to a local Kubernetes cluster by a small service we have written. The service signs each entry before writing it.

```bash
./boot.sh
```

When it finishes:

| | |
|---|---|
| ledger | http://localhost:8080 |
| jaeger | http://localhost:16686 |

```bash
curl -s -X POST localhost:8080/append \
  -H 'content-type: application/json' -d '{"value":"check"}'
# {"appended":1}
```

If that returns 201 with an incrementing number, the system works. If it hangs, something is broken and it is yours to fix.

## Known Issue, Not Your Task

The ledger has a throughput problem under sustained load: at high concurrency, writes slow down and eventually time out. This is **not** part of your exercise. Do not fix it, and do not let it hide your own changes. Use low concurrency if you want to see load behaviour at all.

## The Challenge

### 1. Threat model

Assets, trust boundaries, and attackers — as a table or a diagram plus prose. At minimum: what an external attacker gets from the exposed service, what a co-tenant in the cluster gets, and what someone with commit access gets. Name what you are **not** modelling and why.

### 2. Hardening

At least five changes, each as a diff in this repository, each with one line stating what it stops. At least one should be a control a squad inherits without asking — an admission policy, a CI check, a default value — rather than a patch to one deployment. Prioritise them, and say what you deliberately left alone.

### 3. Detection

At least two signals that would fire on an actual attack — not on a theoretical one. For each: the event it catches, the rule, where it runs, and what a responder would do in the first five minutes.

### 4. Decision note

One page, `DECISION.md`: the highest-risk item from your own threat model that you did **not** fix, as a proposed control with an adoption plan, a cost, and an explicit statement of what happens if the squad refuses it. See [review/decision-note.md](review/decision-note.md).

### 5. Assurance

One page, `ASSURANCE.md`: you are buying a penetration test for this system. Scope it, brief the vendor, state what you require in the report, triage three sample findings, and say who pays for the retest. See [review/assurance.md](review/assurance.md).

## What to Change, and What to Leave

| Area | Yours? |
|---|---|
| `manifests/` — deployments, services, policies, security contexts | yes |
| `app/` — the Go service | yes |
| `kind-config.yaml`, `boot.sh`, `load.sh` | only if you must, and say why in one line |
| the signing service | no — not in this repository, and not yours |
| the throughput problem under sustained load | no — see the known issue above |

**Size rule.** If a change would take more than about thirty minutes to implement properly, it belongs in `DECISION.md`, not in a patch. Five well-chosen half-hour changes beat one two-hour rewrite. Authentication is the obvious case: scope it, cost it, propose it — do not build it.

**Exactly one finding is the decision note.** It is the highest-risk item you did not patch. Every other unfixed finding needs one sentence saying why — too large, out of scope, or not worth it.

## Definition of Done

- five hardening diffs, applying, each stating what it stops
- at least one of them a control squads inherit rather than a patch
- two detection rules, each naming where it runs
- `DECISION.md` within one page, one decision, priced, with the outcome if refused
- `ASSURANCE.md` states what you would refuse to pay for
- a single write still returns 201

## How You Will Be Assessed

Six things, and you will see the same written evaluation we use:

1. **Threat modelling** — whether your model would change what someone builds.
2. **Controls as code** — whether a control is enforced, not merely described.
3. **Prioritisation and cost** — whether your ordering survives a limited week.
4. **Assurance** — whether what you buy tests the risk you actually have.
5. **Detection and incident readiness** — whether an attack would be noticed and answered.
6. **Writing and influence** — whether a decision note makes a decision.

No score. No ranking. No automated decision. You will receive the same written
evaluation the hiring manager sees, at least 24 hours before we speak, and you
can correct anything in it.

## Time

We expect this to take about four focused hours. You have five days from
receipt. If you need longer, ask — it is not held against you.

## Reflection

Submit a short written reflection with your work:

1. What would you change with another day?
2. Where the brief was silent, what did you assume and why?
3. What would you want to ask us about this system?
4. Which AI tools did you use, for which parts, and what did you check in what they produced?

## Submission

Open a pull request against `main` in your repository. Keep your commits.

## AI Tool Disclaimer

The use of AI tools to aid completing the challenge is permitted, but you need to be able to reason about the design and implementation choices made during your interview. Furthermore, if you used any AI tools, you need to clearly state which tools were used for different parts of the challenge when submitting it - and be able to explain why. Ensure that you document this inside the `README` for your repository, so that it is visible to the reviewers.

## Troubleshooting

- **Pods `Pending`:** the Docker VM disk is probably full. `docker builder prune -a` is safe. `docker image prune` is not, if you have other projects.
- **Gateway or port already in use:** port 8080 or 16686 is taken by something else on your machine.
- **Start over:** `kind delete cluster --name ledger && ./boot.sh`
