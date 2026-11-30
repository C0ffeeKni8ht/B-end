package main

import (
	"fmt"
	"log"

	"lab8/config"
	"lab8/models"
)

func main() {
	db, err := models.OpenDB(config.DSN())
	check(err)
	defer db.Close()
	app := models.NewApp(db)

	title("READ: дані з бази")
	fmt.Println("Categories:")
	app.Categories.DisplayAll()
	fmt.Println("Elements:")
	app.Elements.DisplayAll(app.Categories)
	fmt.Println("Parameters:")
	app.Parameters.DisplayAll()
	fmt.Println("ElementParameters:")
	app.ElementParameters.DisplayAll(app.Elements, app.Parameters)

	title("CREATE: параметр, елемент і значення параметра (INSERT, id від AUTO_INCREMENT)")
	paramID, err := app.Parameters.Add(models.Data{"name": "Розмір стека", "units": "байт"})
	check(err)
	elementID, err := app.Elements.Add(models.Data{
		"name": "PUSHA", "syntax": "PUSHA", "example": "pusha", "categoryId": 6,
	})
	check(err)
	linkID, err := app.ElementParameters.Add(models.Data{
		"elementId": elementID, "parameterId": paramID, "value": "32",
	})
	check(err)
	fmt.Printf("Створено: параметр id=%d, елемент id=%d, зв'язок id=%d\n", paramID, elementID, linkID)
	app.ElementParameters.DisplayAll(app.Elements, app.Parameters)

	title("UPDATE")
	found, err := app.Elements.UpdateByID(models.Data{
		"id": elementID, "name": "PUSHAD", "syntax": "PUSHAD", "example": "pushad", "categoryId": 6,
	})
	check(err)
	fmt.Println("UpdateByID(елемент):", found)
	found, err = app.Elements.UpdateByID(models.Data{"id": 999999, "name": "X"})
	check(err)
	fmt.Println("UpdateByID(неіснуючий id):", found)
	app.Elements.Get(elementID).DisplayData(app.Categories)

	title("FOREIGN KEY: спроба додати елемент з неіснуючою категорією")
	_, err = app.Elements.Add(models.Data{
		"name": "BAD", "syntax": "BAD", "example": "bad", "categoryId": 9999,
	})
	fmt.Println("Помилка від СУБД:", err)

	title("FOREIGN KEY: спроба видалити категорію, у якій є елементи")
	_, err = app.Categories.DeleteByID(6)
	fmt.Println("Помилка від СУБД:", err)

	title("ON DELETE CASCADE: видаляємо елемент — його значення параметрів зникають самі")
	fmt.Println("Зв'язок до видалення існує:", app.ElementParameters.Get(linkID) != nil)
	found, err = app.DeleteElement(elementID)
	check(err)
	fmt.Println("DeleteElement:", found)
	fmt.Println("Зв'язок після видалення існує:", app.ElementParameters.Get(linkID) != nil)

	title("USERS: пароль зберігається лише як хеш")
	_, err = app.Users.Create("demo_user", "secret123")
	check(err)
	u := app.Users.FindByLogin("demo_user")
	fmt.Println("Хеш у базі:", u.PasswordHash())
	fmt.Println("Правильний пароль:", models.CheckPassword("secret123", u.PasswordHash()))
	fmt.Println("Неправильний пароль:", models.CheckPassword("wrong", u.PasswordHash()))
	_, err = app.Users.Create("demo_user", "other123")
	fmt.Println("Дублікат логіна, помилка від СУБД:", err)
	_, err = db.Exec("DELETE FROM users WHERE login = ?", "demo_user")
	check(err)

	title("Прибирання: видаляємо створений параметр")
	found, err = app.DeleteParameter(paramID)
	check(err)
	fmt.Println("DeleteParameter:", found)
}

func title(s string) { fmt.Printf("\n=== %s ===\n", s) }

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
