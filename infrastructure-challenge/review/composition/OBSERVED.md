# Recorded observation — composition drift

Fictional system, real behaviour. Ten minutes after applying the definition and
the claim, the following was observed.

```bash
kubectl apply -f 00-definition.yaml
kubectl apply -f 10-claim.yaml
kubectl get ledgerconfig ledger -o jsonpath='{.status.conditions}'
# [{"type":"Ready","status":"True",...},{"type":"Synced","status":"True",...}]

kubectl get object ledger-config
# NAME            SYNCED   READY   AGE
# ledger-config   True     True    10m

kubectl get configmap ledger-config -o jsonpath='{.data}'
# {"owner":"platform-team","retention":"30"}
```

The next person edits the ConfigMap by hand, in place:

```bash
kubectl patch configmap ledger-config --type merge -p '{"data":{"retention":"7"}}'
sleep 600
kubectl get configmap ledger-config -o jsonpath='{.data}'
# {"owner":"platform-team","retention":"7"}
```

Ten minutes later, and an hour later, and the following day:

```bash
kubectl get object ledger-config
# NAME            SYNCED   READY   AGE
# ledger-config   True     True    25h

kubectl get ledgerconfig ledger -o jsonpath='{.status.conditions[0].reason}'
# ReconcileSuccess
```

The hand edit survives. The managed object reports `Synced=True`,
`ReconcileSuccess` and `Ready=True` throughout.

Nothing else was changed. There is no cluster to inspect — this observation is
the evidence.
