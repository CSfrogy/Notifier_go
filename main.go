package main

import (
	"fmt"
	"net/http"
)

const (
	appVersion = "0.1.0"
	appName    = "Notifier"
)

type Notification struct {
	Recipient string
	Subject   string
	Body      string
	Channel   string
	isUrgent  bool
}

func FormatNotification(recipient, subject, body, channel string) string {
	return fmt.Sprintf("to:%s | subject: %s | body: %s | channel: %s", recipient, subject, body, channel)
}

func (n Notification) Validate() error {
	if n.Recipient == "" || n.Subject == "" || n.Body == "" || n.Channel == "" {
		return fmt.Errorf("missing required field")
	}
	return nil
}

func (n Notification) Send() (message string, status string) {
	message = FormatNotification(n.Recipient, n.Subject, n.Body, n.Channel)
	status = "queued"
	return message, status
}

func (n Notification) Format() string {
	return fmt.Sprintf("to:%s | subject: %s | body: %s | channel: %s", n.Recipient, n.Subject, n.Body, n.Channel)
}

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Println(appName, "v"+appVersion, "is running")
	fmt.Fprintf(w, "OK")

}

func main() {
	n := Notification{
		Recipient: "user@example.com",
		Subject:   "Deploy done",
		Body:      "v1.2.3 deployed",
		Channel:   "email",
		isUrgent:  true,
	}

	err := n.Validate()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	message, status := n.Send()

	fmt.Println(message, status)
	fmt.Println(n.Format())

	http.HandleFunc("/health", healthCheckHandler)
	fmt.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}
