package main

import (
	"concurrence/miner"
	"concurrence/postman"
	"context"
	"fmt"
	"os"
	"time"
)

func main() {
	reportFile, err := os.Create("Report.txt")
	if err != nil {
		fmt.Println("Ошибка при создании файла:", err)
		os.Exit(1)
	}
	defer reportFile.Close()

	fmt.Println("----------РАБОЧИЙ ДЕНЬ ШАХТЕРОВ----------\n")
	MinersRun()

	fmt.Println("----------РАБОЧИЙ ДЕНЬ ПОЧТАЛЬОНОВ----------\n")
	PostmenRun()
}

func MinersRun() {
	var coal int

	miningContext, miningCancel := context.WithCancel(context.Background())

	coalTransferPoint := miner.CoalMining(miningContext, miner.AllMiners)

	defer miningCancel()

	go func() {
		select {
		case <-time.After(10 * time.Second):
			miningCancel()
		case <-miningContext.Done():
		}
	}()

	for {
		c, ok := <-coalTransferPoint
		if !ok {
			break
		}
		coal += c

	}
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
