package main

import "fmt"

func main() {

	// CODIGO 1: Contar pares

	pila1 := PilaNueva()

	pila1.Push(3)
	pila1.Push(20)
	pila1.Push(7)
	pila1.Push(10)
	pila1.Push(5)

	pares := ContarPares(pila1)

	fmt.Println("Cantidad de pares:", pares)



	// CODIGO 2: Sumar elementos

	pila2 := PilaNueva()

	pila2.Push(40)
	pila2.Push(30)
	pila2.Push(20)
	pila2.Push(10)

	suma := SumarElementos(pila2)

	fmt.Println("Resultado suma:", suma)



	// CODIGO 3: Elemento máximo

	pila3 := PilaNueva()

	pila3.Push(56)
	pila3.Push(23)
	pila3.Push(78)
	pila3.Push(12)
	pila3.Push(45)

	max, _ := Maximo(pila3)

	fmt.Println("Valor máximo:", max)



	// CODIGO 4: Verificar orden

	pila4 := PilaNueva()

	pila4.Push(1)
	pila4.Push(3)
	pila4.Push(5)
	pila4.Push(7)

	ordenada := EstaOrdenadaAscendente(pila4)

	fmt.Println("¿Está ordenada?", ordenada)

}