package actioninfo

// Интерфейс будет определён в пакете actioninfo.
// Пакет реализует вывод общей информации обо всех тренировках и прогулках.
// В пакете будет создан интерфейс,
// который будет содержать два метода:
// Parse() и ActionInfo(),
// и функция, в которую будут передаваться слайсы
// со строками данных и экземпляры ваших структур Training и DaySteps.
// Функция будет принимать значение интерфейсного типа
// и вызывать нужные методы для конкретной структуры.

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Функция принимает слайс строк с данными о тренировках или прогулках
// и выводит информацию об активности.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		if err := dp.Parse(data); err != nil {
			log.Printf("ошибка разбора строки %q: %v", data, err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка формирования информации для %q: %v", data, err)
			continue
		}

		fmt.Println(info)
	}
}
