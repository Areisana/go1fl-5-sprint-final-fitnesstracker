package daysteps

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"log"
	"strconv"
	"strings"
	"time"
)

var (
	ErrorWrongFormat = errors.New("Неверный формат данных")
	ErrorWrongSteps  = errors.New("Неверное количество шагов")
	ErrorWrongTime   = errors.New("Неверный формат времени")
)

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return ErrorWrongFormat
	}
	steps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return ErrorWrongSteps
	}
	ds.Steps = steps
	duration, err := time.ParseDuration(dataSlice[1])

	if err != nil {
		return err
	}

	if duration <= 0 {
		return ErrorWrongTime
	}
	ds.Duration = duration
	return nil
}
func (ds DaySteps) ActionInfo() (string, error) {
	distation := spentenergy.Distance(ds.Steps, ds.Personal.Height)
	totalCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, distation, totalCalories), nil
}
