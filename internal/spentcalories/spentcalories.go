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

var (
	ErrInvalidFormat       = errors.New("некорректный формат данных")
	ErrInvalidSteps        = errors.New("количество шагов должно быть больше 0")
	ErrInvalidWeight       = errors.New("вес должен быть больше 0")
	ErrInvalidHeight       = errors.New("рост должен быть больше 0")
	ErrInvalidDuration     = errors.New("продолжительность должна быть больше 0")
	ErrUnknownTrainingType = errors.New("неизвестный тип тренировки")
)

func parseTraining(data string) (int, string, time.Duration, error) {
	parts := strings.Split(data, ",")
	if len(parts) != 3 {
		return 0, "", 0, ErrInvalidFormat
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, "", 0, err
	}
	if steps <= 0 {
		return 0, "", 0, ErrInvalidSteps
	}

	text := parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return 0, "", 0, err
	}

	if duration <= 0 {
		return 0, "", 0, ErrInvalidDuration
	}

	return steps, text, duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := stepLengthCoefficient * height

	return (stepLength * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	dist := distance(steps, height)
	durationInHours := duration.Hours()

	return dist / durationInHours
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, text, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var message string

	switch text {
	case "Ходьба":
		calories, err := WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}

		message = fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			text,
			duration.Hours(),
			distance(steps, height),
			meanSpeed(steps, height, duration),
			calories,
		)

		return message, nil
	case "Бег":
		calories, err := RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			return "", err
		}

		message = fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			text,
			duration.Hours(),
			distance(steps, height),
			meanSpeed(steps, height, duration),
			calories,
		)

		return message, nil
	default:
		return "", ErrUnknownTrainingType
	}

}

func validateCaloriesParams(steps int, weight, height float64, duration time.Duration) error {
	if steps <= 0 {
		return ErrInvalidSteps
	}

	if weight <= 0 {
		return ErrInvalidWeight
	}

	if height <= 0 {
		return ErrInvalidHeight
	}

	if duration <= 0 {
		return ErrInvalidDuration
	}

	return nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := validateCaloriesParams(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	err := validateCaloriesParams(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	meanSpeed := meanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := weight * meanSpeed * durationInMinutes / float64(minInH)

	return walkingCaloriesCoefficient * calories, nil
}
