package handlers

import (
	"encoding/json"
	"merchant_bank_api/models"
	"net/http"
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
)

var jwtKey = []byte("my_secret_key") // Should be stored securely

type Claims struct {
	Username string `json:"username"`
	jwt.StandardClaims
}

// LoginHandler godoc
// @Summary Login customer
// @Description Logs in a customer using username and password
// @Tags auth
// @Accept  json
// @Produce  json
// @Param customer body models.Customer true "Customer Login"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /login [post]
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}

	var creds models.Customer
	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	file, _ := os.ReadFile("data/customers.json")
	var customers []models.Customer
	json.Unmarshal(file, &customers)

	for _, customer := range customers {
		if customer.Username == creds.Username && customer.Password == creds.Password {
			expirationTime := time.Now().Add(5 * time.Minute)
			claims := &Claims{
				Username: creds.Username,
				StandardClaims: jwt.StandardClaims{
					ExpiresAt: expirationTime.Unix(),
				},
			}

			token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
			tokenString, err := token.SignedString(jwtKey)
			if err != nil {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}

			json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
			return
		}
	}

	http.Error(w, "Invalid credentials", http.StatusUnauthorized)
}

// LogoutHandler godoc
// @Summary Logout customer
// @Description Logs out the currently logged-in customer
// @Tags auth
// @Success 200 {object} map[string]string
// @Router /logout [post]
func LogoutHandler(w http.ResponseWriter, r *http.Request) {
	// For stateless JWT, logout is handled client-side by deleting the token.
	// This endpoint can be used for any server-side cleanup if needed in the future.
	json.NewEncoder(w).Encode(map[string]string{"message": "Logout successful. Please delete your token."})
}
