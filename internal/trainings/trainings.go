package trainings

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	halfs := strings.Split(datastring, ",")
	if len(halfs) != 3 {
		return errors.New("false string format")
	}
	steps, err := strconv.Atoi(halfs[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps must be positive value")
	}
	t.Steps = steps
	t.TrainingType = halfs[1]
	long, err := time.ParseDuration(halfs[2])
	if err != nil {
		return err
	}
	if long <= 0 {
		return errors.New("long must be positive value")
	}
	t.Duration = long
	return nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	var calorie float64
	var err error
	dist := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	switch t.TrainingType {
	case "Бег":
		calorie, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calorie, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("unknown training type")
	}
	if err != nil {
		return "", err
	}
	perfectStr := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		dist,
		speed,
		calorie,
	)
	return perfectStr, nil
}
