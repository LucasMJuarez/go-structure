# Uso de Punteros en Métodos de Go

## ¿Por qué usar punteros en los métodos?

En Go, se usan punteros en los métodos principalmente por dos razones:

1. **Modificar el valor del receptor:**  
   Si un método recibe un puntero (por ejemplo, `func (t *Todo) MarcarCompleto()`), puede modificar los campos del struct original. Si usas un receptor por valor (sin puntero), el método trabaja sobre una copia y los cambios no afectan al original.

2. **Eficiencia:**  
   Pasar un puntero es más eficiente que copiar structs grandes, ya que solo se pasa la dirección de memoria, no todos los datos.

## Ejemplo práctico con el código de ListaTareas

En el struct `ListaTareas`, los métodos como `agregarTarea`, `marcarCompletado`, `editarTarea` y `eliminarTarea` usan un receptor con puntero:

```go
func (l *ListaTareas) agregarTarea(t Tarea) { ... }
```

Esto es necesario porque estos métodos modifican el contenido de la lista (`l.tareas`). Si usaran un receptor por valor (`func (l ListaTareas) ...`), trabajarían sobre una copia y los cambios no afectarían a la lista original.

### Ejemplo específico:

```go
func (l *ListaTareas) marcarCompletado(index int) {
    l.tareas[index].completado = true
}
```

Este método modifica el estado de la tarea en la lista original, gracias al uso del puntero.

## Regla general:

- **Usa punteros** si el método debe modificar el struct o si el struct es grande.
- **Usa valor** si solo necesitas leer datos y el struct es pequeño.
