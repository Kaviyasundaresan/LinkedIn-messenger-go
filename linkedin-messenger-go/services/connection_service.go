package services

import (
	"fmt"
	"linkedin-automation-go/models"
)

func SendConnection(req models.ConnectionRequest) {
	fmt.Println("Sending connection request to:", req.Profile)
	fmt.Println("Note:", req.Note)
	fmt.Println("Connection request sent (simulation)")
}
