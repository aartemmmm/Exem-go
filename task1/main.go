package main

import (
	"fmt"
)

type PepeSchnele struct {
	Speed    int
	Charisma int
	Wisdom   int
}

func NewPepeSchnele(speed, charisma, wisdom int) *PepeSchnele {
	return &PepeSchnele{
		Speed:    speed,
		Charisma: charisma,
		Wisdom:   wisdom,
	}
}

func (p *PepeSchnele) GetRating() int {
	return (p.Speed * 2) + (p.Charisma * 3) + p.Wisdom
}

func main() {
	pepe1 := NewPepeSchnele(10, 5, 7)
	pepe2 := NewPepeSchnele(7, 8, 9)

	r1 := pepe1.GetRating()
	r2 := pepe2.GetRating()

	fmt.Printf("Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe1.Speed, pepe1.Charisma, pepe1.Wisdom, r1)

	fmt.Printf("Пепе Шнеле [Скорость: %d, Харизма: %d, Мудрость: %d] | Рейтинг: %d\n",
		pepe2.Speed, pepe2.Charisma, pepe2.Wisdom, r2)

	if r1 > r2 {
		fmt.Println("Первый Пепе Шнеле круче!")
	} else if r2 > r1 {
		fmt.Println("Второй Пепе Шнеле круче!")
	} else {
		fmt.Println("Оба Пепе Шнеле равны по силе!")
	}
}
