package main

import (
	"errors"
)

// Process representa un único proceso en el sistema.
type Process struct {
	ProcessID string
	// TODO()
}

// ProcessQueueItem representa un segmento de ejecución de un proceso.
type ProcessQueueItem struct {
	Process   Process
	StartTime int
	EndTime   int
}

// RoundRobinInput contiene los parámetros para la simulación.
type RoundRobinInput struct {
	QuantumTime       int
	ContextSwitchTime int
	Processes         []Process
}

// RoundRobinOutput contiene los resultados de la simulación.
type RoundRobinOutput struct {
	ProcessingQueue       []ProcessQueueItem
	AverageTurnaroundTime float64
	AverageWaitingTime    float64
	AverageResponseTime   float64
}

// RoundRobin implementa el algoritmo de planificación de CPU Round Robin.
func RoundRobin(input RoundRobinInput) (RoundRobinOutput, error) {
	// TODO: Implementa el algoritmo RoundRobin, devolviendo la salida en formato RoundRobinOutput.
	// Si el quantumTime es inválido, devuelve un error.
	return RoundRobinOutput{}, errors.New("algoritmo no implementado")
}
