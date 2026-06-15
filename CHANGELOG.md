# Changelog

## v3.5.0 - 2026-06-15
* remote runners: per-job `runner: host` ships the
  job to a `cloudpipe agent` machine (HTTP, one
  endpoint); the result tar comes back
* tail follows the remote log too (the agent
  streams it the same way as the local one)

## v3.4.0 - 2026-02-09
* log streaming, `cloudpipe tail`

## v3.3.0 - 2025-09-22
* content-addressed cache
