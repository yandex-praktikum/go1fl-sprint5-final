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
	"fmt"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)


// Функция проверяет входные параметры для расчёта калорий.
func validate(steps int, weight, height float64, duration time.Duration) error {
    switch {
    case steps <= 0:
        return fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
    case weight <= 0:
        return fmt.Errorf("вес должен быть больше нуля, получено %.2f", weight)
    case height <= 0:
        return fmt.Errorf("рост должен быть больше нуля, получено %.2f", height)
    case duration <= 0:
        return fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
    }
    return nil
}

// Функция возвращает количество калорий, потраченных при ходьбе.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}

	speed := MeanSpeed(steps, height, duration)
	calories := ( weight * speed * duration.Minutes() ) / minInH

	return calories * walkingCaloriesCoefficient, nil
}

// Функция возвращает количество калорий, потраченных при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if err := validate(steps, weight, height, duration); err != nil {
		return 0, err
	}

	speed := MeanSpeed(steps, height, duration)
	calories := ( weight * speed * duration.Minutes() ) / minInH

	return calories, nil
}

// Функция принимает количество шагов steps, рост пользователя height
// и продолжительность активности duration и возвращает среднюю скорость.
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 || steps < 0 {
		return 0
	}
	return Distance(steps, height) / duration.Hours()
}

// Функция принимает количество шагов и рост пользователя в метрах, 
// а возвращает дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}
