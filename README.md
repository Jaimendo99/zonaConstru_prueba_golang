# Ejercicio de Programación: Algoritmo Round Robin (Go)

Bienvenido al ejercicio de programación. El objetivo de esta prueba es implementar el algoritmo de planificación de procesos **Round Robin** en Go. Deberás completar la lógica de una función para que pase una serie de pruebas unitarias que validan su correcto funcionamiento.

## Descripción del Problema

El algoritmo Round Robin es un método de planificación de procesos utilizado en sistemas operativos. Asigna a cada proceso una pequeña porción de tiempo de CPU, llamada *quantum*. Cuando el quantum de un proceso expira, este es pausado y movido al final de la cola de procesos listos, y el planificador selecciona el siguiente proceso en la cola.

Para una explicación teórica detallada del algoritmo, sus características y cómo se calculan sus métricas (tiempo de retorno, tiempo de espera, etc.), por favor consulta el documento **`Planificación_Round-robin.pdf`** incluido en este repositorio.

## Prerrequisitos

Para completar este ejercicio, necesitarás tener instalado lo siguiente en tu sistema:
*   **Go (versión 1.18 o superior)**.
*   Git para clonar el repositorio.
*   (Opcional pero recomendado) Un editor de código como [Visual Studio Code](https://code.visualstudio.com/) con la extensión oficial de Go o un IDE como [GoLand](https://www.jetbrains.com/go/).

## Instrucciones

Sigue estos pasos para configurar el proyecto y comenzar a trabajar.

### 1. Clonar el Repositorio
Abre una terminal y clona este repositorio en tu máquina local:
```bash
git clone  https://github.com/Jaimendo99/zonaConstru_prueba_golang
cd zonaConstru_prueba_golang
```

### 2. Descargar Dependencias
Go maneja las dependencias a través de módulos. Ejecuta el siguiente comando para asegurar que todo esté sincronizado (aunque para este proyecto no hay dependencias externas):
```bash
go mod tidy
```

### 3. Estructura del Proyecto
Los archivos más importantes para este ejercicio son:
*   `roundrobin.go`: Contiene la función `RoundRobin` que debes implementar. **Busca el comentario `TODO(...)`**. También define las estructuras de datos (`structs`) necesarias.
*   `roundrobin_test.go`: Contiene la suite de pruebas unitarias que tu implementación debe pasar. No necesitas modificar este archivo.
*   `go-docs.md`: Una guía de referencia rápida de Go para desarrolladores con experiencia en otros lenguajes.
*   `Planificación_Round-robin.pdf`: Documento con la explicación teórica del algoritmo.

### 4. Implementar la Solución
Tu tarea es completar la lógica dentro de la función `RoundRobin` en el archivo `roundrobin.go`. La función recibe una estructura `RoundRobinInput` y debe devolver una `RoundRobinOutput` y un `error`.

## Cómo Ejecutar el Proyecto

Puedes ejecutar el programa principal para ver una salida de ejemplo o ejecutar las pruebas para validar tu solución.

### Ejecutar el Programa Principal
El archivo `main.go` contiene una función `main` que ejecuta el algoritmo con una lista de procesos de ejemplo e imprime el resultado en la consola.

**Desde la terminal:**
```bash
go run .
```

**Desde el IDE:**
La mayoría de los editores con soporte para Go te permitirán ejecutar la función `main` directamente (usualmente con un icono de "play" ▶️).

### Ejecutar las Pruebas
Hemos proporcionado una suite de pruebas unitarias para validar tu implementación contra varios casos, incluyendo casos borde.

**Desde la terminal:**
```bash
# Ejecuta todas las pruebas
go test

# Ejecuta las pruebas con más detalles (verbose)
go test -v
```
Una ejecución exitosa mostrará `PASS` al final. Si alguna prueba falla, se mostrará `FAIL` junto con un informe detallado del error.

**Desde el IDE:**
Puedes hacer clic derecho sobre el archivo `roundrobin_test.go` y seleccionar la opción para ejecutar las pruebas. También puedes ejecutar pruebas individuales desde el editor.

## Objetivo Final
El objetivo es implementar el algoritmo de tal manera que **todas las pruebas** en `roundrobin_test.go` se ejecuten exitosamente (`PASS`).
