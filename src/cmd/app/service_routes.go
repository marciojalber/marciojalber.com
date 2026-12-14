package main

import (
	"net/http"

	"github.com/marciojalber/marciojalber.com/audit"
	"github.com/marciojalber/marciojalber.com/messages"
)

func serviceSendEmailTest(w http.ResponseWriter, r *http.Request) {
	to := r.URL.Query().Get("to")
	subject := "Test"
	msg := "Test msg."

	var res string
	if err := messages.SendEmail(to, subject, msg); err != nil {
		res = "Fail to send e-mail:" + err.Error()
		audit.Error("%s", msg)
	} else {
		res = "E-mail sent succefully."
	}

	w.Write([]byte(res))
}
