# SRE - Challenge

## Instructions

This challenge is part of the SRE interview process at fiskaly.

If you see this challenge, you've passed the first round of interviews and are now at the second and last stage.

We would like you to work through the exercise below. You will then be able to discuss your solution in the skill-fit interview with some of our colleagues from the development department.

We are assessing judgement, not completeness. A short submission that finds the real mechanism and can defend its choices is worth more than a long one that changes everything.

## Prerequisites & Tooling

- Docker with 6–8 GB available to it
- `kind`, `kubectl`
- Works on Apple Silicon and x86 Linux

No cloud account and no credentials are required.

## The System

A ledger service in front of Postgres, with an OpenTelemetry pipeline into Jaeger. Every entry is signed by a remote signing service before it is written.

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

Read `app/main.go` and `manifests/` before you run anything. They are the whole truth about the deployment.

## The Problem

A single write takes about a second and returns `201`. That is expected: the signer is a remote call that takes roughly 900ms, it has always been that way, and it is not in this repository.

Under sustained load the service does not hold up. Push it and writes slow down, then time out, while the signer keeps answering at the same speed it always does. Nobody has diagnosed it. That is your job.

## The Exercises

### 1. Establish a baseline

Before you theorise, measure. A single write, then a gradient of concurrency — for example 1, 5, 10, 25, 50 writers for ten seconds each.

```bash
./load.sh 5 10
```

Record what you see: throughput, latency, error rate, and where the curve turns. Put the numbers in `DIAGNOSIS.md`.

### 2. Diagnose it

Find the mechanism and show your evidence. `DIAGNOSIS.md` must answer:

1. Where does the request actually spend its time? Answer by subtracting the child spans from the parent, with the numbers.
2. The signer's latency is flat. What does that rule out, and what does it leave?
3. The time that is not in any child span — whose is it? Which resource is exhausted, what is its size, and where is it held?
4. What is the maximum sustainable write rate of the system as shipped, and how is it derived?
5. Why does the error profile get worse the longer a run goes on, rather than staying constant?

Cite the span names and durations you used. "It's the database" is not a diagnosis.

### 3. Fix it

Change `app/` so the system sustains load it currently cannot. Re-run the same gradient and put before and after in `DIAGNOSIS.md`.

Raising the connection-pool size, raising client timeouts, or adding replicas is not a fix on its own. You may do any of them as a secondary measure, but you must state what mechanism it addresses and why it is not the primary change. If your answer is "more capacity", say what the ceiling becomes and what the next bottleneck is.

Your fix will open a window between signing and writing that does not exist today. Say what a client sees if the process dies in it, and decide whether that is acceptable.

### 4. Guard it

`SLO.md`, one page:

- the target you would hold this service to, as a number, with your reasoning
- the error budget that follows from it
- the signal that would catch this regression returning — the query or check, not the intention
- what you would page on, and what you would not

A guard you have not tested is a hypothesis. Say how you would prove it fires.

### 5. Write the postmortem

`POSTMORTEM.md`, one page:

- the timeline as you would record it, including what you checked and discarded
- the contributing factors, separated from the trigger
- three action items, each a control rather than a document
- one thing you would refuse to do, and what it costs

## Scope and Size

| Area | Yours? |
|---|---|
| `app/` — the Go service | yes |
| `manifests/` — deployments, services, resources, probes | yes |
| `kind-config.yaml`, `boot.sh`, `load.sh` | only if you must, and say why in one line |
| the signing service | no — not in this repository, and not yours to change |
| a rewrite of the service | no — see the size rule |

**Size rule.** A change that would take more than about thirty minutes to implement properly belongs in `POSTMORTEM.md` as a proposal, not in a patch. We are looking for the right two or three changes, not a re-architecture.

## Definition of Done

- a single write still returns `201`
- the same concurrency gradient that failed before now completes without timeouts
- `DIAGNOSIS.md` cites span data for every claim about where time goes
- `SLO.md` contains a number, an error budget, and a testable guard
- `POSTMORTEM.md` contains action items that are controls, not documents

## How You Will Be Assessed

Six things, and you will see the same written evaluation we use:

1. **Measurement and baseline** — whether you established normal before changing anything.
2. **Diagnosis from telemetry** — whether you separated a slow dependency from an exhausted resource.
3. **Fix quality** — whether you changed the mechanism or the symptom.
4. **Capacity and reliability targets** — whether you can put a number on the ceiling and on acceptable failure.
5. **Guard and detection** — whether the regression would be caught, and whether you proved it.
6. **Postmortem and influence** — whether the write-up changes what the next person does.

No score. No ranking. No automated decision. You will receive the same written evaluation the hiring manager sees, at least 24 hours before we speak, and you can correct anything in it.

## Time

We expect this to take about four focused hours. You have five days from receipt. If you need longer, ask — it is not held against you.

If you run out of time, submit what you have with a note on what you would do next. A good diagnosis with an unfinished fix is worth more than a speculative fix with no evidence.

## Reflection

Submit a short written reflection with your work (about 10 minutes):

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
- **Port already in use:** something on your machine already holds 8080 or 16686.
- **Start over:** `kind delete cluster --name ledger && ./boot.sh`
- **After `./reset.sh`:** the pod restarts and the first write can fail while it comes back. Wait for the rollout, then retry.
