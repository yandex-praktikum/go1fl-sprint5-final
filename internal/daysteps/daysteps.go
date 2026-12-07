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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

// Parse принимает строку с данными формата ""678,0h50m"" и
// распределяет значения по полям структуры DaySteps (шаги и длительность).
// В случае возникновения ошибок при парсинге или преобразовании типов,
// метод возвращает соответствующую ошибку.
func (ds *DaySteps) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 2 {
		return fmt.Errorf("количество входных данных должно быть равно 2")
	}

	dataSteps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}
	if dataSteps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}
	ds.Steps = dataSteps

	dataTime, err := time.ParseDuration(dataSlice[1])
	if err != nil {
		return err
	}
	if dataTime <= 0 {
		return errors.New("длительность должна быть больше 0")
	}
	ds.Duration = dataTime

	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке,
// исходя из того, какой тип тренировки был передан.
// ничего не принимает, так как все данные содержатся в структуре.
// также возращает ошибку, при ее возникновении внутри функции.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories,
	)

	return result, nil
}
