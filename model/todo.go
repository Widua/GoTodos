package model

import "fmt"

type Todo struct {
	Id        int
	Name      string
	Completed bool
}

func (todo *Todo) Complete() {
	todo.Completed = true
}

func (todo Todo) String() string {
	return fmt.Sprintf("{\"Id\":%d,\"Name:\":\"%s\",\"completed\":%t}", todo.Id, todo.Name, todo.Completed)
}
