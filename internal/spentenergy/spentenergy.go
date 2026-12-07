package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// WalkingSpentCalories принимает:
// steps int - количество шагов
// weight, height float64 - вес(кг.) и рост(м.) пользователя
// duration time.Duration - продолжительность ходьбы
// И возвращает два значения:
// float64 - количество калорий, потраченных при ходьбе
// error - ошибку, если входные параметры некорректны
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	result := (weight * meanSpeed * durationMin) / minInH
	result = result * walkingCaloriesCoefficient
	return result, nil
}

// RunningSpentCalories принимает:
// steps int - количество шагов
// weight, height float64 - вес(кг.) и рост(м.) пользователя
// duration time.Duration - продолжительность ходьбы
// И возвращает два значения:
// float64 - количество калорий, потраченных при ходьбе
// error - ошибку, если входные параметры некорректны
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("некорректные входные параметры")
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	durationMin := duration.Minutes()
	result := (weight * meanSpeed * durationMin) / minInH
	return result, nil
}

// MeanSpeed принимает:
// steps int - количество шагов
// height float64 - рост(м.) пользователя
// duration - продолжительность активности
// возвращает:
// float64 - среднюю скорость
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	result := distance / duration.Hours()
	return result
}

// Distance принимает:
// steps int - количество шагов
// height float64 - рост(м.) пользователя
// возвращает:
// float64 - дистанцию в километрах
func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	result := float64(steps) * stepLength / mInKm
	return result
}
