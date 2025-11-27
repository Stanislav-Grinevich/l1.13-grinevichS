// L1.13 — обмен значениями без третьей переменной.
package main

import "fmt"

// Меняем значения на месте.
func xorSwap(a, b int64) (int64, int64) {
	a = a ^ b
	b = b ^ a
	a = a ^ b
	return a, b
}

func main() {
	x, y := int64(10), int64(20)
	fmt.Println("before:", x, y)

	// меняем через XOR
	x, y = xorSwap(x, y)

	fmt.Println("after :", x, y)
}
