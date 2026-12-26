package miner

import (
	"context"
	"sync"
)

func CoalMining(ctx context.Context, minersMap map[string]Miner) <-chan int { //контекст создает и принимает из мейна
	wg := &sync.WaitGroup{}

	coalMiningTransfer := make(chan int) //канал куда будет складываться уголь
	for _, miner := range minersMap {
		wg.Add(1)
		go minerWork(coalMiningTransfer, ctx, wg, miner)
	}
	go func() {
		wg.Wait()
		close(coalMiningTransfer)
	}()

	return coalMiningTransfer

}
