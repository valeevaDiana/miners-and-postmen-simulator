package postman

type MailType struct {
	JournalTitle string
	InStock      int
}

var AllMails = []MailType{
	{JournalTitle: "Автолавер", InStock: 10},
	{JournalTitle: "Все для дома", InStock: 8},
	{JournalTitle: "В мире моды", InStock: 15},
	{JournalTitle: "Новости", InStock: 6},
	{JournalTitle: "Музыка", InStock: 10},
	{JournalTitle: "Games", InStock: 3},
}
