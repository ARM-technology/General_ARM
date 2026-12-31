# General ARM

**General ARM** is a personal research project written in Go, aimed at exploring the possibility of giving local AI models direct control over a computer and the Windows operating system.

The project connects local LLMs through LM Studio, enabling them to understand natural language instructions and execute tasks using PowerShell.

> **Status:** Under Development & Research

---

## Features

- Run local AI models through LM Studio.
- Select models directly from the application.
- Execute PowerShell commands manually.
- AI agent that performs tasks based on natural language instructions.
- Analyze execution results and automatically continue working.
- Maintain conversation context throughout the session.
- Multi-step execution.

---

## How It Works

1. The model receives the user's goal.
2. It analyzes the request and determines the appropriate commands.
3. It executes commands through PowerShell.
4. It analyzes the results and continues until the task is completed.

---

## Requirements

| Requirement | Details |
|---|---|
| Operating System | Windows |
| Programming Language | Go 1.26.5+ |
| AI Runtime | LM Studio |
| API | OpenAI-Compatible API |

Default connection endpoint:

`http://localhost:1235`

---

## Installation

```bash
git clone https://github.com/ARM-technology/General_ARM.git
cd General_ARM
go build -o general-arm.exe .
```

## Running

```bash
./general-arm.exe
```

---

## Project Structure

```text
General_ARM/
├── main.go
├── cli.go
├── go.mod
└── tools/
    ├── getmodels.go
    ├── powershell.go
    └── useaipowershell.go
```

---

## Research Direction

Exploring the development of autonomous AI agents capable of interacting with the operating system, managing system resources, executing complex tasks, and investigating the possibilities of multi-agent systems.

---

**Security Warning:** The agent can execute commands with the current user's permissions without prior confirmation. Use with caution, preferably testing in a virtual environment.
