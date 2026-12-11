# Infrastructure - Challenge

## Instructions

This challenge is part of the infrastructure engineering interview process at fiskaly.

If you see this challenge, you've passed the first round of interviews and are now at the second and last stage.

We would like you to work through the exercise below. You will then be able to discuss your solution in the skill-fit interview with some of our colleagues from the platform and infrastructure teams.

We are assessing judgement, not completeness. A short submission that chooses well and can defend its choices is worth more than a long one that covers everything.

## Prerequisites & Tooling

- Nothing to install to read the packet
- Optional: Terraform 1.7+ if you want to run the failing test yourself
- No cloud account and no credentials are required
- No cluster is required

## What You Are Given

A packet of four artefacts from a fictional ledger platform. They are a realistic
snapshot of a hybrid estate: a Kubernetes cluster in a datacenter segment, a
platform layer that declares its own health, and a storage module with a guard.

| Path | What it is |
|---|---|
| `review/change/change-request.md` | A live change you have been asked to plan and execute |
| `review/change/incident-2025-08.md` | The last time this segment changed, in full |
| `review/terraform/` | A storage module and a test that fails |
| `review/composition/` | A Crossplane composite, its claim, and what was observed after drift |

This is a reading and judgement exercise. You are not being asked to build the
system, and there is nothing to deploy.

## The Exercises

### 1. Plan the change

`review/change/change-request.md` asks you to move a gateway from layer-2
announcement to BGP peering with two route reflectors, under a stated prefix
limit, with traffic live and no maintenance window.

Deliver `CHANGE-PLAN.md`: the order of steps, the preconditions before each one,
how you validate between them, how you roll back and when you decide to, who is
affected and in what order, what you tell them, and what you would refuse to do.

Someone who is not you must be able to execute it and stop it safely.

### 2. Diagnose the failed change

`review/change/incident-2025-08.md` records a 41-minute outage with no alert.
The postmortem extract in it states a root cause. Work out whether that is the
cause, and answer:

1. Which control was missing? Not which action item was skipped — which *class*
   of control, precisely enough that it could be implemented.
2. The stated root cause is wrong in a specific way. What is it, and which
   entries in the timeline contradict it?
3. The gateway reported `Programmed=True` and `Synced=True` for the whole
   outage. What do those fields actually assert, and what would you put in front
   of a human instead?
4. The action item "documented" appears twice. What is its equivalent in a
   change plan, and why is it a smell?
5. If you could implement exactly one of these before the next change — an
   external-path probe, an alert on route advertisement, or a mandatory
   two-person review — which, and what does each cost you?

Put these in `POSTMORTEM.md`. Question 5 is the one we will spend most of the
conversation on. There is no correct answer; there is a defensible one.

### 3. Read the plan that will not apply

`review/terraform/` contains a platform module with a `precondition`, and a test
that fails. If you have Terraform, run it:

```bash
cd review/terraform
terraform init
terraform test
```

The provider is mocked: nothing reaches a cloud, and no credential is needed.
The failure is the exercise.

Answer in `POSTMORTEM.md`, under a heading of your choosing:

1. Which run fails, and what exactly is refusing it?
2. Is the guard wrong, or is the input wrong? Be specific — the two fixes lead to
   different conversations.
3. What would you change, and what would you refuse to change? The recovery
   objective is in the error message; treat it as the requirement.
4. This module stands in for a real one. What does mocking the provider hide that
   you would want to check against a real one?

### 4. Explain a system that reports healthy while wrong

`review/composition/` contains a Crossplane definition, a claim, and a recorded
observation. A managed resource was edited by hand, the hand edit survived, and
the platform reported `Synced=True`, `ReconcileSuccess` and `Ready=True`
throughout.

Answer in `POSTMORTEM.md`:

1. Which component was supposed to notice, and what would it have had to be
   doing to notice?
2. `ReconcileSuccess` — what does that status assert, and what does it not?
3. Is this a configuration defect, a product limitation, or a monitoring gap?
   More than one may be true; give your reasoning.
4. What would you change — the composition, the provider's configuration, the
   reconciliation cadence, or the alerting? Say what each costs.
5. What is the smallest thing that would have told a human within an hour?

If your instinct is "the YAML is wrong", say which line and why. That is a valid
answer, but it has to survive question 2.

## Scope and Size

| | |
|---|---|
| `CHANGE-PLAN.md` | the plan for CR-2291 |
| `POSTMORTEM.md` | the incident answers, plus the Terraform and composition answers |
| `README.md` | required: your AI disclosure, and anything we should know |

There is no code to write. If an answer needs more than a page, it is probably
two answers.

## How You Will Be Assessed

Six things, and you will see the same written evaluation we use:

1. **Change safety** — whether someone else could execute your plan and stop it safely.
2. **Diagnosis of a failed change** — how you separate cause from coincidence in a timeline.
3. **Capacity and risk** — whether you can say what happens to whom, and when you would know.
4. **Standardisation and automation** — whether your fix removes the need for a human, or just this incident.
5. **Stakeholder communication** — whether a non-engineer knows what is happening and what to do.
6. **What you refuse** — the lines you hold, and the cost you accept for holding them.

No score. No ranking. No automated decision. You will receive the same written
evaluation the hiring manager sees, at least 24 hours before we speak, and you
can correct anything in it.

## Time

We expect this to take about four focused hours. You have five days from
receipt. If you need longer, ask — it is not held against you.

It is designed so that four hours is enough to do the first three exercises well
and the fourth adequately. Doing all four thoroughly is not required and is not
what we are measuring.

## Reflection

Submit a short written reflection with your work (about 10 minutes):

1. What would you change with another day?
2. Where the packet was silent, what did you assume and why?
3. What would you want to ask us about this system?
4. Which AI tools did you use, for which parts, and what did you check in what they produced?

## Submission

Open a pull request against `main` in your repository. Keep your commits.

## AI Tool Disclaimer

The use of AI tools to aid completing the challenge is permitted, but you need to be able to reason about the design and implementation choices made during your interview. Furthermore, if you used any AI tools, you need to clearly state which tools were used for different parts of the challenge when submitting it - and be able to explain why. Ensure that you document this inside the `README` for your repository, so that it is visible to the reviewers.

## Notes

- The incident, the system and the change are fictional. The behaviour they describe is not: L2-to-BGP migrations, prefix limits and hand-edited managed resources all cause real outages.
- If `terraform test` fails to run at all (version, provider download), say so in `POSTMORTEM.md` and answer from the code. That is not held against you.
