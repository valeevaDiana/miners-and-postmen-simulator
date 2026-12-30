package miner

import (
	"context"
	"sync"
)

func CoalMining(ctx context.Context, minersMap map[string]Miner) (<-chan int, <-chan MinerResult) { //контекст создает и принимает из мейна
	wg := &sync.WaitGroup{}

	coalMiningTransfer := make(chan int) //канал куда будет складываться уголь
	minerResultTransfer := make(chan MinerResult, len(minersMap))
	for _, miner := range minersMap {
		wg.Add(1)
		go minerWork(coalMiningTransfer, minerResultTransfer, ctx, wg, miner)
	}
	go func() {
		wg.Wait()
		close(coalMiningTransfer)
		close(minerResultTransfer)
	}()
	return coalMiningTransfer, minerResultTransfer
}
