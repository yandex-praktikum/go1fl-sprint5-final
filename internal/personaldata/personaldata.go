package personaldata

// Пакет personaldata будет хранить персональные данные пользователя:
// имя, вес и рост.
// Для этого вы создадите структуру
// и метод, который выводит эти данные на экран.

import (
	"fmt"
)

type Personal struct {
	Name   string
	Weight float64
	Height float64
}

func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f\nРост: %.2f\n", p.Name, p.Weight, p.Height)
}
