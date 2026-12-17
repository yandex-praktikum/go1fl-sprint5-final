package daysteps

// Пакет daysteps будет отвечать за дневную активность, то есть прогулки.
// В этом пакете реализуется функционал
// для парсинга строки с данными о прогулках
// и формирования строки с информацией о них.
// Структура DaySteps с количеством шагов,
// длительностью прогулки
// и персональными данными пользователя.
// Два *экпортируемых* метода:
// один для разбора строки,
// второй — для формирования строки с информацией о прогулке.
// Методы в пакетах trainings и daysteps будут иметь одинаковые имена.

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps    int           // количество шагов
	Duration time.Duration // длительность прогулки
	personaldata.Personal
}

// Метод парсит строку с данными формата "678,0h50m"
// и записывает данные в соответствующие поля структуры DaySteps.
func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")
	if len(parts) != 2 {
		return fmt.Errorf("неверный формат данных прогулки: %q", datastring)
	}
	// Также проверим, если поля пустые - это изначально неверный формат входных данных
	for _, p := range parts {
		if strings.TrimSpace(p) == "" {
			return fmt.Errorf("неверный формат данных прогулки: %q", datastring)
		}
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля, получено %d", steps)
	}

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("продолжительность должна быть больше нуля, получено %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration

	return nil
}

// Метод формирует и возвращает строку с данными о прогулке.
// Метод ничего не принимает, так как все данные содержатся в структуре DaySteps.
func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distance, calories,
	), nil
}
