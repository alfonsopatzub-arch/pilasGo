package main

// Nodo representa cada elemento de la pila
type Nodo struct {
	Valor     interface{}
	Siguiente *Nodo
}

// NuevoNodo crea un nuevo nodo
func NuevoNodo(valor interface{}) *Nodo {
	return &Nodo{
		Valor:     valor,
		Siguiente: nil,
	}
}