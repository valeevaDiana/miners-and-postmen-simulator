package postman

import (
	"context"
	"sync"
)

func PostmenDelivery(ctx context.Context, mailsSlice []MailType) <-chan string {
	wg := &sync.WaitGroup{}
	postmenDeliveryTransfer := make(chan string)

	for i := range AllMails {
		index := i % len(AllPostmen)
		wg.Add(1)
		go postmanWork(postmenDeliveryTransfer, ctx, wg, AllPostmen[index], &AllMails[i])
	}

	go func() {
		wg.Wait()
		close(postmenDeliveryTransfer)
	}()

	return postmenDeliveryTransfer
}
