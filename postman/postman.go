package postman

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type Postman struct {
	Name string
}

var AllPostmen = []Postman{
	{Name: "Печкин"},
	{Name: "Зиля"},
	{Name: "Уолтер Шарп"},
	{Name: "Антон Макаренко"},
}

var mtx sync.Mutex

func postmanWork(
	transfer chan<- string,
	ctx context.Context,
	wg *sync.WaitGroup,
	p Postman,
	mail *MailType,
) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Я почтальон/ша", p.Name, ". Мой рабочий день окончен!")
			return
		default:
			mtx.Lock()
			if mail.InStock <= 0 {
				fmt.Println("Я почтальон/ша", p.Name, "Я закончил/а разносить письма", mail.JournalTitle)
				mtx.Unlock()
				return
			}

			fmt.Println("Я почтальон/ша", p.Name, ". Я несу письмо", mail.JournalTitle, ", которых осталось", mail.InStock)
			mtx.Unlock()

			time.Sleep(1 * time.Second)

			mtx.Lock()
			mail.InStock--
			fmt.Println("Я почтальон/ша", p.Name, ". Я донес/ла письмо", mail.JournalTitle, "до почты. В наличии осталось", mail.InStock, "писем")
			mtx.Unlock()

			select {
			case transfer <- mail.JournalTitle:
			case <-ctx.Done():
				fmt.Println("Я почтальон/ша", p.Name, ". Мой рабочий день окончен!")
				return
			}
		}
	}

}

func PostmenDelivery(ctx context.Context) <-chan string {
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
