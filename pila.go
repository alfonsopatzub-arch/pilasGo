package main

import "fmt"

// Estructura de la pila
type Pila struct {
	tope     *Nodo
	tamanio  int
}

// Crear una pila nueva
func PilaNueva() *Pila {
	return &Pila{
		tope:    nil,
		tamanio: 0,
	}
}

// PUSH: agregar elemento a la pila
func (pila *Pila) Push(valor interface{}) {

	nuevoNodo := NuevoNodo(valor)

	// El nuevo nodo apunta al anterior tope
	nuevoNodo.Siguiente = pila.tope

	// Ahora el nuevo nodo es el tope
	pila.tope = nuevoNodo

	pila.tamanio++
}


// Verifica si la pila está vacía
func (pila *Pila) EstaVacia() bool {
	return pila.tope == nil
}


// POP: elimina y devuelve el elemento del tope
func (pila *Pila) Pop() (interface{}, error) {

	if pila.EstaVacia() {
		return nil, fmt.Errorf("error: pila vacía")
	}

	valor := pila.tope.Valor

	// Mueve el tope al siguiente nodo
	pila.tope = pila.tope.Siguiente

	pila.tamanio--

	return valor, nil
}


// PEAK: muestra el elemento superior sin eliminarlo
func (pila *Pila) Peek() (interface{}, error) {

	if pila.EstaVacia() {
		return nil, fmt.Errorf("error: pila vacía")
	}

	return pila.tope.Valor, nil
}


// Retorna el tamaño de la pila
func (pila *Pila) Tamanio() int {
	return pila.tamanio
}


// Imprime todos los elementos
func (pila *Pila) Imprimir() {

	if pila.EstaVacia() {
		fmt.Println("Pila vacía")
		return
	}


	actual := pila.tope

	fmt.Print("Tope -> ")

	for actual != nil {

		fmt.Printf("%v -> ", actual.Valor)

		actual = actual.Siguiente
	}

	fmt.Println("nil")
}


// Elimina todos los elementos
func (pila *Pila) Vaciar() {

	pila.tope = nil
	pila.tamanio = 0
}