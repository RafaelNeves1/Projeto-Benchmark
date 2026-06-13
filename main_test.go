package main

import (
	"testing"

	_ "modernc.org/sqlite"
)

// Definimos o termo 25 para o teste.
// Evite números muito maiores que 30 aqui, pois o método recursivo trava o computador por ser lento.
const N = 25

// Benchmark para a versão em Loop
func BenchmarkFibonacciLoop(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FibonacciLoop(N)
	}
	reportSecondsPerOp(b)
}

// Benchmark para a versão Recursiva
func BenchmarkFibonacciRecursivo(b *testing.B) {
	for i := 0; i < b.N; i++ {
		FibonacciRecursivo(N)
	}
	reportSecondsPerOp(b)
}
