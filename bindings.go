package main

import (
	"fmt"
)

type Todo struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
	Done bool   `json:"done"`
}

var todos []Todo
var nextID = 1

func exposeGolangToJs(w *Window) {
	// ---- Bindings exposed to JS ----
	w.Bind("listTodos", func() ([]Todo, error) {
		return todos, nil
	})

	w.Bind("addTodo", func(text string) (Todo, error) {
		t := Todo{ID: nextID, Text: text, Done: false}
		nextID++
		todos = append(todos, t)
		return t, nil
	})

	w.Bind("toggleTodo", func(id int, done bool) (Todo, error) {
		for i, t := range todos {
			if t.ID == id {
				todos[i].Done = done

				fmt.Println(todos[i].Text, "Marked as", done)

				return todos[i], nil
			}
		}
		return Todo{}, fmt.Errorf("todo not found")
	})

	w.Bind("deleteTodo", func(id int) (bool, error) {
		for i, t := range todos {
			if t.ID == id {
				todos = append(todos[:i], todos[i+1:]...)
				return true, nil
			}
		}
		return false, fmt.Errorf("todo not found")
	})
}
