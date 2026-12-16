package trainings

// Пакет trainings будет отвечать за тренировочные активности.
// В нём вы создадите структуру для
// хранения количества шагов,
// длительности тренировки,
// типа тренировки
// и персональных данных пользователя.
// Также вы реализуете два метода:
// один будет разбирать строку с данными,
// второй — формировать строку с информацией о тренировке.
// Методы в пакетах trainings и daysteps будут иметь одинаковые имена.

import (
	"fmt"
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

// Метод парсит строку с данными формата "3456,Ходьба,3h00m"
// и записывает данные в соответствующие поля структуры Training.
func (t *Training) Parse(datastring string) (err error) {

}

// Метод формирует и возвращает строку с данными о тренировке,
// исходя из того, какой тип тренировки был передан.
func (t Training) ActionInfo() (string, error) {

}
