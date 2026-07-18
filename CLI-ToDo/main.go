package main

import (
	"fmt"
	"os"

	"github.com/Satvik01000/Go-Learning-Projects/CLI-ToDo/functions"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Please provide a command! (add, list, update, delete)")
		return
	}
	command := os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide a task description.")
			return
		}

		newTask := functions.Task{
			Id:          1,
			Description: os.Args[2],
			Status:      functions.StatusToDo,
		}

		functions.Add(newTask)
		fmt.Println("Successfully added task!")

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Error: Please provide a task description.")
			return
		}
		fmt.Println("Deleting task " + os.Args[2])
	}
}
