package main

import (
	"bytes"
	"html/template"
	"sync"
)

type Recipient struct {
	Name  string
	Email string
}

//TODO :
//Store the contact list into database
// add segments
// multiple campaign
// Handle email fail
// customise email templates
// schedule campaign
// build a frontend

func main() {
	recipientChannel := make(chan Recipient)

	go func() {
		loadRecipient("./email.csv", recipientChannel)
	}()

	var wg sync.WaitGroup

	workerCount := 5
	for i := 1; i <= workerCount; i++ {
		wg.Add(1)
		go emailWorker(i, recipientChannel, &wg)
	}

	wg.Wait()
}

func executeTemplater(r Recipient) (string, error) {
	t, err := template.ParseFiles("email.tmpl")
	if err != nil {
		return "", err
	}

	var tpl bytes.Buffer

	err = t.Execute(&tpl, r)
	if err != nil {
		return "", err
	}

	return tpl.String(), nil

}
