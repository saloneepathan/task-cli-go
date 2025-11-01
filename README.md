# TaskCLI — A Minimal To-Do Manager in Go

TaskCLI is a simple command-line task manager built with **Go (Golang)**.  
It helps you add, list, mark, and delete tasks directly from your terminal — stored locally in a JSON file.

---

## Features

- Add new tasks with a title and optional priority  
- List all or only pending tasks  
- Mark tasks as completed  
- Delete tasks by ID  
- Persistent storage using a local JSON file  
- Lightweight — built using only Go’s standard library  

---

## Project Structure

```
taskcli/
├── main.go        # Core CLI logic
├── tasks.json     # Local storage (auto-created)
└── README.md
```

---

## ⚙️ Installation

1. Make sure you have **Go 1.20+** installed.

2. Clone this repository:
   ```bash
   git clone https://github.com/saloneepathan/task-cli-go.git
   cd task-cli-go
   ```

3. Run the app directly:
   ```bash
   go run main.go [command] [flags]
   ```

4. (Optional) Build an executable:
   ```bash
   go build -o taskcli
   ./taskcli [command] [flags]
   ```

---

## Usage

### Add a task
```bash
go run main.go add --title "Finish Go project" --priority high
```

### List tasks
```bash
go run main.go list
```

### List all (including completed)
```bash
go run main.go list --all
```

### Mark a task as done
```bash
go run main.go done --id 1
```

### Delete a task
```bash
go run main.go delete --id 1
```

---

## Example Session

```bash
$ go run main.go add --title "Learn Go basics" --priority high
✅ Added: "Learn Go basics" (Priority: high)

$ go run main.go list
🗒  Your Tasks:
[ ] 1. Learn Go basics (Priority: high)

$ go run main.go done --id 1
🎯 Task 1 marked as done.

$ go run main.go list --all
🗒  Your Tasks:
[✔] 1. Learn Go basics (Priority: high)
```

---

## Tech Stack

- **Language:** Go (Golang)
- **Libraries:** Standard library only (`flag`, `encoding/json`, `os`, `time`)
- **Storage:** Local JSON file

---

## Future Improvements

- Background autosave using goroutines  
- Support for due dates  
- Switch to YAML or SQLite backend  
- Port to [Cobra](https://github.com/spf13/cobra) for advanced CLI UX  

--- 

## License

This project is open-source and available under the [MIT License](LICENSE).

---

### Author
**Salonee Pathan**  
💻 GitHub: [@saloneepathan](https://github.com/saloneepathan)
