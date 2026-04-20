package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

var LengthDontRequire = errors.New("Строка не соответствует требованиям")
var CountStepsDontRequire = errors.New("Количество шагов не соответствует требованиям")
var WeightDontRequire = errors.New("Вес не соответствует требованиям")
var HeightDontRequire = errors.New("Рост шагов не соответствует требованиям")
var UncorrectTypeTrainning = errors.New("неизвестный тип тренировки")
var TimeDontRequire = errors.New("Время не соответствует требованиям")

func parseTraining(data string) (int, string, time.Duration, error) {
	d := strings.Split(data, ",")
	if len(d) != 3 {
		return 0, "", 0, LengthDontRequire
	}
	CountSteps, err := strconv.Atoi(d[0])
	if err != nil {
		return 0, "", 0, err
	}
	if CountSteps <= 0 {
		return 0, "", 0, CountStepsDontRequire
	}
	t, err := time.ParseDuration(d[2])
	if err != nil {
		return 0, "", 0, err
	}
	if t <= 0 {
		return 0, "", 0, CountStepsDontRequire
	}
	return CountSteps, d[1], t, nil
}

func distance(steps int, height float64) float64 {
	return (stepLengthCoefficient * height * float64(steps)) / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	dist := distance(steps, height)
	totalTime := duration.Hours()
	AvgSpeed := dist / totalTime
	return AvgSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	CountSteps, activity, t, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	if CountSteps <= 0 {
		return "", CountStepsDontRequire
	}
	if weight <= 0 {
		return "", WeightDontRequire
	}
	if height <= 0 {
		return "", HeightDontRequire
	}
	if t <= 0 {
		return "", LengthDontRequire
	}

	dist := distance(CountSteps, height)
	speed := meanSpeed(CountSteps, height, t)

	var spentCalories float64
	switch activity {
	case "Бег":
		spentCalories, err = RunningSpentCalories(CountSteps, weight, height, t)
		if err != nil {
			return "", err
		}
	case "Ходьба":
		spentCalories, err = WalkingSpentCalories(CountSteps, weight, height, t)
		if err != nil {
			return "", err
		}
	default:
		return "", UncorrectTypeTrainning
	}
	hours := float64(t.Hours())
	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", activity, hours, dist, speed, spentCalories)
	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, CountStepsDontRequire
	}
	if weight <= 0 {
		return 0, WeightDontRequire
	}
	if height <= 0 {
		return 0, HeightDontRequire
	}
	if duration <= 0 {
		return 0, TimeDontRequire
	}

	speed := meanSpeed(steps, height, duration)
	minute := duration.Minutes()
	calories := weight * speed * minute / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, CountStepsDontRequire
	}
	if weight <= 0 {
		return 0, WeightDontRequire
	}
	if height <= 0 {
		return 0, HeightDontRequire
	}

	speed := meanSpeed(steps, height, duration)
	minute := duration.Minutes()

	spentCalories := weight * speed * minute

	spentCalories /= minInH

	spentCalories *= walkingCaloriesCoefficient

	return spentCalories, nil
}
