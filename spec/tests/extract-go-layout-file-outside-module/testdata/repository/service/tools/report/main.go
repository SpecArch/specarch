package main

import (
	"fmt"

	"example.com/shelf"
	"example.com/shelf/internal/labels"
	"example.com/shelf/internal/store"
)

func main() {
	fmt.Println(labels.Title, shelf.Count(store.Open()))
}
