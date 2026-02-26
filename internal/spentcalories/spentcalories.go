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

var errorWrongRunningData = errors.New("Wrong running data")
var errorWrongInputData = errors.New("Wrong input data")
var errorWrongStepFormat = errors.New("Wrong step format")
var errorWrongDurationFormat = errors.New("Wrong duration format")
var errorEmptyActivityType = errors.New("Empty activity type")

func parseTraining(data string) (int, string, time.Duration, error) {

	substrings := strings.Split(data, ",")

	if len(substrings) < 3 {
		return 0, "", 0, errorWrongInputData
	}

	steps, err := strconv.Atoi(substrings[0])

	if err != nil {
		return 0, "", 0, errorWrongStepFormat
	}

	activityType := substrings[1]

	if activityType == "" {
		return 0, "", 0, errorEmptyActivityType
	}

	duration, err := time.ParseDuration(substrings[2])

	if err != nil {
		return 0, "", 0, errorWrongDurationFormat
	}

	return steps, activityType, duration, nil
}

func distance(steps int, height float64) float64 {

	stepDist := height * stepLengthCoefficient

	return float64(steps) * stepDist / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)

	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {

	steps, activityType, duration, err := parseTraining(data)

	if err != nil {
		log.Println(err)
		return "", err
	}

	var ccal float64

	switch activityType {
	case "Ходьба":

		ccal, err = WalkingSpentCalories(steps, weight, height, duration)

		if err != nil {
			return "", err
		}
	case "Бег":

		ccal, err = RunningSpentCalories(steps, weight, height, duration)

		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	speed := meanSpeed(steps, height, duration)

	distance := distance(steps, height)

	info := fmt.Sprintf("Activity type: %s\n Time: %2.f h.\n Distance: %2.f km.\n Speed: %2.f km/h\n Burn: %2.f", activityType, duration.Hours(), distance, speed, ccal)

}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	if steps == 0 || weight == 0 || height == 0 || duration == 0 {
		return 0, errorWrongRunningData
	}

	speed := meanSpeed(steps, height, duration)

	durationMin := duration.Minutes()

	ccal := (weight * speed * durationMin) / float64(minInH)

	return ccal, nil

}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
}
