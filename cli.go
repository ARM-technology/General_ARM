package main

import (
	t "GeneralERM/tools"
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// StartCLI launches the interactive terminal interface for General ARM
func StartCLI() {
	reader := bufio.NewReader(os.Stdin)
	selectedModel := ""

	printBanner()

	for {
		fmt.Println("\n==========================================")
		if selectedModel != "" {
			fmt.Printf(" Active Model: [%s]\n", selectedModel)
		} else {
			fmt.Println(" Active Model: [None Selected]")
		}
		fmt.Println("==========================================")
		fmt.Println(" [1] List & Select LM Studio Model")
		fmt.Println(" [2] Execute PowerShell Command (Manual)")
		fmt.Println(" [3] AI PowerShell Agent (Interactive)")
		fmt.Println(" [0] Exit")
		fmt.Print("\nGeneral-ARM > ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			selectedModel = handleSelectModel(reader, selectedModel)
		case "2":
			handlePowerShell(reader)
		case "3":
			t.StartAIPowerShellSession(selectedModel)
		case "0", "exit", "quit":
			fmt.Println("\n[!] Shutting down General ARM. Goodbye.")
			return
		default:
			fmt.Println("\n[!] Invalid option. Please choose 1, 2, 3, or 0.")
		}
	}
}

func printBanner() {
	fmt.Println("==========================================")
	fmt.Println("        GENERAL ARM - CLI INTERFACE       ")
	fmt.Println("==========================================")
}

func handleSelectModel(reader *bufio.Reader, currentModel string) string {
	fmt.Println("\n[*] Fetching models from LM Studio...")
	models, err := t.GetModels()
	if err != nil {
		fmt.Printf("[!] Error: %v\n", err)
		return currentModel
	}

	if len(models) == 0 {
		fmt.Println("[!] No models loaded in LM Studio.")
		return currentModel
	}

	fmt.Println("\nAvailable Models:")
	for i, m := range models {
		fmt.Printf(" [%d] %s\n", i+1, m)
	}
	fmt.Println(" [0] Cancel")

	fmt.Print("\nSelect model number > ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(input)

	idx, err := strconv.Atoi(input)
	if err != nil || idx < 0 || idx > len(models) {
		fmt.Println("[!] Invalid selection.")
		return currentModel
	}

	if idx == 0 {
		return currentModel
	}

	chosen := models[idx-1]
	fmt.Printf("[+] Model selected: %s\n", chosen)
	return chosen
}

func handlePowerShell(reader *bufio.Reader) {
	fmt.Print("\nPS Command > ")
	cmd, _ := reader.ReadString('\n')
	cmd = strings.TrimSpace(cmd)

	if cmd == "" {
		fmt.Println("[!] Empty command.")
		return
	}

	fmt.Println("[*] Executing...")
	output, err := t.RunPowerShell(cmd)
	if err != nil {
		fmt.Printf("[!] Error: %v\n", err)
		return
	}

	fmt.Println("\n--- Output ---")
	fmt.Println(output)
	fmt.Println("--------------")
}
