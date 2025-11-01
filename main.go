package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"
)

type Task struct {
	ID        int       `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	Priority  string    `json:"priority,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

var tasksFile = "tasks.json"

// Load all tasks from JSON file
func loadTasks() ([]Task, error) {
	file, err := os.ReadFile(tasksFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []Task{}, nil // no file yet
		}
		return nil, err
	}
	var tasks []Task
	err = json.Unmarshal(file, &tasks)
	return tasks, err
}

// Save all tasks to JSON file
func saveTasks(tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(tasksFile, data, 0644)
}

// Add a new task
func addTask(title string, priority string) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	newTask := Task{
		ID:        len(tasks) + 1,
		Title:     title,
		Done:      false,
		Priority:  priority,
		CreatedAt: time.Now(),
	}

	tasks = append(tasks, newTask)
	err = saveTasks(tasks)
	if err != nil {
		return err
	}

	fmt.Printf("✅ Added: \"%s\" (Priority: %s)\n", title, priority)
	return nil
}

// List all tasks
func listTasks(showAll bool) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		fmt.Println("No tasks yet!")
		return nil
	}

	fmt.Println("🗒  Your Tasks:")
	for _, t := range tasks {
		if !showAll && t.Done {
			continue
		}
		status := " "
		if t.Done {
			status = "✔"
		}
		fmt.Printf("[%s] %d. %s (Priority: %s)\n", status, t.ID, t.Title, t.Priority)
	}
	return nil
}

// Mark a task as done
func markDone(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Done = true
			err = saveTasks(tasks)
			if err != nil {
				return err
			}
			fmt.Printf("🎯 Task %d marked as done.\n", id)
			return nil
		}
	}

	return fmt.Errorf("task %d not found", id)
}

// Delete a task
func deleteTask(id int) error {
	tasks, err := loadTasks()
	if err != nil {
		return err
	}

	newTasks := []Task{}
	found := false
	for _, t := range tasks {
		if t.ID != id {
			newTasks = append(newTasks, t)
		} else {
			found = true
		}
	}

	if !found {
		return fmt.Errorf("task %d not found", id)
	}

	err = saveTasks(newTasks)
	if err != nil {
		return err
	}

	fmt.Printf("🗑️  Deleted task %d\n", id)
	return nil
}

func main() {
	addCmd := flag.NewFlagSet("add", flag.ExitOnError)
	addTitle := addCmd.String("title", "", "Title of the task")
	addPriority := addCmd.String("priority", "normal", "Priority: low, normal, high")

	doneCmd := flag.NewFlagSet("done", flag.ExitOnError)
	doneID := doneCmd.Int("id", 0, "ID of the task to mark as done")

	deleteCmd := flag.NewFlagSet("delete", flag.ExitOnError)
	deleteID := deleteCmd.Int("id", 0, "ID of the task to delete")

	listCmd := flag.NewFlagSet("list", flag.ExitOnError)
	listAll := listCmd.Bool("all", false, "Show all tasks including completed")

	if len(os.Args) < 2 {
		fmt.Println("Usage: taskcli [add|list|done|delete] [options]")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "add":
		addCmd.Parse(os.Args[2:])
		if *addTitle == "" {
			fmt.Println("❗ Please provide a task title using --title")
			os.Exit(1)
		}
		err := addTask(*addTitle, *addPriority)
		if err != nil {
			fmt.Println("Error:", err)
		}

	case "list":
		listCmd.Parse(os.Args[2:])
		err := listTasks(*listAll)
		if err != nil {
			fmt.Println("Error:", err)
		}

	case "done":
		doneCmd.Parse(os.Args[2:])
		if *doneID == 0 {
			fmt.Println("❗ Please provide a task ID using --id")
			os.Exit(1)
		}
		err := markDone(*doneID)
		if err != nil {
			fmt.Println("Error:", err)
		}

	case "delete":
		deleteCmd.Parse(os.Args[2:])
		if *deleteID == 0 {
			fmt.Println("❗ Please provide a task ID using --id")
			os.Exit(1)
		}
		err := deleteTask(*deleteID)
		if err != nil {
			fmt.Println("Error:", err)
		}

	default:
		fmt.Println("Unknown command:", os.Args[1])
		fmt.Println("Usage: taskcli [add|list|done|delete] [options]")
	}
}
