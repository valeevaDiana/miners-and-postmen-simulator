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

type PostmanResult struct {
	MailsSum           int           //сколько писем разнес каждый
	MailsType          []string      //какие типы пичем разнес почтальон
	PoctmanWorkingTime time.Duration //сколько он проработал в день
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
			fmt.Println(p.Name, "закончил/а рабочий день!")
			return
		default:
			mtx.Lock()
			if mail.InStock <= 0 {
				fmt.Println(p.Name, "закончил/а разносить письма", mail.JournalTitle)
				mtx.Unlock()
				return
			}

			fmt.Println(p.Name, "несет письмо", mail.JournalTitle, ", которых осталось", mail.InStock)
			mtx.Unlock()

			time.Sleep(500 * time.Millisecond)

			mtx.Lock()
			mail.InStock--
			fmt.Println(p.Name, "донес/ла письмо", mail.JournalTitle, "до почты. В наличии осталось", mail.InStock, "писем")
			mtx.Unlock()

			select {
			case transfer <- mail.JournalTitle:
			case <-ctx.Done():
				fmt.Println(p.Name, "закончил/а рабочий день!")
				return
			}
		}
	}

}
