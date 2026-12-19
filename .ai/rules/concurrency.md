---
paths:
  - 'pkg/**'
  - 'internal/**'
---

# Concurrency

## Run parallel work through support.Parallel
Spread work over the processors with `support.Parallel(n, setup)`, with scratch buffers made in `setup` so that each
worker owns its own. Do not start goroutines of your own in the pipeline.

## Parallel stages only read shared state
Whatever a parallel worker reads, such as a `walk.Grid` or a `geom.Scene`, must be complete before the stage starts. A
worker writes only to the part of the output its index owns, such as one image row.

## The lock field is mu
When a struct needs a lock, name the field `mu`, declared directly above the fields it guards. A second lock in the
same struct is named for what it guards, never `mutex`.
