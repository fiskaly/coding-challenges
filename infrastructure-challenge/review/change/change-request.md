# Change request — CR-2291

| | |
|---|---|
| Raised by | Datacenter networking |
| Owner | Platform engineering |
| System | `ledger-gw` (kgateway), namespace `ledger` |
| Window | business hours, next Wednesday, 10:00–12:00 CET |
| Target | zero dropped requests |

## Context

The ledger gateway currently has its address announced over **MetalLB in L2 mode**: the speaker answers ARP on the node, and traffic reaches the proxy because the node is on the same segment.

The datacenter team is retiring layer-2 adjacency for this segment. Gateways must move to **BGP peering** with the two datacenter route reflectors, announced as `/32` host routes, with prefix limits configured on the routers.

## Proposed change

1. configure a BGP session from the cluster to both route reflectors
2. disable the L2 advertisement
3. verify reachability from inside and outside the segment
4. remove the old address pool from the configuration

## Constraints

- The datacenter team owns the routers and will not make changes outside the agreed window.
- The ledger team has no maintenance window in the next quarter; this must be done with traffic live.
- Rollback must be possible for at least 48 hours after the change.
- The routers are configured with a **prefix limit of 50** per session.

## What we need from you

A change plan someone else could execute, covering:

1. **Order of operations** — and why that order and not another.
2. **Preconditions** — what must be true before step one, and how you check it.
3. **Validation** — what you measure after each step, and what result makes you stop.
4. **Rollback** — the trigger, the steps, and how long it takes. State whether rollback is itself risky.
5. **Blast radius** — who notices if this goes wrong, and how they notice before a customer does.
6. **Communication** — who is told what, and when.
7. **What you would refuse to do** — and what you would insist on instead.

## Why this is here

The role owns change discipline for live infrastructure. A plan that reads well and cannot be rolled back at 11:40 on a Wednesday is the failure mode this exercise exists to find.
