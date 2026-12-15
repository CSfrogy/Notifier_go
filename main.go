package main

import (
	"encoding/json"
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

func notificationHandler(w http.ResponseWriter, r *http.Request) {
	n := Notification{
		Recipient: "user@example.com",
		Subject:   "Deploy done",
		Body:      "v1.2.3 deployed",
		Channel:   "email",
		isUrgent:  false,
	}

	err := n.Validate()

	if err != nil {
		err := n.Validate()

		if err != nil {
			fmt.Fprintf(w, "Error: %v\n", err)
			return
		}
		fmt.Fprintf(w, "Error: %v\n", err)
		return
	}

	message, status := n.Send()
	fmt.Fprintf(w, "Message: %s, Status: %s\n", message, status)
	fmt.Fprintf(w, "Formatted Notification: %s\n", n.Format())
}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		App     string `json:"app"`
		Version string `json:"version"`
		Status  string `json:"status"`
	}{
		App:     appName,
		Version: appVersion,
		Status:  "available",
	}
	//json marshal make the go object into json format
	js, err := json.Marshal(data)

	if err != nil {
		fmt.Println("Marshal error:", err)
		return
	}
	//set the content type to application/json and write the json response
	//it tells the client that the response in this kind of data format
	w.Header().Set("Content-Type", "application/json")
	//write the json bytes to the response writer
	w.Write(js)
}

func main() {
	n := Notification{
		Recipient: "user@mail.com",
		Subject:   "Deploy done",
		Body:      "v1.2.3 deployed",
		Channel:   "email",
	}

	if n.Recipient == "" || n.Subject == "" || n.Body == "" || n.Channel == "" {
		fmt.Println("Error: missing required field")
		return
	}

	message, status := n.Send()


	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/api/notifications", notificationHandler)

	fmt.Println("Starting server on :8080")


	fmt.Println("Message:", message)
	fmt.Println("Status:", status)
	errServer := http.ListenAndServe(":8080", nil)
	if errServer != nil {
		fmt.Println("Error starting server:", errServer)
	}
}
