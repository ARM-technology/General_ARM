# General ARM

**General ARM** is a lightweight command-line agent written in Go that lets a local LLM operate your Windows machine through PowerShell. You describe a goal in plain language, the model decides which PowerShell commands to run, reads their output, and keeps going until the task is done.

It talks to models served by [LM Studio](https://lmstudio.ai/) through its OpenAI-compatible local API, so everything runs on your own device with no cloud service involved.

> **Status:** v1 beta

---

## ⚠️ Safety warning

In agent mode, **commands written by the model are executed immediately, with your user's permissions and without asking for confirmation.** A model can make mistakes or misread your request.

- Use a capable, well-tested model.
- Try it in a virtual machine or a test account first.
- Do not run it as Administrator.
- Keep important data backed up.

You are responsible for anything the agent runs on your machine.

---

## Features

- **Model picker**: lists the models currently loaded in LM Studio and lets you choose one from the terminal.
- **Manual PowerShell mode**: run a single PowerShell command yourself and see its output.
- **AI PowerShell agent**: give a goal in natural language and the model plans and executes commands step by step.
  - Up to **10 command steps** per instruction.
  - Command output and errors are fed back to the model so it can adjust.
  - Conversation history is kept for the whole agent session.
- Simple interactive menu, no configuration files.
- Single dependency-free binary (Go standard library only).

---

## How it works

```
 You ──► goal ──► LLM (LM Studio) ──► <cmd>Get-Process</cmd>
                      ▲                      │
                      │                      ▼
              command output  ◄────── PowerShell executes
```

1. The model is given a system prompt that tells it to reply with exactly one `<cmd>...</cmd>` block whenever it wants to run a command.
2. General ARM extracts the command, runs it with `powershell -NoProfile -NonInteractive -Command`, and sends the output (or error) back to the model.
3. This repeats until the model answers in plain text without a `<cmd>` block, which is treated as the final answer, or until the 10-step limit is reached.

---

## Requirements

| Requirement | Details |
|---|---|
| OS | Windows (uses `powershell`) |
| Go | 1.26.5 or newer (see `go.mod`) |
| LM Studio | Running with the local server enabled and at least one model loaded |

> General ARM expects the LM Studio server at **`http://localhost:1235`**. LM Studio's default port is `1234`, so either change the port in LM Studio's server settings to `1235` or edit the endpoint constants in `tools/getmodels.go` and `tools/useaipowershell.go`.

---

## Installation

```bash
git clone https://github.com/ARM-technology/General_ARM.git
cd General_ARM
go build -o general-arm.exe .
```

Or run it directly without building:

```bash
go run .
```

---

## Usage

1. Open LM Studio, load a model, and start the local server on port `1235`.
2. Launch General ARM:

   ```bash
   ./general-arm.exe
   ```

3. You will see the main menu:

   ```
   ==========================================
    Active Model: [None Selected]
   ==========================================
    [1] List & Select LM Studio Model
    [2] Execute PowerShell Command (Manual)
    [3] AI PowerShell Agent (Interactive)
    [0] Exit
   ```

| Option | What it does |
|---|---|
| `1` | Fetches the loaded models from LM Studio and lets you pick the active one. **Required before using option 3.** |
| `2` | Prompts for a PowerShell command, runs it, and prints the output. |
| `3` | Starts the AI agent session. Type a goal; type `back` or `exit` to return to the menu. |
| `0` | Exits the program. |

### Example agent session

```
You > How much free space is left on my C: drive?

[*] Thinking...

[AI Command #1] > Get-PSDrive C | Select-Object Used,Free
[*] Executing in PowerShell...
--- PS Output ---
...
-----------------

AI > Your C: drive has about XX GB free.
```

---

## Project structure

```
.
├── main.go                  # Entry point
├── cli.go                   # Interactive menu and model selection
├── go.mod
└── tools/
    ├── getmodels.go         # Queries LM Studio for available models
    ├── powershell.go        # Runs a PowerShell command and captures output
    └── useaipowershell.go   # LLM agent loop (chat requests, <cmd> parsing)
```

---

## Limitations

- Windows only, since it depends on `powershell`.
- LM Studio endpoint (`localhost:1235`) is hard-coded.
- No confirmation step or command allow-list before execution.
- No streaming responses; each model reply is shown once complete.
- Agent quality depends heavily on the model you choose; small models may ignore the `<cmd>` format.

---

## Contributing

Issues and pull requests are welcome. If you plan a larger change, please open an issue first to discuss it.

