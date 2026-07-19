package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"bufio"

	"github.com/dhruvpurohit2k/dsa-learner/internal/llm"
)

func main(){
	fmt.Println("We are testing the llm reponse")
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("Enter your prompt : ")
	prompt, _ := reader.ReadString('\n')
	if strings.Trim(prompt, " ") == ""{
		fmt.Println("EMPTY STRING")
		return 
	}
	ollamaProvider := llm.GetOllamaProvider("http://localhost:11434/api/chat")

	chatRequest := &llm.ChatRequest{
		Model: "qwen3:8b",
		Messages: []llm.Message{
			{
				Role: "system",
				Content: "Your a program that echos back the given text back in ascii binary representation. But every char is separated by a comma and the space remains as a space. Do not write anything else just the binary representation",
			},
				{
					Role : "user",
					Content: prompt,
				},
		},
	}

	response,err := ollamaProvider.Chat(context.TODO(), *chatRequest)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("RESPONSE IS : ")
	fmt.Println(response.Message.Content)
}
