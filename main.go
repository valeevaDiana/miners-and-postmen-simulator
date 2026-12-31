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
	fmt.Fprintln(reportFile, "\tОТЧЕТ: ШАХТЕРЫ")
	fmt.Fprintln(reportFile, "Всего добыто угля: ", coal)
	fmt.Fprintln(reportFile, "\tРейтинг шахтеров:")
	for i, r := range minersResults {
		fmt.Fprintln(reportFile, "\n\t", r.Name,
			"\nМесто в рейтинге:", i+1,
			"\nДобыто угля:", r.CoalSum,
			"\nВремя работы:", r.MinerWorkingTime.Round(time.Second),
			"\nСредняя производительность:", math.Round(r.MidPower), "угля/сек")
	}

	fmt.Println("----------РАБОЧИЙ ДЕНЬ ПОЧТАЛЬОНОВ----------\n")

	postmenResults := PostmenRun()
	mailsSum := 0
	mailsTypes := map[string]struct{}{}

	postmenList := make([]postman.PostmanResult, 0, len(postmenResults))
	for _, r := range postmenResults { //перекидываем результаты в слайс, чтобы отсортировать их
		postmenList = append(postmenList, r)
	}
	sort.Slice(postmenList, func(i, j int) bool {
		return postmenList[i].MailsSum > postmenList[j].MailsSum
	})

	for _, r := range postmenList {
		mailsSum += r.MailsSum //считаем, сколько всего писем разнесли
		for _, s := range r.MailsType {
			mailsTypes[s] = struct{}{} //добавляем уникальные типа писем
		}
	}

	fmt.Fprintln(reportFile, "\n\tОТЧЕТ: ПОЧТАЛЬОНЫ")
	fmt.Fprintln(reportFile, "Всего разнесено писем:", mailsSum)
	fmt.Fprintln(reportFile, "Какие типы писем разнесены:")
	for k, _ := range mailsTypes {
		fmt.Fprintln(reportFile, "-", k)
	}
	fmt.Fprintln(reportFile, "\tРейтинг почтальонов:")
	for i, r := range postmenList {
		fmt.Fprintln(reportFile, "\n\t", r.Name,
			"\nМесто в рейтинге:", i+1,
			"\nРазнесено писем:", r.MailsSum,
			"\nТипы разнесенных писем:")
		for _, t := range r.MailsType {
			fmt.Fprintln(reportFile, "-", t)
		}
		fmt.Fprintln(reportFile,
			"Время работы:", r.PostmanWorkingTime.Round(time.Millisecond))
	}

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

func PostmenRun() map[string]postman.PostmanResult {
	postmanResultMap := make(map[string]postman.PostmanResult)
	deliveryContext, deliveryCancel := context.WithCancel(context.Background())
	postmanResultTransferPoint := postman.PostmenDelivery(deliveryContext, postman.AllMails)
	defer deliveryCancel()

	go func() {
		select {
		case <-time.After(10 * time.Second):
			deliveryCancel()
		case <-deliveryContext.Done():
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()

		for r := range postmanResultTransferPoint {
			existing, ok := postmanResultMap[r.Name]
			if !ok {
				postmanResultMap[r.Name] = r
			} else {
				existing.MailsSum += r.MailsSum
				existing.MailsType = append(existing.MailsType, r.MailsType...)
				if existing.PostmanWorkingTime < r.PostmanWorkingTime {
					existing.PostmanWorkingTime = r.PostmanWorkingTime
				}

				postmanResultMap[r.Name] = existing
			}

		}

	}()
	wg.Wait()
	return postmanResultMap

}
