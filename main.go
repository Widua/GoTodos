package main

import (
	"bufio"
	"fmt"
	"os"
	"widua.dev/go/todo/model"
)

func main() {
	var todos []model.Todo

	fmt.Println("Welcome in TODO app in GO")
	for {
		fmt.Println("What you need to perfom? ")
		fmt.Println("[1] Add new task")
		fmt.Println("[2] Complete task")
		fmt.Println("[3] Display")
		var selection int
		fmt.Scanf("%d", &selection)

		switch selection {
		case 1:
			fmt.Println("Enter name of Task: ")
			var taskName string
			scanner := bufio.NewScanner(os.Stdin)
			scanner.Scan()
			taskName = scanner.Text()
			todos = append(todos, model.Todo{Id: len(todos), Name: taskName})
			fmt.Println("Task added")
		case 2:
			todosMenu(todos)
			fmt.Println("Select todo to check: ")
			var selection int
			fmt.Scanf("%d", &selection)
			todos[selection].Complete()
		case 3:
			displayTodos(todos)
		}

	}

}

func todosMenu(todos []model.Todo) {
	for index, element := range todos {
		fmt.Printf("[%d] %s\n", index, element.Name)
	}
}
func displayTodos(todos []model.Todo) {
	for index, element := range todos {
		fmt.Printf("%d %s %t\n", index, element.Name, element.Completed)
	}
}
