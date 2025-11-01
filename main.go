package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type CartPageData struct {
	CartItems []CartItem
	User      User
}

type LineItem struct {
	ProductName string
	Quantity    int
}

type Transaction struct {
	Id        int
	CreatedAt string
	Items     []LineItem
}

type IndexPageData struct {
	Username string
	Products []Product
}

type User struct {
	Id       int
	Username string
	Password string
}

func getUsers() []User {
	var result []User
	q := "SELECT rowid, username, password FROM cgo_user"
	rows, err := database.Query(q)
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
		var user User
		err = rows.Scan(&user.Id, &user.Username, &user.Password)
		if err != nil {
			log.Fatal(err)
		}
		result = append(result, user)
	}
	return result
}

var sessions = []Session{}

func getSessions() []Session {
	return sessions
}

func generateSessionToken() string {
	rawBytes := make([]byte, 16)
	_, err := rand.Read(rawBytes)
	if err != nil {
		log.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(rawBytes)
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		log.Fatal(err)
	}
	cookies := r.Cookies()
	var sessionToken string
	for _, cookie := range cookies {
		if cookie.Name == "cafego_session" {
			sessionToken = cookie.Value
			break
		}
	}
	user := getUserFromSessionToken(sessionToken)
	sampleProducts := getProducts()
	samplePageData := IndexPageData{Username: user.Username, Products: sampleProducts}
	err = tmpl.Execute(w, samplePageData)
	if err != nil {
		log.Fatal(err)
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("./templates/login.html")
		if err != nil {
			log.Fatal(err)
		}
		err = tmpl.Execute(w, nil)
		if err != nil {
			log.Fatal(err)
		}
	} else if r.Method == "POST" {
		rUsername := r.FormValue("username")
		rPassword := r.FormValue("password")
		var user User
		for _, u := range getUsers() {
			if (rUsername == u.Username) && (rPassword == u.Password) {
				user = u
			}
		}
		if user == (User{}) {
			fmt.Fprint(w, "Invalid login. Please go back and try again.")
			return
		}
		// Set a session instead of a username
		token := generateSessionToken()
		setSession(token, user)
		cookie := http.Cookie{Name: "cafego_session", Value: token, Path: "/"}
		http.SetCookie(w, &cookie)
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func productHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		// Get the product ID
		reqPath := r.URL.Path
		splitPath := strings.Split(reqPath, "/")
		elemCount := len(splitPath)
		// Do note that this will be a string.
		productId := splitPath[elemCount-1]
		// Need to convert from string to int
		intId, err := strconv.Atoi(productId)
		if err != nil {
			log.Fatal(err)
		}
		// Predeclare a product
		var product Product
		// Check each product for whether it matches the given ID
		for _, p := range getProducts() {
			if p.Id == intId {
				product = p
				break
			}
		}
		// If the for loop failed, then product will be the "zero-value" of the Product struct
		if product == (Product{}) {
			log.Fatal("Can't find product with that ID")
		}
		// Template rendering
		tmpl, err := template.ParseFiles("./templates/product.html")
		if err != nil {
			log.Fatal(err)
		}
		err = tmpl.Execute(w, product)
		if err != nil {
			log.Fatal(err)
		}
	} else if r.Method == "POST" {
		// Get user
		// This is copy pasted from indexHandler, so you might want to consider extracting this into its own function. I will keep this as is.
		cookies := r.Cookies()
		var sessionToken string
		for _, cookie := range cookies {
			if cookie.Name == "cafego_session" {
				sessionToken = cookie.Value
				break
			}
		}
		user := getUserFromSessionToken(sessionToken)
		userId := user.Id
		// Get product ID
		sProductId := r.FormValue("product_id")
		productId, err := strconv.Atoi(sProductId)
		if err != nil {
			log.Fatal(err)
		}
		// Get quantity
		sQuantity := r.FormValue("quantity")
		quantity, err := strconv.Atoi(sQuantity)
		if err != nil {
			log.Fatal(err)
		}
		// Echo values)
		createCartItem(userId, productId, quantity)
		http.Redirect(w, r, "/", http.StatusFound)

	}
}

func cartHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("./templates/cart.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			log.Println(err)
			return
		}

		// Get user from cookie
		cookies := r.Cookies()
		var sessionToken string
		for _, cookie := range cookies {
			if cookie.Name == "cafego_session" {
				sessionToken = cookie.Value
				break
			}
		}

		user := getUserFromSessionToken(sessionToken)
		if user == (User{}) {
			http.Redirect(w, r, "/login/", http.StatusFound)
			return
		}

		// Get this user's cart items
		cartItems := getCartItemsByUser(user)

		pageData := CartPageData{
			User:      user,
			CartItems: cartItems,
		}

		err = tmpl.Execute(w, pageData)
		if err != nil {
			http.Error(w, "Error rendering template", http.StatusInternalServerError)
			log.Println(err)
			return
		}
	} else if r.Method == "POST" {
		cookies := r.Cookies()
		var sessionToken string
		for _, cookie := range cookies {
			if cookie.Name == "cafego_session" {
				sessionToken = cookie.Value
				break
			}
		}
		user := getUserFromSessionToken(sessionToken)

		checkoutItemsForUser(user)
		http.Redirect(w, r, "/", http.StatusFound)
	}
}

func historyHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "GET" {
		tmpl, err := template.ParseFiles("./templates/history.html")
		if err != nil {
			http.Error(w, "Error loading template", http.StatusInternalServerError)
			log.Println(err)
			return
		}

		// Get user from cookie
		cookies := r.Cookies()
		var sessionToken string
		for _, cookie := range cookies {
			if cookie.Name == "cafego_session" {
				sessionToken = cookie.Value
				break
			}
		}

		user := getUserFromSessionToken(sessionToken)
		if user == (User{}) {
			http.Redirect(w, r, "/login/", http.StatusFound)
			return
		}

		// Fetch all transactions
		transactions := getTransactionsByUser(user)

		data := struct {
			User         User
			Transactions []Transaction
		}{
			User:         user,
			Transactions: transactions,
		}

		err = tmpl.Execute(w, data)
		if err != nil {
			http.Error(w, "Error rendering template", http.StatusInternalServerError)
			log.Println(err)
			return
		}
	}
}

func checkoutItemsForUser(user User) {
	// Fetch cart items first
	// We want to transform each of these into a line item
	cartItems := getCartItemsByUser(user)
	// Create a new transaction
	now := time.Now().UTC()
	q := "INSERT INTO cgo_transaction (user_id, created_at) VALUES (?, ?)"
	// We need the first return value for once for the ID of the new transaction
	res, err := database.Exec(q, user.Id, now)
	if err != nil {
		log.Fatal(err)
	}
	lastInsertId, err := res.LastInsertId()
	if err != nil {
		log.Fatal(err)
	}
	// Transform each cart item into a line item
	for _, ci := range cartItems {
		var q string
		q = "INSERT INTO cgo_line_item (transaction_id, product_id, quantity) VALUES (?, ?, ?)"
		_, err = database.Exec(q, lastInsertId, ci.ProductId, ci.Quantity)
		if err != nil {
			log.Fatal(err)
		}
		q = "DELETE FROM cgo_cart_item WHERE rowid = ?"
		_, err = database.Exec(q, ci.Id)
		if err != nil {
			log.Fatal(err)
		}
	}
}

func main() {
	initDB()
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/product/", productHandler)
	http.HandleFunc("/login/", loginHandler)
	http.HandleFunc("/cart/", cartHandler)
	http.HandleFunc("/history/", historyHandler)
	http.ListenAndServe(":3000", nil)
}
