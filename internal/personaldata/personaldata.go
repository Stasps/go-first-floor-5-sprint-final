// Package personaldata предоставляет функционал для работы с личными данными пользователя.
package personaldata

import "fmt"

// Personal представляет личные данные пользователя.
// Содержит имя, вес и рост.
type Personal struct {
	Name   string
	Weight float64
	Height float64
}

// Print выводит личные данные пользователя на экран.
func (p Personal) Print() {
	fmt.Printf("Имя: %s\nВес: %.2f кг.\nРост: %.2f м.\n",
		p.Name,
		p.Weight,
		p.Height)
}
