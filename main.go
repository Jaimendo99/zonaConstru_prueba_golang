package main

import "fmt"

func main() {
	// Lista de procesos de ejemplo para la ejecución principal
	processList := []Process{
		{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 10, RemainingTime: 10},
		{ProcessID: "p2", ArrivalTime: 1, ProcessingTime: 8, RemainingTime: 8},
		{ProcessID: "p3", ArrivalTime: 2, ProcessingTime: 12, RemainingTime: 12},
		{ProcessID: "p4", ArrivalTime: 3, ProcessingTime: 6, RemainingTime: 6},
		{ProcessID: "p5", ArrivalTime: 4, ProcessingTime: 15, RemainingTime: 15},
	}

	input := RoundRobinInput{
		QuantumTime:       4,
		ContextSwitchTime: 1,
		Processes:         processList,
	}

	output, err := RoundRobin(input)
	if err != nil {
		fmt.Printf("Error ejecutando el algoritmo: %v\n", err)
		return
	}

	fmt.Printf("Resultados de la simulación Round Robin:\n")
	fmt.Printf(" - Tiempo de Retorno Promedio: %.2f\n", output.AverageTurnaroundTime)
	fmt.Printf(" - Tiempo de Espera Promedio: %.2f\n", output.AverageWaitingTime)
	fmt.Printf(" - Tiempo de Respuesta Promedio: %.2f\n", output.AverageResponseTime)
	fmt.Println(" - Cola de Procesamiento:")
	for _, item := range output.ProcessingQueue {
		fmt.Printf("   - Proceso: %s, Inicio: %d, Fin: %d\n", item.Process.ProcessID, item.StartTime, item.EndTime)
	}
}
