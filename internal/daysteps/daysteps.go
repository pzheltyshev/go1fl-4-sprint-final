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

var errorWrongActionData = errors.New("Wrong action data format")
var errorWrongStepFormat = errors.New("Wrong step format")
var errorEmptySteps = errors.New("Not provided steps")
var errorDurationStepFormat = errors.New("Wrong walk format")

func parsePackage(data string) (int, time.Duration, error) {

	substrings := strings.Split(data, ",")

	if len(substrings) != 2 {
		return 0, 0, errorWrongActionData
	}

	steps, err := strconv.Atoi(substrings[0])

	if err != nil {
		return 0, 0, errorWrongStepFormat
	}

	if steps <= 0 {
		return 0, 0, errorEmptySteps
	}

	duration, err := time.ParseDuration(substrings[1])

	if err != nil {
		return 0, 0, errorDurationStepFormat
	}

	if duration <= 0 {
		return 0, 0, errorDurationStepFormat
	}

	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {

	steps, duration, err := parsePackage(data)

	if err != nil || steps == 0 {
		err = fmt.Errorf("Something wrong with day action info: %w", err)
		fmt.Println(err)
		log.Println(err)
		return ""
	}

	distance := float64(steps) * stepLength

	distanceKm := distance / float64(mInKm)

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	if err != nil {
		err = fmt.Errorf("Something wrong with day action info: %w", err)
		fmt.Println(err)
		log.Println(err)
		return ""
	}

	if calories == 0 {
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", steps, distanceKm, calories)
}
