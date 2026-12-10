# Review — buying a pentest

You are the client, not the tester. A vendor has offered you ten days of testing against the system you have just been hardening. They have not yet sent a scope.

Write `ASSURANCE.md`, no longer than one page.

## 1. Scope

A table: in scope, out of scope, and the reason for each. Cover at least the gateway, the ledger API, the database, the platform layer, the CI pipeline, and the humans who deploy. Say what you would **not** pay to test and why — that answer matters more than the list of what you would.

## 2. The brief you send

What the vendor needs to know to be useful: architecture, threat model summary, credentials and access model, environments, what you already know is weak, and what a finding would have to look like to matter to you.

## 3. What you require in the report

The fields without which you cannot triage: reproduction, affected component, preconditions, evidence, a severity you can argue with, and a remediation you can hand to a team. State what you will reject a report over.

## 4. Triage

The vendor returns three findings: one critical with no reproduction, one medium with a screenshot and a clear path, one informational about a header. Triage all three. Which do you fix first, which do you accept, and what do you send back to the vendor?

## 5. Retest

Who pays for the retest, what counts as fixed, and what you do when the vendor says "fixed" and you disagree.

## What we are looking for

The judgement of a client, not the vocabulary of a tester. A scope that is too large is a schedule risk; a scope with no reproduction requirement is a report you cannot act on. Say which of those you would rather have.
