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

}

// Метод формирует и возвращает строку с данными о прогулке.
// Метод ничего не принимает, так как все данные содержатся в структуре DaySteps. 
func (ds DaySteps) ActionInfo() (string, error) {

}
