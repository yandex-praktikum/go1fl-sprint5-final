package actioninfo

import "fmt"

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info принимает слайс строк с данными о тренировках или прогулках
// и экземпляр одной из структур Training или DaySteps.
func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			fmt.Printf("Ошибка при парсинге: %v\n", err)
			continue
		}
		result, err := dp.ActionInfo()
		if err != nil {
			fmt.Printf("Ошибка при форматировании информации: %v\n", err)
			continue
		}
		fmt.Println(result)
	}
}
