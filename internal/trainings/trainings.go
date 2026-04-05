// Package trainings предоставляет функционал для работы с данными о тренировках.
//
// Пакет содержит структуру Training и методы для:
//   - парсинга строки с данными о тренировке (количество шагов, тип тренировки, длительность),
//   - формирования информационной строки с результатами тренировки (дистанция, скорость, калории).
//
// Структура Training включает в себя личные данные пользователя (имя, вес, рост)
// через встраивание структуры personaldata.Personal.
package trainings

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// Training содержит все необходимые данные о тренировке пользователя.
//
// Содержит информацию о:
//   - количестве шагов (Steps),
//   - типе тренировки: "Ходьба" или "Бег" (TrainingType),
//   - длительности тренировки (Duration),
//   - личных данных пользователя (Personal) — имя, вес, рост.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными и записывает данные в соответствующие поля структуры Training.
//
// Принимает строку с данными формата "3456,Ходьба,3h00m", которая содержит:
//   - количество шагов, вид активности и продолжительность активности.
//
// Возвращает ошибку, если:
//   - строка имеет неверный формат,
//   - количество шагов не является числом,
//   - количество шагов меньше или равно нулю,
//   - продолжительность имеет неверный формат,
//   - продолжительность меньше или равна нулю.
func (t *Training) Parse(datastring string) (err error) {
	convData := strings.Split(datastring, ",")
	if len(convData) != 3 {
		return fmt.Errorf("invalid format: expected 'steps,activity,duration', got %d parts", len(convData))
	}

	steps, err := strconv.Atoi(convData[0])
	if err != nil {
		return fmt.Errorf("failed to convert number of steps '%s': %w", convData[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps must be positive, got %d", steps)
	}
	t.Steps = steps

	t.TrainingType = convData[1]

	duration, err := time.ParseDuration(convData[2])
	if err != nil {
		return fmt.Errorf("failed to parse duration '%s': %w", convData[2], err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got %v", duration)
	}
	t.Duration = duration
	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке, исходя из того, какой тип тренировки был передан.
//
// На основе данных структуры Training вычисляет:
//   - пройденную дистанцию,
//   - среднюю скорость,
//   - количество потраченных калорий (в зависимости от типа тренировки).
//
// Пример возвращаемой строки:
//
//	Тип тренировки: Бег
//	Длительность: 0.75 ч.
//	Дистанция: 10.00 км.
//	Скорость: 13.34 км/ч
//	Сожгли калорий: 18621.75
//
// Возвращает ошибку, если:
//   - неизвестный тип тренировки,
//   - возникла ошибка при расчёте калорий.
func (t Training) ActionInfo() (string, error) {
	var distanceKm, avgSpeed, calSpent float64
	var err error

	distanceKm = spentenergy.Distance(t.Steps, t.Height)
	avgSpeed = spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	switch t.TrainingType {
	case "Ходьба":
		calSpent, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	case "Бег":
		calSpent, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			log.Println(err)
			return "", err
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distanceKm,
		avgSpeed,
		calSpent)
	return result, nil
}
