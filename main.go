package main

import (
	"bufio"
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"
)

// readPrompt users input prompt
func readPrompt() (string, error) {
	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	return strings.TrimSpace(input), err
}

func main() {

	// init genai client
	ctx := context.Background()
	client, err := genai.NewClient(ctx, option.WithAPIKey(os.Getenv("GEMINI_API_KEY")))
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	// init model
	model := client.GenerativeModel("gemini-2.5-flash")
	// start chat with session history
	cs := model.StartChat()

	// chat
	for {
		fmt.Printf("%v", "You: ")
		input, err := readPrompt()
		if err != nil {
			fmt.Printf("Error reading input: %v\n", err)
			continue
		}
		if strings.ToLower(input) == "exit" || strings.ToLower(input) == "bye" {
			break
		}
		fmt.Println("*****************")
		fmt.Printf("Gemini: ")
		iter := cs.SendMessageStream(ctx, genai.Text(input))
		for {
			resp, err := iter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				fmt.Printf("\nError receiving stream: %v\n", err)
				break
			}
			if len(resp.Candidates) > 0 && len(resp.Candidates[0].Content.Parts) > 0 {
				fmt.Printf("%v", resp.Candidates[0].Content.Parts[0])
			}
		}
		fmt.Println("\n*****************")
	}
}
