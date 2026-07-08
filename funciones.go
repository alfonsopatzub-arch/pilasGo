package main

import "fmt"

func ContarPares(pila *Pila) int {

	contador := 0
	// Pila auxiliar para guardar temporalmente
	aux := PilaNueva()

	for !pila.EstaVacia() {
		valor, _ := pila.Pop()
		numero, ok := valor.(int)
		if ok {
			if numero%2 == 0 {
				contador++
			}
		}
		aux.Push(valor)
	}
	// Restaurar pila original
	for !aux.EstaVacia() {
		valor, _ := aux.Pop()
		pila.Push(valor)
	}
	return contador
}



// CODIGO 2:
// Sumar elementos enteros
// Ignora otros tipos

func SumarElementos(pila *Pila) int {
	suma := 0
	aux := PilaNueva()
	for !pila.EstaVacia(){
		valor,_ := pila.Pop()
		numero,ok := valor.(int)
		if ok {
			suma += numero
		}
		aux.Push(valor)
	}
	// Restaurar pila
	for !aux.EstaVacia(){
		valor,_ := aux.Pop()
		pila.Push(valor)
	}
	return suma
}



// CODIGO 3:
// Encontrar máximo

func Maximo(pila *Pila)(int,error){
	if pila.EstaVacia(){
		return 0, fmt.Errorf("pila vacía")
	}
	aux:=PilaNueva()
	max:=0
	primero:=true
	for !pila.EstaVacia(){
		valor,_:=pila.Pop()
		numero,ok:=valor.(int)
		if ok{
			if primero || numero > max{
				max=numero
				primero=false
			}
		}
		aux.Push(valor)
	}

	for !aux.EstaVacia(){
		valor,_:=aux.Pop()
		pila.Push(valor)
	}
	return max,nil
}
// CODIGO 4:
func EstaOrdenadaAscendente(pila *Pila) bool{
	if pila.EstaVacia() || pila.Tamanio()==1{
		return true
	}
	aux:=PilaNueva()
	primero,_:=pila.Pop()
	anterior:=primero.(int)
	aux.Push(primero)
	ordenada:=true
	for !pila.EstaVacia(){
		valor,_:=pila.Pop()
		numero:=valor.(int)
		if numero > anterior{
			ordenada=false
		}
		anterior=numero
		aux.Push(valor)
	}
	// Restaurar
	for !aux.EstaVacia(){
		valor,_:=aux.Pop()
		pila.Push(valor)
	}
	return ordenada
}
// Funciones desarrolladas en la rama developers:
// Codigo 3: Encontrar elemento maximo
// Codigo 4: Verificar pila ordenada ascendente
// Version final de funciones desarrolladas en developers