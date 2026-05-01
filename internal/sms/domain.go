package sms

type Message struct {
	To      string
	Content string
}


type Result struct {
	Status  string `json:"status"`
	Data string `json:"data"`
	
}

type Sender interface {
	Send(Message) (Result, error)
}
