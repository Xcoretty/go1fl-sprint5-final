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

// Training хранит данные о тренировке и пользователе.
type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse разбирает строку с данными о тренировке и заполняет поля структуры.
func (t *Training) Parse(datastring string) (err error) {
	dataArr := strings.Split(datastring, ",")
	if len(dataArr) != 3 {
		return errors.New("неверный формат данных")
	}
	steps, err := strconv.Atoi(dataArr[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("количество шагов меньше или равно нулю")
	}
	duration, err := time.ParseDuration(dataArr[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("продолжительность меньше или равно нулю")
	}

	t.Steps = steps
	t.TrainingType = dataArr[1]
	t.Duration = duration
	return nil
}

// ActionInfo рассчитывает показатели тренировки и возвращает форматированную строку.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}

	if err != nil {
		return "", err
	}

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)
	return result, err
}
