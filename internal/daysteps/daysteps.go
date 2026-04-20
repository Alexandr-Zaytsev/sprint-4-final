package daysteps

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

var LengthDontRequire = errors.New("Строка не соответствует требованиям")
var CountStepsDontRequire = errors.New("Кол-во шагов не соответствует требованиям")
var TimeDontRequire = errors.New("Время не соответствует требованиям")

func parsePackage(data string) (int, time.Duration, error) {
	d := strings.Split(data, ",")
	if len(d) != 2 {
		log.Println(LengthDontRequire)
		return 0, 0, LengthDontRequire
	}
	CountSteps, err := strconv.Atoi(d[0])
	if err != nil {
		return 0, 0, err
	}
	if CountSteps <= 0 {
		log.Println(CountStepsDontRequire)
		return 0, 0, CountStepsDontRequire
	}

	t, err := time.ParseDuration(d[1])
	if err != nil {
		return 0, 0, err
	}
	if t <= 0 {
		log.Println(TimeDontRequire)
		return 0, 0, TimeDontRequire
	}
	return CountSteps, t, nil
}

func DayActionInfo(data string, weight, height float64) string {
	CountSteps, t, err := parsePackage(data)
	if err != nil {
		return ""
	}
	if CountSteps <= 0 {
		return ""
	}
	distance := float64(CountSteps) * stepLength
	distance /= mInKm

	calories, err := spentcalories.WalkingSpentCalories(CountSteps, weight, height, t)
	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", CountSteps, distance, calories)
	return result
}
