package client

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	errorhandler "main/ErrorHandler"
	"mime/multipart"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

func friends() {
	//create request and timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:8080/vk/friends", nil)
	errorhandler.ErrorHandler(err)

	resp, err := http.DefaultClient.Do(req)
	errorhandler.ErrorHandler(err)

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	errorhandler.ErrorHandler(err)

	fmt.Println("Message: ", string(body))
}

func send() {
	var name string
	var message string

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Printf("Enter your name: ")
		name, _ = reader.ReadString('\n')
		name = strings.TrimSpace(name)

		req := regexp.MustCompile(`^[a-zA-Z]+$`)
		if req.MatchString(name) {
			break
		}
	}

	for {
		fmt.Printf("Enter Your Message: ")
		message, _ = reader.ReadString('\n')
		message = strings.TrimSpace(message)

		if len(message) >= 9 {
			break
		}
	}

	//create body and file
	reqBody := new(bytes.Buffer)
	w := multipart.NewWriter(reqBody)

	file, err := os.Create(name + ".txt")
	errorhandler.ErrorHandler(err)

	_, err = file.WriteString(message)
	errorhandler.ErrorHandler(err)

	formField, err := w.CreateFormFile("file", name+".txt")
	errorhandler.ErrorHandler(err)

	_, err = io.Copy(formField, file)
	errorhandler.ErrorHandler(err)

	w.Close()
	//create request and timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://127.0.0.1:8080/vk/send", reqBody)
	errorhandler.ErrorHandler(err)

	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	errorhandler.ErrorHandler(err)

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	errorhandler.ErrorHandler(err)

	fmt.Println("Message: ", string(body))
}

func Run() {
	for {
		var choice int

		fmt.Println("1. Hello")
		fmt.Println("2. Send")

		fmt.Scanln(&choice)
		if choice == 0 {
			break
		} else if choice == 1 {
			friends()
		} else if choice == 2 {
			send()
		}
	}
}
