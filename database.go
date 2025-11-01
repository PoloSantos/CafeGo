package main

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

type Product struct {
	Id          int
	Name        string
	Price       int
	Description string
}

type CartItem struct {
	Id          int
	UserId      int
	ProductId   int
	Quantity    int
	ProductName string
}

type Session struct {
	Token  string
	UserId int
}

var database *sql.DB

var seedUsers = []User{
	{
		Id:       1,
		Username: "zagreus",
		Password: "cerberus",
	},
	{
		Id:       2,
		Username: "melinoe",
		Password: "b4d3ec1",
	},
}
var seedProducts = []Product{
	{Id: 1, Name: "Americano", Price: 100, Description: "Espresso, diluted for a lighter experience"},
	{Id: 2, Name: "Cappuccino", Price: 110, Description: "Espresso with steamed milk"},
	{Id: 3, Name: "Espresso", Price: 90, Description: "A strong shot of coffee"},
	{Id: 4, Name: "Macchiato", Price: 120, Description: "Espresso with a small amount of milk"},
}

func initDB() {
	db, err := sql.Open("sqlite3", "./db")
	if err != nil {
		log.Fatal(err)
	}
	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	database = db

	queries := []string{
		"CREATE TABLE IF NOT EXISTS cgo_user (username TEXT, password TEXT)",
		"CREATE TABLE IF NOT EXISTS cgo_product (name TEXT, price INTEGER, description TEXT)",
		"CREATE TABLE IF NOT EXISTS cgo_session (token TEXT, user_id INTEGER)",
		"CREATE TABLE IF NOT EXISTS cgo_cart_item (product_id INTEGER, quantity INTEGER, user_id INTEGER)",
		"CREATE TABLE IF NOT EXISTS cgo_transaction (user_id INTEGER, created_at TEXT)",
		"CREATE TABLE IF NOT EXISTS cgo_line_item (transaction_id INTEGER, product_id INTEGER, quantity INTEGER)",
	}
	for _, q := range queries {
		_, err := db.Exec(q)
		if err != nil {
			log.Fatal(err)
		}
	}

	// --- Seed Users ---
	var count int
	q := "SELECT COUNT(*) FROM cgo_user"
	err = db.QueryRow(q).Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	if count == 0 {
		q = "INSERT INTO cgo_user (username, password) VALUES (?, ?)"
		for _, u := range seedUsers {
			_, err = db.Exec(q, u.Username, u.Password)
			if err != nil {
				log.Fatal(err)
			}
		}
	}

	// --- Seed Products ---
	q = "SELECT COUNT(*) FROM cgo_product"
	err = db.QueryRow(q).Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	if count == 0 {
		q = "INSERT INTO cgo_product (name, price, description) VALUES (?, ?, ?)"
		for _, p := range seedProducts {
			_, err = db.Exec(q, p.Name, p.Price, p.Description)
			if err != nil {
				log.Fatal(err)
			}
		}
	}
}

func getProducts() []Product {
	var result []Product
	q := "SELECT rowid, name, price, description FROM cgo_product"
	rows, err := database.Query(q)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var product Product
		err = rows.Scan(&product.Id, &product.Name, &product.Price, &product.Description)
		if err != nil {
			log.Fatal(err)
		}
		result = append(result, product)
	}
	return result
}

func createCartItem(userId int, productId int, quantity int) {
	q := "INSERT INTO cgo_cart_item (user_id, product_id, quantity) VALUES (?, ?, ?)"
	_, err := database.Exec(q, userId, productId, quantity)
	if err != nil {
		log.Fatal(err)
	}
}

func getCartItemsByUser(user User) []CartItem {
	userId := user.Id
	q := `
	SELECT
		cgo_cart_item.rowid,
		cgo_cart_item.user_id,
		cgo_cart_item.product_id,
		cgo_cart_item.quantity,
		cgo_product.name
	FROM cgo_cart_item
	LEFT JOIN cgo_product ON cgo_cart_item.product_id = cgo_product.rowid
	WHERE cgo_cart_item.user_id = ?
	`
	rows, err := database.Query(q, userId)
	if err == sql.ErrNoRows {
		return []CartItem{}
	} else if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	var result []CartItem
	for rows.Next() {
		var cartItem CartItem
		rows.Scan(&cartItem.Id, &cartItem.UserId, &cartItem.ProductId, &cartItem.Quantity, &cartItem.ProductName)
		result = append(result, cartItem)
	}
	return result
}

func getTransactionsByUser(user User) []Transaction {
	userId := user.Id

	q := "SELECT rowid, created_at FROM cgo_transaction WHERE user_id = ? ORDER BY created_at DESC"
	rows, err := database.Query(q, userId)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	var transactions []Transaction
	for rows.Next() {
		var t Transaction
		err = rows.Scan(&t.Id, &t.CreatedAt)
		if err != nil {
			log.Fatal(err)
		}

		itemQ := `
		SELECT cgo_product.name, cgo_line_item.quantity
		FROM cgo_line_item
		JOIN cgo_product ON cgo_line_item.product_id = cgo_product.rowid
		WHERE cgo_line_item.transaction_id = ?
		`
		itemRows, err := database.Query(itemQ, t.Id)
		if err != nil {
			log.Fatal(err)
		}
		defer itemRows.Close()

		var items []LineItem
		for itemRows.Next() {
			var li LineItem
			err = itemRows.Scan(&li.ProductName, &li.Quantity)
			if err != nil {
				log.Fatal(err)
			}
			items = append(items, li)
		}
		t.Items = items
		transactions = append(transactions, t)
	}

	return transactions
}

func setSession(token string, user User) {
	q := "INSERT INTO cgo_session (token, user_id) VALUES (?, ?)"
	_, err := database.Exec(q, token, user.Id)
	if err != nil {
		log.Fatal(err)
	}
}

func getUserFromSessionToken(token string) User {
	q := `
	SELECT
		cgo_session.user_id,
		cgo_user.username,
		cgo_user.password
	FROM cgo_session
	INNER JOIN cgo_user
	ON cgo_session.user_id = cgo_user.rowid
	WHERE cgo_session.token = ?
	LIMIT 1;
	`
	var user User
	err := database.QueryRow(q, token).Scan(&user.Id, &user.Username, &user.Password)
	if err == sql.ErrNoRows {
		return User{}
	} else if err != nil {
		log.Fatal(err)
	}
	return user
}
