package domain

type Notification struct {
	Recipient string
	Channel   string 
	Template  string
	Data      map[string]interface{}
}
