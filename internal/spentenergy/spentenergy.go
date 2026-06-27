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
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, errors.New("value must be positive")
	}
	speed := MeanSpeed(steps, height, duration)
	longMin := duration.Minutes()
	firstCalorie := (weight * speed * longMin) / float64(minInH)
	calorie := firstCalorie * walkingCaloriesCoefficient
	return calorie, nil

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0.0, errors.New("value must be positive")
	}
	speed := MeanSpeed(steps, height, duration)
	longMin := duration.Minutes()
	calorie := (weight * speed * longMin) / float64(minInH)
	return calorie, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps < 0 || duration <= 0 {
		return 0.0
	}
	dist := Distance(steps, height)
	hours := duration.Hours()
	return dist / hours
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLong := height * stepLengthCoefficient
	distMetr := float64(steps) * stepLong
	return distMetr / float64(mInKm)
}
