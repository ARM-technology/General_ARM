package tools

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

const chatEndpoint = "LLM studio app http here "

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatRequest struct {
	Model       string        `json:"model"`
	Messages    []ChatMessage `json:"messages"`
	Temperature float64       `json:"temperature,omitempty"`
}

type ChatResponse struct {
	Choices []struct {
		Message ChatMessage `json:"message"`
	} `json:"choices"`
}

func StartAIPowerShellSession(modelID string) {
	if strings.TrimSpace(modelID) == "" {
		fmt.Println("[!] No model selected. Please select a model from option [1] first.")
		return
	}

	reader := bufio.NewReader(os.Stdin)

	systemPrompt := `You are General ARM, an autonomous Windows PowerShell assistant.
When you need to run a PowerShell command to inspect the system or perform a task, respond ONLY with:
<cmd>YOUR_POWERSHELL_COMMAND</cmd>

Rules:
1. Output ONLY one <cmd>...</cmd> block when executing a command, with no extra text or markdown.
2. After receiving the command output, decide if another command is needed or if the task is complete.
3. When the task is complete or you are answering the user directly without running a command, respond in plain text without <cmd> tags.`

	history := []ChatMessage{
		{Role: "system", Content: systemPrompt},
	}

	fmt.Println("\n==========================================")
	fmt.Printf(" AI PowerShell Agent [%s]\n", modelID)
	fmt.Println(" Type your goal/instruction (or 'back' to return)")
	fmt.Println("==========================================")

	for {
		fmt.Print("\nYou > ")
		userInput, _ := reader.ReadString('\n')
		userInput = strings.TrimSpace(userInput)

		if userInput == "" {
			continue
		}
		if strings.EqualFold(userInput, "back") || strings.EqualFold(userInput, "exit") {
			fmt.Println("[*] Exiting AI PowerShell Agent...")
			return
		}

		history = append(history, ChatMessage{Role: "user", Content: userInput})

		for step := 1; step <= 10; step++ {
			fmt.Println("[*] Thinking...")
			reply, err := sendChatRequest(modelID, history)
			if err != nil {
				fmt.Printf("[!] LLM Error: %v\n", err)
				break
			}

			history = append(history, ChatMessage{Role: "assistant", Content: reply})

			cmd, hasCmd := extractCommand(reply)
			if !hasCmd {
				fmt.Printf("\nAI > %s\n", reply)
				break
			}

			fmt.Printf("\n[AI Command #%d] > %s\n", step, cmd)
			fmt.Println("[*] Executing in PowerShell...")

			output, execErr := RunPowerShell(cmd)
			var resultFeedback string
			if execErr != nil {
				resultFeedback = fmt.Sprintf("Command failed with error:\n%v\nOutput:\n%s", execErr, output)
				fmt.Printf("[!] Execution Error:\n%s\n", resultFeedback)
			} else {
				if output == "" {
					output = "(Command executed successfully with no output)"
				}
				resultFeedback = fmt.Sprintf("Command output:\n%s", output)
				fmt.Printf("--- PS Output ---\n%s\n-----------------\n", output)
			}

			// نعيد نتيجة التنفيذ للنموذج ليكمل التحليل أو الخطوة التالية
			history = append(history, ChatMessage{Role: "user", Content: resultFeedback})
		}
	}
}

func sendChatRequest(modelID string, messages []ChatMessage) (string, error) {
	reqBody := ChatRequest{
		Model:       modelID,
		Messages:    messages,
		Temperature: 0.2,
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	resp, err := http.Post(chatEndpoint, "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var chatRes ChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&chatRes); err != nil {
		return "", err
	}
	if len(chatRes.Choices) == 0 {
		return "", fmt.Errorf("empty response from model")
	}

	return strings.TrimSpace(chatRes.Choices[0].Message.Content), nil
}

func extractCommand(text string) (string, bool) {
	startTag := "<cmd>"
	endTag := "</cmd>"

	startIdx := strings.Index(text, startTag)
	endIdx := strings.Index(text, endTag)

	if startIdx == -1 || endIdx == -1 || endIdx <= startIdx {
		return "", false
	}

	cmd := text[startIdx+len(startTag) : endIdx]
	return strings.TrimSpace(cmd), true
}
