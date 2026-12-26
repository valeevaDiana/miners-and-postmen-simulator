package postman

type MailType struct {
	JournalTitle string
	InStock      int
}

var AllMails = []MailType{
	{JournalTitle: "Автолавер", InStock: 20},
	{JournalTitle: "Все для дома", InStock: 50},
	{JournalTitle: "В мире моды", InStock: 66},
	{JournalTitle: "Новости", InStock: 100},
	{JournalTitle: "Музыка", InStock: 10},
	{JournalTitle: "Games", InStock: 35},
}
