package main

import (
	"ZadanieTest/Sohranenie"
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func VivodVsexAvtorov(aut *gin.Context) {
	authors, err := Sohranenie.VivodAuthors()
	if err != nil {
		log.Fatalf("Не удалось получить авторов: %v", err)
	}
	if len(authors) == 0 {
		fmt.Println("Список авторов пуст.")
		return
	}
	//
	aut.JSON(http.StatusOK, gin.H{
		"Список авторов:": "",
	})
	for _, author := range authors {
		aut.JSON(http.StatusOK, gin.H{
			"--": author,
		})

	}
}

func VivodKnig(knig *gin.Context) {

	fmt.Print("Введите id автора для просмотра книг: ")
	var id Sohranenie.RequestBody
	err := knig.ShouldBindJSON(&id)
	if err != nil {
		knig.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат. Ожидается JSON с полем 'ID'.",
		})
		return
	}

	knigki, err := Sohranenie.VivodBook(id.ID)
	if err != nil {
		knig.JSON(http.StatusOK, gin.H{
			"Данный автор:": "НЕ НАЙДЕН",
		})
		return
	}
	if len(knigki) == 0 {
		knig.JSON(http.StatusOK, gin.H{
			"Список книг:": "ПУСТО",
		})
		return
	}
	knig.JSON(http.StatusOK, gin.H{
		"Список авторов:": "",
	})
	for _, knigi := range knigki {
		knig.JSON(http.StatusOK, gin.H{
			"книга": knigi,
		})
	}

}

func CreateDanniiAuthor(aut *gin.Context) {
	var imia Sohranenie.Author
	err := aut.ShouldBindJSON(&imia)
	if err != nil {
		aut.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат. Ожидается JSON с полем 'Name'.",
		})
		return
	}

	name := imia.Name
	NewAuthorDanni, err := Sohranenie.NewAuthor(name)

	if err != nil {
		aut.JSON(http.StatusOK, gin.H{
			"Ошибка": "Нет данных автора",
		})
	}
	err = Sohranenie.DobavAuthor(NewAuthorDanni)
	if err != nil {
		aut.JSON(http.StatusOK, gin.H{
			"Ошибка": "Не удалось сохранить данные",
		})
	}
	aut.JSON(http.StatusOK, gin.H{
		"Успешно:": "Данные автора сохранены",
	})

}

func CreateDanniiBooks(bok *gin.Context) {
	var knijka Sohranenie.Books
	err := bok.ShouldBindJSON(&knijka)
	if err != nil {
		bok.JSON(http.StatusBadRequest, gin.H{
			"Ошибка": "Некорректный формат. Ожидается JSON с полями 'nazvanie', 'about', 'authorID'.",
		})
	}
	nazvanie := knijka.Nazvaie
	about := knijka.About
	authorID := knijka.AuthorID
	NewBookDanni, err := Sohranenie.NewBook(nazvanie, about, authorID)
	if err != nil {
		fmt.Print("Не достаточно данных для создания записи")
		return
	}
	err = Sohranenie.DobavBook(NewBookDanni)
	if err != nil {
		fmt.Print("Не удалось сохранить данные")
		return
	}
	bok.JSON(http.StatusOK, gin.H{
		"Успешно:": "Данные книги сохранены",
	})
}

func YdalenieAuthor(y *gin.Context) {
	var id Sohranenie.RequestBody
	err := y.ShouldBindJSON(&id)
	if err != nil {
		y.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат. Ожидается JSON с полем 'ID'.",
		})
		return
	}
	err = Sohranenie.DeleteAuthor(id.ID)
	if err != nil {

		fmt.Println("Не удалось удалить Автора")
	}
	y.JSON(http.StatusOK, gin.H{
		"Успешно:": "Данные автора удалены",
	})

}

func YdalenieBook(y *gin.Context) {
	var id Sohranenie.RequestBody
	err := y.ShouldBindJSON(&id)
	if err != nil {
		y.JSON(http.StatusBadRequest, gin.H{
			"error": "Некорректный формат. Ожидается JSON с полем 'ID'.",
		})
		return
	}
	//
	err = Sohranenie.DeliteBook(id.ID)
	if err != nil {
		fmt.Println("Не удалось удалить книгу")
	}
	y.JSON(http.StatusOK, gin.H{
		"Успешно:": "Данные книги удалены",
	})
}
