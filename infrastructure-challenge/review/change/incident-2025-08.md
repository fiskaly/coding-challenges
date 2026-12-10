# Recorded incident — the last time this segment changed

Fictional, but written to be diagnosable from the timeline alone.

## Summary

A change to BGP prefix limits on the datacenter route reflectors took the ledger gateway out of service for 41 minutes. No alert fired. The first report came from a customer's integrator, 9 minutes after the first failure.

## Timeline (CET)

| Time | Event |
|---|---|
| 09:58 | Change CR-2033 approved: raise the per-session prefix limit from 50 to 200 |
| 10:00 | Both route reflectors reconfigured, session reset on each |
| 10:00:11 | Sessions re-establish. Gateway announces its `/32`. |
| 10:00:14 | Sessions flap twice in eight seconds on the second reflector |
| 10:01 | Gateway stops receiving traffic on the external path. Internal path still works. |
| 10:03 | Node's ARP cache still holds the old L2 address for the gateway's external IP |
| 10:09 | Customer integrator reports "receipts not arriving" |
| 10:12 | On-call paged by a human, not by monitoring |
| 10:17 | On-call confirms: internal curl works, external path black-holes |
| 10:22 | Hypothesis: stale ARP entry on the node |
| 10:31 | ARP entry cleared, traffic returns intermittently |
| 10:41 | Sessions stable, traffic normal |

## Postmortem extract, as written at the time

> **Root cause:** the sessions flapped after the change, which caused an incomplete route advertisement, combined with a stale ARP entry on the node.
>
> **Action items:** re-run the change during a window; add ARP cache clearing to the runbook; investigate why no alert fired.

## What was true, and what was not

- The prefix limit was never the problem. The flap was caused by the BGP session configuration missing a hold-time adjustment that the router's default assumed.
- The ARP entry was a symptom of the L2 mode still being active alongside a BGP advertisement. The two mechanisms were never meant to be live at once.
- The gateway kept reporting `Programmed=True` and `Synced=True` throughout.
- There was no probe on the external path. The only health check was an in-cluster `readinessProbe`.

## Numbers

- 41 minutes of failed external writes
- 0 alerts
- 1 customer report
- 4 action items, 2 of which were closed by "documented"
