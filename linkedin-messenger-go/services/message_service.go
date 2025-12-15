package services

import (
	"fmt"
	"linkedin-automation-go/models"
)

func SendMessage(msg models.Message) {
	fmt.Println("Sending message to:", msg.Receiver)
	fmt.Println("Content:", msg.Content)
	fmt.Println("Message sent successfully (simulation)")
}
