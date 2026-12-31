package postman

import (
	"context"
	"sync"
)

func PostmenDelivery(ctx context.Context, mailsSlice []MailType) <-chan PostmanResult {
	wg := &sync.WaitGroup{}
	postmanResultTransfer := make(chan PostmanResult, len(mailsSlice))

	for i := range mailsSlice {
		index := i % len(AllPostmen)
		wg.Add(1)
		go postmanWork(postmanResultTransfer, ctx, wg, AllPostmen[index], &AllMails[i])
	}

	go func() {
		wg.Wait()
		close(postmanResultTransfer)
	}()

	return postmanResultTransfer
}
