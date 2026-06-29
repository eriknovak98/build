# Remote runners

A pipe may run jobs on other machines. The job
gets a `runner: <host>` field; the machine runs
`cloudpipe agent` and listens on one HTTP port.

## The agent

```
cloudpipe agent --port 9410
```

One endpoint: `POST /run` takes a job tar
(script + cache + workdir), runs it under the
same rules as the local runner (container,
cache, timeout), and answers with JSON:

```json
{"exit_code": 0, "seconds": 12.4}
```

No service discovery, no auth beyond the
network: the agent is meant for a private subnet
or a VPN. A public agent is a bug in your
topology, not a feature.

## The pipe

```yaml
jobs:
  - name: build
    runner: az2-worker.local
    script: |
      go build ./...
    container: golang:1.22
```

The cache and the workdir ship with the job;
after a pass they come back. A failed remote job
fails the pipeline like a local one — the exit
code is the contract.

## Limits

* one job per tar (matrices are already expanded)
* tar cap: 1 GiB (the agent rejects larger)
* timeout is enforced on both sides
* the agent is stateless: restart it freely,
  in-flight jobs just fail and get retried
