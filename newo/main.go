package main

import (
	"database/sql"
	"log"
	"strconv"
	"github.com/gofiber/fiber/v2"
	_ "github.com/go-sql-driver/mysql"
)

type User struct {
	ID       int
	Username string
	Password string
}

var db *sql.DB

func main() {
	var err error


	db, err = sql.Open("mysql", "root:root@tcp(127.0.0.1:3306)/fiberdb")
	if err != nil {
		log.Fatal("❌ Could not connect to MySQL:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("❌ MySQL unreachable:", err)
	}
	log.Println("✅ Connected to MySQL")

	app := fiber.New()


	app.Static("/", "./static")


	app.Post("/register", func(c *fiber.Ctx) error {
		username := c.FormValue("username")
		password := c.FormValue("password")

		if username == "" || password == "" {
			return c.SendString("❌ Both fields are required.")
		}

	
		result, err := db.Exec("INSERT INTO users (username, password) VALUES (?, ?)", username, password)
		if err != nil {
			log.Println("❌ DB Error:", err)
			return c.SendString("❌ Could not save user.")
		}

		id, _ := result.LastInsertId()
		return c.SendString("✅ User registered successfully with ID: " + strconv.Itoa(int(id)))
	})

	log.Fatal(app.Listen(":3000"))
}
