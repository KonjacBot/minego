package block

import "testing"

var (
	sinkState StateID
	sinkBlock Block
	sinkFlags StateFlags
)

func BenchmarkStateToBlock(b *testing.B) {
	b.ReportAllocs()
	n := len(StateList)
	for i := 0; i < b.N; i++ {
		sinkBlock = StateList[i%n]
	}
}

func BenchmarkBlockToState(b *testing.B) {
	b.ReportAllocs()
	n := len(StateList)
	for i := 0; i < b.N; i++ {
		sinkState, _ = StateOf(StateList[i%n])
	}
}

func BenchmarkBlockToStateLiteral(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkState, _ = StateOf(OakLog{Axis: Y})
	}
}

func BenchmarkIsAir(b *testing.B) {
	b.ReportAllocs()
	n := len(StateList)
	c := 0
	for i := 0; i < b.N; i++ {
		if IsAir(StateID(i % n)) {
			c++
		}
	}
	sinkState = StateID(c)
}

func BenchmarkFlags(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		sinkFlags = Flags(StateID(i % numStates))
	}
}
