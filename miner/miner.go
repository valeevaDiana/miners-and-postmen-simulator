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

type MinerResult struct { //для отчета
	Name             string
	CoalSum          int           //сколько собрал шахтер
	MinerWorkingTime time.Duration //сколько он отработал
	MidPower         float64       //средняя производительность шахтера
}

var AllMiners = map[string]Miner{ //делаем мапу ключ - имя, значение - Miner
	"Миша": {
		Name:              "Миша",
		MaxPowder:         30,
		PeriodMaxActivity: 5,
		LowPowder:         10,
	},
	"Стёпа": {
		Name:              "Стёпа",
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
	coalTransfer chan<- int,
	resultTransfer chan<- MinerResult,
	ctx context.Context,
	wg *sync.WaitGroup,
	m Miner,
) {
	defer wg.Done()

	startTime := time.Now()
	var coalSum int
	var workingTime time.Duration
	var midPower float64

	timeWasGone := 0 //сколько прошло времени
	for {
		select {
		case <-ctx.Done():
			fmt.Println(m.Name, "закончил/а рабочий день!")
			workingTime = time.Since(startTime)
			if workingTime.Seconds() > 0 {
				midPower = float64(coalSum) / workingTime.Seconds()
			}
			resultTransfer <- MinerResult{m.Name, coalSum, workingTime, midPower}
			return
		default:
			fmt.Println(m.Name, "начал/а добывать уголь")
			time.Sleep(1 * time.Second)
			timeWasGone++
			var amount int
			if timeWasGone <= m.PeriodMaxActivity {
				amount = m.MaxPowder
				fmt.Println(m.Name, "добыл/а", m.MaxPowder, "угля")
			} else {
				amount = m.LowPowder
				fmt.Println(m.Name, "добыл/а", m.LowPowder, "угля")
			}
			select {
			case coalTransfer <- amount:
				coalSum += amount
				fmt.Println(m.Name, "передал/а", amount, "угля")
			case <-ctx.Done():
				fmt.Println(m.Name, "закончил/а рабочий день!")
				workingTime = time.Since(startTime)
				if workingTime.Seconds() > 0 {
					midPower = float64(coalSum) / workingTime.Seconds()
				}
				resultTransfer <- MinerResult{m.Name, coalSum, workingTime, midPower}
				return
			}

		}

	}
}
