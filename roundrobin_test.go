package main

import (
	"math"
	"testing"
)

// Helper para comparar floats con una pequeña tolerancia
func floatEquals(a, b float64) bool {
	const tolerance = 1e-9
	return math.Abs(a-b) < tolerance
}

func TestSingleProcessFitsInOneQuantum(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 5, ContextSwitchTime: 1,
		Processes: []Process{{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 3, RemainingTime: 3}},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}

	if !floatEquals(output.AverageTurnaroundTime, 3.0) {
		t.Errorf("Se esperaba AverageTurnaroundTime de 3.0, pero se obtuvo %.2f", output.AverageTurnaroundTime)
	}
	if !floatEquals(output.AverageWaitingTime, 0.0) {
		t.Errorf("Se esperaba AverageWaitingTime de 0.0, pero se obtuvo %.2f", output.AverageWaitingTime)
	}
}

func TestSingleProcessNeedsMultipleQuantums(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 2, ContextSwitchTime: 1,
		Processes: []Process{{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 5, RemainingTime: 5}},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}

	if !floatEquals(output.AverageTurnaroundTime, 7.0) {
		t.Errorf("Se esperaba AverageTurnaroundTime de 7.0, pero se obtuvo %.2f", output.AverageTurnaroundTime)
	}
	if !floatEquals(output.AverageWaitingTime, 2.0) {
		t.Errorf("Se esperaba AverageWaitingTime de 2.0, pero se obtuvo %.2f", output.AverageWaitingTime)
	}
}

func TestProcessesArrivingLater(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 3, ContextSwitchTime: 1,
		Processes: []Process{
			{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 5, RemainingTime: 5},
			{ProcessID: "p2", ArrivalTime: 4, ProcessingTime: 4, RemainingTime: 4},
		},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}

	if len(output.ProcessingQueue) < 3 {
		t.Errorf("Se esperaban al menos 3 segmentos de procesamiento, pero se obtuvieron %d", len(output.ProcessingQueue))
	}
}

func TestQuantumLargerThanAllProcessingTimes(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 10, ContextSwitchTime: 1,
		Processes: []Process{
			{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 3, RemainingTime: 3},
			{ProcessID: "p2", ArrivalTime: 1, ProcessingTime: 4, RemainingTime: 4},
		},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}

	if len(output.ProcessingQueue) != 2 {
		t.Errorf("Se esperaban 2 segmentos de procesamiento, pero se obtuvieron %d", len(output.ProcessingQueue))
	}
}

func TestHighContextSwitchOverhead(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 2, ContextSwitchTime: 5,
		Processes: []Process{
			{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 4, RemainingTime: 4},
			{ProcessID: "p2", ArrivalTime: 0, ProcessingTime: 4, RemainingTime: 4},
		},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}

	var maxEndTime int
	for _, item := range output.ProcessingQueue {
		if item.EndTime > maxEndTime {
			maxEndTime = item.EndTime
		}
	}

	if maxEndTime < 20 {
		t.Errorf("Se esperaba que el tiempo total fuera > 20 debido al overhead, pero fue %d", maxEndTime)
	}
}

func TestZeroQuantumInvalidInput(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 0, ContextSwitchTime: 1,
		Processes: []Process{{ProcessID: "p1", ArrivalTime: 0, ProcessingTime: 5, RemainingTime: 5}},
	}
	_, err := RoundRobin(input)
	if err == nil {
		t.Fatal("Se esperaba un error para quantum <= 0, pero no se obtuvo ninguno.")
	}
}

func TestNoProcesses(t *testing.T) {
	input := RoundRobinInput{
		QuantumTime: 2, ContextSwitchTime: 1,
		Processes: []Process{},
	}
	output, err := RoundRobin(input)
	if err != nil {
		t.Fatalf("No se esperaba un error para una lista vacía de procesos, pero se obtuvo: %v", err)
	}

	if len(output.ProcessingQueue) != 0 {
		t.Errorf("La cola de procesamiento debería estar vacía, pero tiene %d elementos", len(output.ProcessingQueue))
	}
	if !floatEquals(output.AverageTurnaroundTime, 0.0) {
		t.Errorf("Se esperaba AverageTurnaroundTime de 0.0, pero se obtuvo %.2f", output.AverageTurnaroundTime)
	}
}
