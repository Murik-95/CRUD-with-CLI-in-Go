package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"

	_ "github.com/lib/pq"
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

var users = []User{}
var nextID int

func getNextID(db *sql.DB) (int, error) {
	var maxID int
	err := db.QueryRow("SELECT COALESCE(MAX(id), 0) FROM users").Scan(&maxID)
	if err != nil {
		return 0, err
	}
	return maxID + 1, nil
}

func main() {
	mux := http.NewServeMux()

	db, err := sql.Open("postgres", "host=localhost port=5432 user=postgres password=123 dbname=learning sslmode=disable")
	if err != nil {
		fmt.Println("Ошибка подключения:", err)
		return
	}

	defer db.Close()

	nextID, err = getNextID(db)
	if err != nil {
		log.Fatal("Не удалось получить следующий ID:", err)
	}

	fmt.Printf("Следующий ID для нового пользователя: %d\n", nextID)

	mux.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		if r.Method == http.MethodGet {
			usersDate, err := db.Query("SELECT * FROM users")
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}

			defer usersDate.Close()

			for usersDate.Next() {
				var u User

				err := usersDate.Scan(&u.ID, &u.Name, &u.Age)

				if err != nil {
					fmt.Println(err)
					continue
				}

				users = append(users, u)
			}
			json.NewEncoder(w).Encode(users)
			return
		}

		if r.Method == http.MethodPost {
			var user User

			json.NewDecoder(r.Body).Decode(&user)

			user.ID = nextID
			nextID++

			users = append(users, user)

			json.NewEncoder(w).Encode(user)
			return
		}
	})

	mux.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		idStr := strings.TrimPrefix(r.URL.Path, "/users/")
		id, _ := strconv.Atoi(idStr)

		for _, u := range users {
			if u.ID == id {
				if r.Method == http.MethodGet {
					json.NewEncoder(w).Encode(u)
					return
				}
				// if r.Method == http.MethodPut {

				// 	var updated User

				// 	json.NewDecoder(r.Body).Decode(&updated)

				// 	users[i].Name = updated.Name
				// 	users[i].Age = updated.Age

				// 	json.NewEncoder(w).Encode(users[i])
				// 	return
				// }
				// if r.Method == http.MethodDelete {
				// 	users = append(users[:i], users[i+1:]...)
				// 	w.WriteHeader(http.StatusNoContent)
				// 	return
				// }
			}
		}
		http.NotFound(w, r)
	})

	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Println("Server started on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Сбой сервера: ", err)
		}
	}()

	// Консольный интерфейс для управления пользователями
	fmt.Println("Консольное управление пользователями. Доступные команды:")
	fmt.Println("add <name> <age> — добавить пользователя")
	fmt.Println("update <id> <name> <age> — обновить пользователя")
	fmt.Println("delete <id> — удалить пользователя")
	fmt.Println("list — показать всех пользователей")
	fmt.Println("quit — выход")

	var command string
	for {
		fmt.Print("\nВведите команду: ")
		fmt.Scan(&command)

		switch command {
		case "add":
			var name string
			var age int
			fmt.Print("Имя: ")
			fmt.Scan(&name)
			fmt.Print("Возраст: ")
			fmt.Scan(&age)

			newUser := User{
				ID:   nextID,
				Name: name,
				Age:  age,
			}

			users = append(users, newUser)
			nextID++

			_, err := db.Exec(`INSERT INTO users (name, age) VALUES ($1, $2)`, newUser.Name, newUser.Age)

			if err != nil {
				log.Println("Не удалось добавить пользователя: ", err)
			}

			fmt.Printf("Добавлен пользователь: ID=%d, Имя=%s, Возраст=%d\n", newUser.ID, newUser.Name, newUser.Age)

		case "update":
			var id int
			var name string
			var age int
			fmt.Print("ID пользователя: ")
			fmt.Scan(&id)
			fmt.Print("Новое имя: ")
			fmt.Scan(&name)
			fmt.Print("Новый возраст: ")
			fmt.Scan(&age)

			upd, err := db.Exec(`UPDATE users SET name = $2, age = $3 WHERE id = $1`, id, name, age)

			if err != nil {
				log.Fatal("Произошла ошибка с обновлением: ", err)
			}

			count, _ := upd.RowsAffected()
			fmt.Println("Обновлено строк:", count)

		case "delete":
			var id int
			fmt.Print("ID пользователя для удаления: ")
			fmt.Scan(&id)

			found := false
			for i := range users {
				if users[i].ID == id {
					users = append(users[:i], users[i+1:]...)
					fmt.Printf("Удален пользователь ID=%d\n", id)
					_, err := db.Exec("DELETE FROM users WHERE id = $1", id)

					if err != nil {
						log.Fatal("Произошла ошибка с удалением: ", err)
					}

					found = true
					break
				}
			}
			if !found {
				fmt.Printf("Пользователь с ID=%d не найден\n", id)
			}

		case "list":
			usersDate, err := db.Query("SELECT * FROM users")

			if err != nil {
				log.Fatal("Ошибка БД: ", err)
			}

			fmt.Println("Список пользователей:")
			for usersDate.Next() {
				var u User

				err := usersDate.Scan(&u.ID, &u.Name, &u.Age)

				if err != nil {
					log.Println("Данные не подходят:", err)
					continue
				}

				users := append(users, u)

				for _, u := range users {
					fmt.Printf("ID: %d, Имя: %s, Возраст: %d\n", u.ID, u.Name, u.Age)

				}
			}
		case "quit":
			fmt.Println("Завершение работы...")
			return

		default:
			fmt.Println("Неизвестная команда. Попробуйте: add, update, delete, list, quit")
		}
	}
}
