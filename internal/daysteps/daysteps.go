// Package daysteps предоставляет функционал для парсинга строки с данными о прогулках и формирования строки с информацией о них.
//
// Пакет содержит структуру DaySteps и методы для:
//   - парсинга строки с данными о прогулке (количество шагов, длительность),
//   - формирования информационной строки с результатами прогулки (дистанция, калории).
//
// Структура DaySteps включает в себя личные данные пользователя (имя, вес, рост)
// через встраивание структуры personaldata.Personal.
package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

// DaySteps содержит все необходимые данные о дневных прогулках:
//   - количестве шагов (Steps),
//   - длительности прогулки (Duration),
//   - личных данных пользователя (Personal) — имя, вес, рост.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse парсит строку с данными о прогулке и сохраняет их в структуру DaySteps.
//
// Принимает строку с данными формата "3456,3h00m", которая содержит:
//   - количество шагов, продолжительность активности.
//
// Возвращает ошибку, если:
//   - строка имеет неверный формат,
//   - количество шагов не является числом,
//   - количество шагов меньше или равно нулю,
//   - продолжительность имеет неверный формат,
//   - продолжительность меньше или равна нулю.
func (ds *DaySteps) Parse(datastring string) (err error) {
	convData := strings.Split(datastring, ",")
	if len(convData) != 2 {
		return fmt.Errorf("invalid format: expected 'steps,duration', got %d parts", len(convData))
	}

	steps, err := strconv.Atoi(convData[0])
	if err != nil {
		return fmt.Errorf("failed to convert number of steps '%s': %w", convData[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps must be positive, got %d", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(convData[1])
	if err != nil {
		return fmt.Errorf("failed to parse duration '%s': %w", convData[1], err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got %v", duration)
	}
	ds.Duration = duration
	return nil
}

// ActionInfo формирует строку с информацией о прогулке.
//
// На основе данных структуры DaySteps вычисляет:
//   - пройденную дистанцию,
//   - количество потраченных калорий.
//
// Возвращает строку в формате:
//
//	Количество шагов: 792.
//	Дистанция составила 0.51 км.
//	Вы сожгли 221.33 ккал.
//
// Возвращает ошибку, если возникла ошибка при расчёте калорий.
func (ds DaySteps) ActionInfo() (string, error) {
	if ds.Steps <= 0 { //По заданию это не требуется
		return "", fmt.Errorf("number of steps must be positive, got %d", ds.Steps)
	}

	distanceKm := spentenergy.Distance(ds.Steps, ds.Height)

	calSpent, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distanceKm,
		calSpent), nil
}
