package main

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Post struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	Author string `json:"author"`
}

// map вместо slice: быстрее поиск и меньше "туториал-паттерн"
var postsByID = map[int]Post{
	1: {ID: 1, Title: "Первый пост", Body: "Это тест", Author: "Man"},
	2: {ID: 2, Title: "Второй пост", Body: "Go + Gin", Author: "mindcapp"},
}

func GetPostByID(c *gin.Context) {
	idParam := c.Param("id")

	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Некорректный id: ожидаю положительное число"})
		return
	}

	post, ok := postsByID[id]
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Пост с таким id не найден"})
		return
	}

	c.JSON(http.StatusOK, post)
}
