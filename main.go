package main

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
