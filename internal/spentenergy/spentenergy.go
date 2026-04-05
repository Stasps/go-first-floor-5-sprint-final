// Package spentenergy реализует расчёт энергозатрат при физической активности.
//
// Содержит функции:
//   - WalkingSpentCalories — расчёт калорий, потраченных при ходьбе
//   - RunningSpentCalories — расчёт калорий, потраченных при беге
//   - MeanSpeed — расчёт средней скорости на основе дистанции и времени
//   - Distance — расчёт пройденной дистанции на основе количества шагов и роста
//
// Функции этого пакета будут использоваться в других пакетах, поэтому они экспортируемые.
package spentenergy

import (
	"fmt"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

// Distance — функция расчёта пройденной дистанции.
//
// Принимает:
//   - steps int - количество шагов
//   - height float64 - рост пользователя в метрах
//
// Возвращает: float64 - дистанцию в километрах.
func Distance(steps int, height float64) float64 {
	if steps <= 0 {
		return 0 // Если шагов 0, то и вычислений делать не нужно
	}
	stepLength := height * stepLengthCoefficient
	distanceKm := float64(steps) * stepLength / mInKm
	return distanceKm
}

// MeanSpeed - функция для расчёта средней скорости.
//
// Принимает:
//   - steps int - количество шагов
//   - height float64 - рост пользователя в метрах
//   - duration time.Duration - продолжительность активности
//
// Возвращает: float64 - среднюю скорость (км\ч)
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceKm := Distance(steps, height)
	avgSpeed := distanceKm / duration.Hours() // км/ч
	return avgSpeed
}

// RunningSpentCalories - функция расчёта затраченных каллорий при беге.
//
// Принимает:
//   - steps int — количество шагов.
//   - weight, height float64 — вес(кг.) и рост(м.) пользователя.
//   - duration time.Duration — продолжительность бега.
//
// Возвращает:
//   - float64 — количество калорий, потраченных при беге.
//   - error — ошибку, если входные параметры некорректны.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0, got %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than 0, got %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0, got %v", duration)
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInHours := duration.Hours() // АЛЬТЕРНАТИВНОЕ РЕШЕНИЕ: используем часы вместо минут для упрощения расчёта
	calSpent := weight * avgSpeed * durationInHours
	return calSpent, nil
}

// WalkingSpentCalories - функция расчёта затраченных каллорий при ходьбе.
//
// Принимает:
//   - steps int — количество шагов.
//   - weight, height float64 — вес(кг.) и рост(м.) пользователя.
//   - duration time.Duration — продолжительность ходьбы.
//
// Возвращает:
//   - float64 — количество калорий, потраченных при ходьбе.
//   - error — ошибку, если входные параметры некорректны.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0, got %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("height must be greater than 0, got %.2f", height)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("duration must be greater than 0, got %v", duration)
	}
	avgSpeed := MeanSpeed(steps, height, duration)
	durationInHours := duration.Hours() // АЛЬТЕРНАТИВНОЕ РЕШЕНИЕ: используем часы вместо минут для упрощения расчёта
	calSpent := weight * avgSpeed * durationInHours
	return calSpent * walkingCaloriesCoefficient, nil
}
