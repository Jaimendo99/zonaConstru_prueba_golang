# Introducción a Go para Desarrolladores Experimentados

Este documento proporciona una introducción concisa al lenguaje de programación Go (Golang). Está diseñado para desarrolladores de software familiarizados con lenguajes como Java, C#, Kotlin, JavaScript o Python. El objetivo es equiparlo con el conocimiento fundamental requerido para implementar el ejercicio de programación proporcionado.

## 1. Conceptos Fundamentales

Go es un lenguaje de programación de tipado estático y compilado, diseñado en Google. Sus principales características son la simplicidad, la eficiencia y un soporte robusto para la concurrencia.

-   **Simplicidad:** Go tiene una sintaxis pequeña y limpia, lo que facilita su aprendizaje y lectura.
-   **Compilado:** El código Go se compila directamente a código máquina, resultando en binarios rápidos y sin dependencias de un entorno de ejecución (como una JVM o un intérprete).
-   **Manejo de Errores Explícito:** Go no tiene excepciones. Las funciones que pueden fallar devuelven un valor de tipo `error` como su último valor de retorno.

## 2. Sintaxis Básica

### Variables
Las variables se pueden declarar de varias formas. Go utiliza inferencia de tipos con el operador `:=`.

```go
// Declaración larga con tipo explícito
var PI float64 = 3.14159

// Declaración corta (la más común dentro de funciones)
// El tipo es inferido automáticamente
mensaje := "Hola, Mundo!"

// Declaración de una variable sin inicializar (se inicializa a su "valor cero")
var contador int // El valor cero para int es 0

// Las constantes se declaran con 'const'
constStatusOK = 200
```

### Funciones
Las funciones se declaran con la palabra clave `func`. Go soporta el retorno de múltiples valores, un patrón muy común para devolver un resultado y un error.

```go
// Una función que toma dos enteros y devuelve su suma
func sumar(a int, b int) int {
    return a + b
}

// Las funciones pueden devolver múltiples valores
func dividir(a, b float64) (float64, error) {
    if b == 0 {
        // errors.New crea un nuevo valor de error
        return 0, errors.New("no se puede dividir por cero")
    }
    return a / b, nil // 'nil' es el equivalente a 'null' para errores, punteros, etc.
}

// Uso de la función que devuelve un error
resultado, err := dividir(10.0, 2.0)
if err != nil {
    // Manejar el error
    fmt.Println("Ocurrió un error:", err)
} else {
    fmt.Println("El resultado es:", resultado)
}
```

## 3. Estructuras de Datos

### Structs
Un `struct` es una colección de campos con tipo. Es el equivalente de Go a una `class` o `data class` para agrupar datos.

```go
// Definición de un struct
type Usuario struct {
    ID    int
    Nombre string
    Email string
}

// Creación de una instancia de un struct
usuario1 := Usuario{
    ID:    1,
    Nombre: "Alice",
    Email: "alice@example.com",
}

// Acceso a los campos
fmt.Println(usuario1.Nombre) // Imprime "Alice"
```

### Slices
Un `slice` es la estructura de datos más común en Go para secuencias de longitud variable. Es una vista flexible y potente sobre un array subyacente.

```go
// Crear un slice de strings
nombres := []string{"Alice", "Bob", "Charlie"}

// Añadir un elemento (append devuelve un nuevo slice)
nombres = append(nombres, "David")

// Iterar sobre un slice con un bucle 'for...range'
for indice, nombre := range nombres {
    fmt.Printf("Índice: %d, Nombre: %s\n", indice, nombre)
}

// Un slice puede usarse como una cola (Queue)
var cola []int
cola = append(cola, 10) // Enqueue
cola = append(cola, 20)
elemento := cola[0]     // Peek
cola = cola[1:]         // Dequeue
```

### Maps
Un `map` es una colección de pares clave-valor, similar a un diccionario o hash map.

```go
// Crear un map de string a int
edades := make(map[string]int)

edades["Alice"] = 30
edades["Bob"] = 25

// Obtener un valor
edadAlice := edades["Alice"]

// Eliminar una entrada
delete(edades, "Bob")
```

## 4. Flujo de Control

### Condicionales
La sintaxis de `if-else` es estándar. No se usan paréntesis alrededor de la condición.

```go
if edad >= 18 {
    fmt.Println("Es mayor de edad")
} else {
    fmt.Println("Es menor de edad")
}
```

### Bucles
Go solo tiene una construcción de bucle: `for`. Puede usarse de varias maneras.

```go
// Como un 'for' tradicional
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// Como un 'while'
suma := 1
for suma < 100 {
    suma += suma
}

// Bucle infinito
for {
    // ...
    break // Salir del bucle
}
```

### Switch
El `switch` de Go es muy flexible. No requiere `break` al final de cada caso.

```go
codigo := 200
switch codigo {
case 200:
    fmt.Println("OK")
case 404:
    fmt.Println("No Encontrado")
default:
    fmt.Println("Código Desconocido")
}
```

Esta guía cubre las características esenciales de Go que necesitará. Buena suerte con el ejercicio.
