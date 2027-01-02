package main

import (
	"fmt"

	"example.com/shelf"
	"example.com/shelf/internal/audit"
	"example.com/shelf/internal/store"
)

func main() {
	audit.Note("count")
	fmt.Println(shelf.Count(store.Open()))
}
