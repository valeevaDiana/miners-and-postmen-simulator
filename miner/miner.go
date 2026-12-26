package miner

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Miner struct { //
	Name              string //вместо порядкового номера у него имя (вася миша итд)
	MaxPowder         int    //сколько угля добывает за секунду в период лучшей активности
	PeriodMaxActivity int    //сколько секунд макс активность идет
	LowPowder         int    //какая активность после прошествия времени наилучшей активности (когда шахтер устал)
}

var AllMiners = map[string]Miner{ //делаем мапу ключ - имя, значение - Miner
	"Миша": {
		Name:              "Миша",
		MaxPowder:         30,
		PeriodMaxActivity: 5,
		LowPowder:         10,
	},
	"Вася": {
		Name:              "Вася",
		MaxPowder:         50,
		PeriodMaxActivity: 4,
		LowPowder:         40,
	},
	"Григорий": {
		Name:              "Григорий",
		MaxPowder:         10,
		PeriodMaxActivity: 3,
		LowPowder:         5,
	},
	"Василиса": {
		Name:              "Василиса",
		MaxPowder:         100,
		PeriodMaxActivity: 10,
		LowPowder:         50,
	},
	"Петрович": {
		Name:              "Петрович",
		MaxPowder:         30,
		PeriodMaxActivity: 30,
		LowPowder:         25,
	},
}

// функция которая описывает поведение конкретного шахтера
func minerWork(
	transfer chan<- int,
	ctx context.Context,
	wg *sync.WaitGroup,
	m Miner,
) {
	defer wg.Done()

	timeWasGone := 0 //сколько прошло времени
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я шахтер/ша", m.Name, ". Мой рабочий день окончен!")
			return
		default:
			fmt.Println("Я шахтер/ша", m.Name, ". Я начал/а добывать уголь")
			time.Sleep(1 * time.Second)
			timeWasGone++
			var amount int
			if timeWasGone <= m.PeriodMaxActivity {
				amount = m.MaxPowder
				fmt.Println("Я шахтер/ша", m.Name, ". Я добыл/а", m.MaxPowder, "угля")
			} else {
				amount = m.LowPowder
				fmt.Println("Я шахтер/ша", m.Name, ". Я добыл/а", m.LowPowder, "угля")
			}
			transfer <- amount
			fmt.Println("Я шахтер/ша", m.Name, ". Я передал/а", amount, "угля")
		}

	}
}
