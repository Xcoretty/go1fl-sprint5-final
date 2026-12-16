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

// DaySteps хранит данные о дневной прогулке и пользователе.
type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse разбирает строку с данными о прогулке и заполняет поля структуры.
func (ds *DaySteps) Parse(datastring string) (err error) {
	d_arr := strings.Split(datastring, ",")
	if len(d_arr) != 2 {
		return errors.New("неверный формат данных")
	}
	steps, err := strconv.Atoi(d_arr[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("количество шагов меньше или равно нулю")
	}
	duration, err := time.ParseDuration(d_arr[1])
	if duration <= 0 {
		return errors.New("продолжительность должна быть больше нуля")
	}
	if err != nil {
		return err
	}
	ds.Steps = steps
	ds.Duration = duration

	return err
}

// ActionInfo рассчитывает дистанцию и калории за прогулку и возвращает отчёт.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	if ds.Steps <= 0 {
		return "", errors.New("количество меньше или равно 0")
	}
	if ds.Duration <= 0 {
		return "", errors.New("продолжительность меньше или равно 0")
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)
	return result, err
}
