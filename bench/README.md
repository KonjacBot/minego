# Benchmarks

`BenchmarkHandleGame` (pkg/client) replays 40 ticks of busy play traffic
(entity movement, rotation, velocity, sounds, time; compression threshold 256)
through the real read loop with the built-in world, inventory and player
modules attached.

- `v0-readloop.txt`: the v0 handler/event system, already on the optimized go-mc.
- `v2-readloop.txt`: the v2 bus with lazy decoding.

```bash
go test -run '^$' -bench BenchmarkHandleGame -benchtime 300ms -count 6 ./pkg/client > bench/new.txt
benchstat bench/v2-readloop.txt bench/new.txt
```

- `v3-before.txt` / `v3-after.txt`: the wire codec (pkg/mc/wire + tools/codecgen). `BenchmarkHandleGame` goes from 1772 to 572 allocs/op; `BenchmarkKeeperState` (the relay deciding what to remember) from 267 to 2 allocs/op for a 46-slot container, from 141 to 1 for a 20-player tab list. `PacketDecode`/`PacketEncode` are the old io entry points (now thin adapters); `...Wire` and `PacketMarshal` are the new ones.
