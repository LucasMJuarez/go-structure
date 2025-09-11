package main

import (
	"bufio"
	"fmt"
	"os"
)

type Tarea struct {
	nombre     string
	desc       string
	completado bool
}

type ListaTareas struct {
	tareas []Tarea
}

// Metodo para agregar tarea
func (l *ListaTareas) agregarTarea(t Tarea) {
	l.tareas = append(l.tareas, t)
}

// Metodo para marcar como completado
func (l *ListaTareas) marcarCompletado(index int) {
	l.tareas[index].completado = true
}

// Metodo para editar tarea
func (l *ListaTareas) editarTarea(index int, t Tarea) {
	l.tareas[index] = t
}

// Metodo para eliminar tarea
func (l *ListaTareas) eliminarTarea(index int) {
	l.tareas = append(l.tareas[:index], l.tareas[index+1:]...)
}

func main() {
	//instancia de lista de tareas
	list := ListaTareas{}

	//Menu de navegacion e instancia de bufio

	leer := bufio.NewReader(os.Stdin)

	for {
		var opcion int
		fmt.Println("Seleccione una opcion:")
		fmt.Println("1. Agregar una tarea")
		fmt.Println("2. Marcar tarea como completada")
		fmt.Println("3. Editar tarea")
		fmt.Println("4. Eliminar tarea")
		fmt.Println("5. Salir")
		fmt.Scanln(&opcion)

		switch opcion {
		case 1:
			var t Tarea
			fmt.Println("Ingrese el nombre de la tarea:")
			t.nombre, _ = leer.ReadString('\n')
			fmt.Println("Ingrese la descripcion de la tarea:")
			t.desc, _ = leer.ReadString('\n')
			t.completado = false
			list.agregarTarea(t)
		case 2:
			var index int
			fmt.Print("Ingrese el indice de la tarea que desea marcar como completada: ")
			fmt.Scanln(&index)
			list.marcarCompletado(index)
		case 3:
			var index int
			var t Tarea
			fmt.Print("Ingrese el indice de la tarea que ∫desea editar: ")
			fmt.Scanln(&index)
			fmt.Println("Ingrese el nuevo nombre de la tarea:")
			t.nombre, _ = leer.ReadString('\n')
			fmt.Println("Ingrese la nueva descripcion de la tarea:")
			t.desc, _ = leer.ReadString('\n')
			t.completado = false
			list.editarTarea(index, t)

		case 4:
			var index int
			fmt.Print("Ingrese el indice de la tarea que desea eliminar: ")
			fmt.Scanln(&index)
			list.eliminarTarea(index)

		case 5:
			fmt.Println("Saliendo...")
			return
		default:
			fmt.Println("Opcion no valida, intente de nuevo.")
		}

		//Listar todas las tareas
		fmt.Println("Listas de tareas")
		fmt.Println("======================================")
		for i, t := range list.tareas {
			fmt.Printf("%d. %s - %s - Completado: %t\n", i, t.nombre, t.desc, t.completado)
		}
		fmt.Println("======================================")
	}
}

/*
func mainFirst() {
	var a = [...]int{1, 2, 3, 4, 5}

	a[0] = 10

	for i := 0; i < len(a); i++ {
		fmt.Println(a[i])
	}

	for index, value := range a {
		fmt.Printf("Index: %d, Value: %d\n", index, value)
	}

	//matriz bidimensional

	var matriz = [5][5]int{
		{1, 2, 3, 4, 5},
		{6, 7, 8, 9, 10},
		{11, 12, 13, 14, 15},
		{16, 17, 18, 19, 20},
		{21, 22, 23, 24, 25},
	}

	for i := range len(matriz) {
		for j := 0; j < len(matriz[i]); j++ {
			fmt.Printf("m[%d][%d] = %d\n", i, j, matriz[i][j])
		}
	}

	//rebanadas -slices

	diasSemana := []string{"Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado", "Domingo"}

	diaRebanada := diasSemana[1:4]
	fmt.Println(diaRebanada)
	// para agregar elementos en una rebanada
	diaRebanada = append(diaRebanada, "Domingo")

	//para quitar elementos
	diaRebanada = append(diaRebanada[:1], diaRebanada[2:]...)
	fmt.Println(diaRebanada)

	fmt.Println(diasSemana)
} */
