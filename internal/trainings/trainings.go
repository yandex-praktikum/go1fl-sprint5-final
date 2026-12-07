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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

// Parse принимает строку с данными формата "3456,Ходьба,3h00m" и
// распределяет значения по полям структуры Training (шаги, тип и длительность).
// В случае возникновения ошибок при парсинге или преобразовании типов,
// метод возвращает соответствующую ошибку.
func (t *Training) Parse(datastring string) (err error) {
	dataSlice := strings.Split(datastring, ",")
	if len(dataSlice) != 3 {
		return fmt.Errorf("количество входных данных должно быть равно 3")
	}

	dataSteps, err := strconv.Atoi(dataSlice[0])
	if err != nil {
		return err
	}
	if dataSteps <= 0 {
		return errors.New("количество шагов должно быть больше 0")
	}
	t.Steps = dataSteps

	t.TrainingType = dataSlice[1]

	dataTime, err := time.ParseDuration(dataSlice[2])
	if err != nil {
		return err
	}
	if dataTime <= 0 {
		return errors.New("длительность должна быть больше 0")
	}
	t.Duration = dataTime

	return nil
}

// ActionInfo формирует и возвращает строку с данными о тренировке,
// исходя из того, какой тип тренировки был передан.
// ничего не принимает, так как все данные содержатся в структуре.
// также возращает ошибку, при ее возникновении внутри функции.
func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	if t.TrainingType == "Бег" {
		calories, _ = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else if t.TrainingType == "Ходьба" {
		calories, _ = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	} else {
		return "", errors.New("неизвестный тип тренировки")
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		speed,
		calories,
	)

	return result, nil
}
