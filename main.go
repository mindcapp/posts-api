package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Post struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Author string `json:"author"`
}

// без бд пока что
var posts = []Post{
	{ID: 1, Title: "Первый пост", Body: "Это тест", Author: "Man"},
	{ID: 2, Title: "Второй пост", Body: "Это тест 2", Author: "Man 1"},
}

func main() {
	
	http.HandleFunc("/posts", getPostHandler)

	log.Println("Server started: http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func getPostHandler(w http.ResponseWriter, r *http.Request) {
	// через GET
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET is allowed", http.StatusMethodNotAllowed)
		return
	}

	// беру айди
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "Missing query param: id", http.StatusBadRequest)
		return
	}

	
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "id must be a number", http.StatusBadRequest)
		return
	}

	
	var found *Post
	for i := range posts {
		if posts[i].ID == id {
			found = &posts[i]
			break
		}
	}
	if found == nil {
		http.Error(w, "Post not found", http.StatusNotFound)
		return
	}

	
	w.Header().Set("Content-Type", "application/json; charset=utf-8")


	//  переход в json
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ") 
	if err := enc.Encode(found); err != nil {
		http.Error(w, "Failed to encode JSON", http.StatusInternalServerError)
		return
	}
}
