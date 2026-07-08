package main

import "fmt"


func main(){
	fmt.Println("===== EJERCICIOS DE PILAS =====")
// CODIGO 1
	fmt.Println("\nCODIGO 1: Contar pares")
	pila1:=PilaNueva()
	pila1.Push(3)
	pila1.Push(20)
	pila1.Push(7)
	pila1.Push(10)
	pila1.Push(5)
	fmt.Println("Pila original:")
	pila1.Imprimir()
	pares:=ContarPares(pila1)
	fmt.Println("Cantidad de pares:",pares)
	fmt.Println("Pila después de ejecutar:")
	pila1.Imprimir()

	// CODIGO 2

	fmt.Println("\nCODIGO 2: Sumar elementos")
	pila2:=PilaNueva()
	pila2.Push(40)
	pila2.Push(30)
	pila2.Push(20)
	pila2.Push(10)
	pila2.Imprimir()
	suma:=SumarElementos(pila2)
	fmt.Println("Resultado suma:",suma)
	fmt.Println("Pila original queda:")
	pila2.Imprimir()

	// CODIGO 3
	
	fmt.Println("\nCODIGO 3: Elemento máximo")
	pila3:=PilaNueva()
	pila3.Push(56)
	pila3.Push(23)
	pila3.Push(78)
	pila3.Push(12)
	pila3.Push(45)
	pila3.Imprimir()
	max,error:=Maximo(pila3)
	if error!=nil{
		fmt.Println(error)
	}else{
		fmt.Println("Valor máximo:",max)
	}

	fmt.Println("Pila original:")
	pila3.Imprimir()

	// CODIGO 4

	fmt.Println("\nCODIGO 4: Verificar orden")
	pila4:=PilaNueva()
	pila4.Push(1)
    pila4.Push(3)
    pila4.Push(5)
    pila4.Push(7)

	pila4.Imprimir()
	resultado:=EstaOrdenadaAscendente(pila4)
	fmt.Println("¿Está ordenada?",resultado)
	fmt.Println("Pila original:")
	pila4.Imprimir()
}