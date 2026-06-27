package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	halfs := strings.Split(datastring, ",")
	if len(halfs) != 2 {
		return errors.New("incorrect string format")
	}
	steps, err := strconv.Atoi(halfs[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps must be positive value")
	}
	ds.Steps = steps
	long, err := time.ParseDuration(halfs[1])
	if err != nil {
		return err
	}
	if long <= 0 {
		return errors.New("long must be posotive value")
	}
	ds.Duration = long
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calorie, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	perfectStr := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		dist,
		calorie,
	)
	return perfectStr, nil
}
