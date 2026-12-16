package spentenergy

// Пакет spentenergy будет отвечать за расчёты: 
// среднюю скорость, 
// пройденную дистанцию 
// и потраченную энергию при беге или ходьбе.
// Функции для расчёта потраченных калорий при ходьбе, беге, 
// а также функции для расчёта средней скорости и дистанции. 
// Функции этого пакета будут использоваться в других пакетах,
// поэтому они должны быть *экспортируемыми*.

import (
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
}
