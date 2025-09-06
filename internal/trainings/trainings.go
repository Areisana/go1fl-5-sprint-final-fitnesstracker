package trainings

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

var (
	ErrorWrongFormat   = errors.New("неверный формат данных")
	ErrorWrongSteps    = errors.New("неверное количество шагов")
	ErrorWrongTime     = errors.New("неверный формат времени")
	ErrorWrongActivity = errors.New("неизвестный тип тренировки")
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return ErrorWrongFormat
	}
	steps, err := strconv.Atoi(dataSlice[0])

	if err != nil {
		return err
	}
	t.Steps = steps
	if steps <= 0 {
		return ErrorWrongSteps
	}
	duration, err := time.ParseDuration(dataSlice[2])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return ErrorWrongTime
	}
	t.Duration = duration
	activity := dataSlice[1]
	t.TrainingType = activity
	return nil
}
func (t Training) ActionInfo() (string, error) {
	switch t.TrainingType {
	case "Ходьба":
		walkingSpentCalories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		distance := spentenergy.Distance(t.Steps, t.Personal.Height)
		meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, walkingSpentCalories), nil
	case "Бег":
		runningSpentCalories, err := spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", err
		}
		distance := spentenergy.Distance(t.Steps, t.Height)
		meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, meanSpeed, runningSpentCalories), nil
	default:
		return "", ErrorWrongActivity
	}
}
