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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("The number of steps must be greater than 0")
	}
	if weight <= 0 || height <= 0 {
		return 0, errors.New("Height or weight cannot be negative/0.")
	}
	if duration <= 0 {
		return 0, errors.New("Time cannot be negative/0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	kKal := (weight * averageSpeed * duration.Minutes()) / minInH

	walkKal := kKal * walkingCaloriesCoefficient
	return walkKal, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps <= 0 {
		return 0, errors.New("The number of steps must be greater than 0")
	}
	if weight <= 0 || height <= 0 {
		return 0, errors.New("Height or weight cannot be negative.")
	}
	if duration <= 0 {
		return 0, errors.New("Time cannot be negative/0")
	}

	averageSpeed := MeanSpeed(steps, height, duration)

	kKal := (weight * averageSpeed * duration.Minutes()) / minInH

	return kKal, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 || steps <= 0 || height <= 0 {
		return 0
	}

	dist := Distance(steps, height)

	return dist / duration.Hours()
}

func Distance(steps int, height float64) float64 {

	if steps <= 0 || height <= 0 {
		return 0
	}

	return ((height * stepLengthCoefficient) * float64(steps)) / mInKm
}
