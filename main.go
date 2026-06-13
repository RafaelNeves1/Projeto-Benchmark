package main

import (
	"fmt"
	"runtime"
)

// --- ALGORITMOS DE FIBONACCI ---

func FibonacciLoop(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

func FibonacciRecursivo(n int) int {
	if n <= 1 {
		return n
	}
	return FibonacciRecursivo(n-1) + FibonacciRecursivo(n-2)
}

// --- ALGORITMOS DE FATORIAL ---

// FatorialLoop calcula o fatorial usando um laço for
func FatorialLoop(n int) int {
	resultado := 1
	for i := 2; i <= n; i++ {
		resultado *= i
	}
	return resultado
}

// FatorialRecursivo calcula o fatorial usando recursão
func FatorialRecursivo(n int) int {
	if n <= 1 {
		return 1
	}
	return n * FatorialRecursivo(n-1)
}

// --- ALGORITMOS DE SOMATÓRIA ---

func SomatoriaLoop(n int) int {
	soma := 0
	for i := 1; i <= n; i++ {
		soma += i
	}
	return soma
}

func SomatoriaRecursivo(n int) int {
	if n <= 1 {
		return n
	}
	return n + SomatoriaRecursivo(n-1)
}

func main() {
	fmt.Println("==================================================")
	fmt.Println("   DIAGNOSTICO DO SISTEMA OPERACIONAL E HARDWARE  ")
	fmt.Println("==================================================")
	fmt.Printf("Sistema Operacional (SO):   %s\n", runtime.GOOS)
	fmt.Printf("Arquitetura da CPU:         %s\n", runtime.GOARCH)
	fmt.Printf("Núcleos de CPU Disponíveis: %d\n", runtime.NumCPU())
	fmt.Printf("Versão do compilador Go:    %s\n", runtime.Version())
	fmt.Println("==================================================")
}
