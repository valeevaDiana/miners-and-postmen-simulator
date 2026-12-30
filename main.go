package main

import (
	"concurrence/miner"
	"concurrence/postman"
	"context"
	"fmt"
	"math"
	"os"
	"sort"
	"sync"
	"time"
)

//отчет:
//шахтеры:
//для  шахтера:
//	сколько угля добыли всего
//	сколько шахтер добыл угля
//	сколько проработал
//	какая средняя производительность в секунду
//	рейтинг по колву угля

//для почтальона
//	сколько всего писем разнесли
//	сколько каждый разнес писем суммарно
//	какие типы писем он разнес
//	сколько он проработал за день
//	рейтинг по колву разнесенных писем

func main() {
	reportFile, err := os.Create("Report.txt") //файл для отчета
	if err != nil {
		fmt.Println("Ошибка при создании файла:", err)
		os.Exit(1)
	}
	defer reportFile.Close()

	fmt.Println("----------РАБОЧИЙ ДЕНЬ ШАХТЕРОВ----------\n")
	coal, minersResults := MinersRun()
	sort.Slice(minersResults, func(i, j int) bool {
		return minersResults[i].CoalSum > minersResults[j].CoalSum
	})
	fmt.Fprintln(reportFile, "Отчет: шахтеры\n")
	fmt.Fprintln(reportFile, "Всего добыто угля: ", coal)
	fmt.Fprintln(reportFile, "Рейтинг шахтеров:\n")
	for i, r := range minersResults {
		fmt.Fprintln(reportFile, r.Name,
			"\nМесто в рейтинге:", i+1,
			"\nДобыто угля:", r.CoalSum,
			"\nВремя работы:", r.MinerWorkingTime.Round(time.Second),
			"\nСредняя производительность:", math.Round(r.MidPower))
	}

	fmt.Println("----------РАБОЧИЙ ДЕНЬ ПОЧТАЛЬОНОВ----------\n")
	PostmenRun()
}

func MinersRun() (int, []miner.MinerResult) {
	var coal int
	var results []miner.MinerResult

	miningContext, miningCancel := context.WithCancel(context.Background())

	coalTransferPoint, minerResultTransferPoint := miner.CoalMining(miningContext, miner.AllMiners)

	defer miningCancel()

	go func() {
		select {
		case <-time.After(10 * time.Second):
			miningCancel()
		case <-miningContext.Done():
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for c := range coalTransferPoint {
			coal += c
		}
	}()
	wg.Add(1)
	go func() {
		defer wg.Done()
		for r := range minerResultTransferPoint {
			results = append(results, r)
		}
	}()

	wg.Wait()
	return coal, results

}

func PostmenRun() {
	var mails []string
	deliveryContext, deliveryCancel := context.WithCancel(context.Background())
	mailsTransferPoint := postman.PostmenDelivery(deliveryContext, postman.AllMails)
	defer deliveryCancel()

	go func() {
		select {
		case <-time.After(10 * time.Second):
			deliveryCancel()
		case <-deliveryContext.Done():
		}
	}()

	for {
		m, ok := <-mailsTransferPoint
		if !ok {
			break
		}
		mails = append(mails, m)
	}

}
