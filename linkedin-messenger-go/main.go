package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/chromedp/chromedp"
)

func main() {

	// ===== Chrome Options (VISIBLE MODE) =====
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", false),
		chromedp.Flag("start-maximized", true),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 7*time.Minute)
	defer cancel()

	// ===== CREDENTIALS =====
	email := "YOUR_EMAIL"
	password := "YOUR_PASSWORD"

	// ===== MULTIPLE PEOPLE =====
	people := []string{
		"Person One",
		"Person Two",
	}

	sendMessage := "Hello! This message is sent using Golang automation 🚀"
	autoReply := "Thanks for your message! I’ll get back to you soon 😊"

	// ===== LOGIN =====
	fmt.Println("Logging into LinkedIn...")

	err := chromedp.Run(ctx,
		chromedp.Navigate("https://www.linkedin.com/login"),
		chromedp.Sleep(5*time.Second),

		chromedp.SendKeys(`#username`, email),
		chromedp.Sleep(2*time.Second),

		chromedp.SendKeys(`#password`, password),
		chromedp.Sleep(2*time.Second),

		chromedp.Click(`button[type="submit"]`),
		chromedp.Sleep(20*time.Second),
	)

	if err != nil {
		log.Fatal("Login failed:", err)
	}

	fmt.Println("Login successful ✅")

	// ===== SEND MESSAGE TO MULTIPLE PEOPLE =====
	for _, name := range people {
		fmt.Println("Sending message to:", name)

		err := chromedp.Run(ctx,
			chromedp.Navigate("https://www.linkedin.com/messaging/"),
			chromedp.Sleep(5*time.Second),

			chromedp.SetValue(`input[placeholder="Search messages"]`, ""),
			chromedp.SendKeys(`input[placeholder="Search messages"]`, name),
			chromedp.Sleep(3*time.Second),

			chromedp.Click(`.msg-conversation-listitem`, chromedp.ByQuery),
			chromedp.Sleep(3*time.Second),

			chromedp.SendKeys(`div.msg-form__contenteditable`, sendMessage+"\n"),
			chromedp.Sleep(2*time.Second),
		)

		if err != nil {
			log.Println("Message failed for:", name)
		}

		time.Sleep(15 * time.Second) // SAFE DELAY
	}

	fmt.Println("Messages sent to all people ✅")

	// ===== AUTO REPLY TO LAST MESSAGE =====
	var lastMessage string

	fmt.Println("Reading last message...")

	err = chromedp.Run(ctx,
		chromedp.Navigate("https://www.linkedin.com/messaging/"),
		chromedp.Sleep(5*time.Second),

		chromedp.Click(`.msg-conversation-listitem`, chromedp.ByQuery),
		chromedp.Sleep(3*time.Second),

		chromedp.Text(`.msg-s-message-group__text`, &lastMessage, chromedp.ByQuery),
	)

	if err != nil {
		log.Fatal("Reading message failed:", err)
	}

	fmt.Println("Last received message:", lastMessage)

	err = chromedp.Run(ctx,
		chromedp.SendKeys(`div.msg-form__contenteditable`, autoReply+"\n"),
		chromedp.Sleep(2*time.Second),
	)

	if err != nil {
		log.Fatal("Auto reply failed:", err)
	}

	fmt.Println("Auto reply sent ✅")
	fmt.Println("Automation completed successfully 🚀")
}
