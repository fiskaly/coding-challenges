# Review — the one-page decision note

The brief says you write more than you talk, and that you bring a proposed control with an adoption plan and a cost — never a mandate.

Prove it.

## Pick one thing

From **your own threat model**, choose the highest-risk item you did not fix in code. The one you would take to a squad that does not want to hear from you.

## Format — hard limits

One page. `DECISION.md`, no longer than 350 words plus a table or diagram. If it does not fit, you have not decided.

| Section | What goes in it |
|---|---|
| **Finding** | Two sentences. What is exposed, to whom, and what it costs them. No adjectives. |
| **Decision** | The proposal, in one sentence, as something a reader can say yes or no to. |
| **Adoption** | How squads inherit it without waiting for a review. Policy, default, archetype, CI check — say which and why. |
| **Cost** | Build, run, and the friction it adds per change. A number or a range, not "low". |
| **If you say no** | What you will do instead, and what residual risk you are accepting on the record. |
| **Signal** | The measurement that tells you it is working — and the number that would make you withdraw it. |
| **Not doing** | At least one thing you deliberately left out, with the reason. |

## Style tests

- Would an engineer who disagrees know exactly what they are disagreeing with? If not, rewrite.
- Does it contain the word "must" outside of a factual constraint? Cut it.
- Is the cost section longer than one line? Good.
- Are you asking for authority, or proposing a default? Only one of those is the job.

## What we are looking for

Not whether we agree with the control. Whether a busy engineer, hostile to the idea, could act on the note in ten minutes and still respect you afterwards.
