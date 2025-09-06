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

var (
	ErrorWrongSteps  = errors.New("неверное количество шагов")
	ErrorWrongTime   = errors.New("неверный формат времени")
	ErrorWrongWeight = errors.New("неверный вес")
	ErrorWrongHeight = errors.New("неверный рост")
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrorWrongSteps
	}
	if height <= 0 {
		return 0, ErrorWrongHeight
	}
	if weight <= 0 {
		return 0, ErrorWrongWeight
	}
	if duration <= 0 {
		return 0, ErrorWrongTime
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	runningSpentCalories := (weight * meanSpeed * duration.Minutes()) / minInH
	walkingSpentCalories := runningSpentCalories * walkingCaloriesCoefficient
	return walkingSpentCalories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, ErrorWrongSteps
	}
	if weight <= 0 {
		return 0, ErrorWrongWeight
	}
	if duration <= 0 {
		return 0, ErrorWrongTime
	}
	if height <= 0 {
		return 0, ErrorWrongHeight
	}
	meanSpeed := MeanSpeed(steps, height, duration)
	runningSpentCalories := (weight * meanSpeed * duration.Minutes()) / minInH
	return runningSpentCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	meanSpeed := distance / duration.Hours()
	return meanSpeed
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distance := float64(steps) * stepLength / mInKm
	return distance
}
