package main

import (
	"fmt"
)

// PepeSchnele описывает состояние Пепе Шнеле
type PepeSchnele struct {
	Speed    int
	Charisma int
	Wisdom   int
}

// амперсант позволяет взять адрес а звездочка позваляет прочитать по адресу
// NewPepeSchnele создаёт нового Пепе Шнеле с заданными характеристиками
func NewPepeSchnele(speed, charisma, wisdom int) *PepeSchnele {
	return &PepeSchnele{
		Speed:    speed,
		Charisma: charisma,
		Wisdom:   wisdom,
	}
}

// GetRating вычисляет общий рейтинг Пепе Шнеле
// Формула: (Speed * 2) + (Charisma * 3) + Wisdom
func (p *PepeSchnele) GetRating() int {
	return (p.Speed * 2) + (p.Charisma * 3) + p.Wisdom
}

func main() {
	// Создаём двух разных Пепе Шнеле
	pepe1 := NewPepeSchnele(10, 5, 7)
	pepe2 := NewPepeSchnele(7, 8, 9)

	// Считаем рейтинг каждого
	r1 := pepe1.GetRating()
	r2 := pepe2.GetRating()

	// Выводим информацию о каждом Пепе Шнеле
	fmt.Printf("Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe1.Speed, pepe1.Charisma, pepe1.Wisdom, r1)

	fmt.Printf("Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe2.Speed, pepe2.Charisma, pepe2.Wisdom, r2)

	// Определяем, у кого рейтинг выше
	if r1 > r2 {
		fmt.Println("Первый Пепе Шнеле круче!")
	} else if r2 > r1 {
		fmt.Println("Второй Пепе Шнеле круче!")
	} else {
		fmt.Println("Оба Пепе Шнеле равны по силе!")
	}
}
