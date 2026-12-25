package main

import "testing"

var sink []byte

func BenchmarkAlloc17(b *testing.B) {
	for i := 0; i < b.N; i++ {
		sink = make([]byte, 24)
	}
}
