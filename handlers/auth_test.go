package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"merchant_bank_api/models"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	// Change to project root so file paths in handlers work correctly
	originalWd, err := os.Getwd()
	if err != nil {
		log.Fatalf("failed to get working directory: %v", err)
	}
	if err := os.Chdir(".."); err != nil {
		log.Fatalf("could not change to root directory: %v", err)
	}

	// Setup test data
	os.Mkdir("data", 0755) // Create data dir, ignore error if exists
	customers := []models.Customer{
		{Username: "userA", Password: "passwordA", Balance: 1000},
		{Username: "userB", Password: "passwordB", Balance: 500},
	}
	customersData, _ := json.Marshal(customers)
	os.WriteFile("data/customers.json", customersData, 0644)

	merchants := []models.Merchant{
		{Name: "merchant1"},
	}
	merchantsData, _ := json.Marshal(merchants)
	os.WriteFile("data/merchants.json", merchantsData, 0644)

	// Ensure history file is clean before tests
	os.Remove("data/history.json")

	// Run tests
	code := m.Run()

	// Teardown
	os.Remove("data/customers.json")
	os.Remove("data/merchants.json")
	os.Remove("data/history.json")
	os.Remove("data")

	// Change back to original directory
	if err := os.Chdir(originalWd); err != nil {
		log.Fatalf("failed to change back to original directory: %v", err)
	}

	os.Exit(code)
}

func TestRaceConditionFix(t *testing.T) {
	// User A logs in
	loginReqBodyA, _ := json.Marshal(map[string]string{"username": "userA", "password": "passwordA"})
	reqA, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(loginReqBodyA))
	rrA := httptest.NewRecorder()
	LoginHandler(rrA, reqA)

	if rrA.Code != http.StatusOK {
		t.Fatalf("User A login failed: got %v, want %v", rrA.Code, http.StatusOK)
	}
	var loginRespA map[string]string
	json.NewDecoder(rrA.Body).Decode(&loginRespA)
	tokenA := loginRespA["token"]

	// User B logs in
	loginReqBodyB, _ := json.Marshal(map[string]string{"username": "userB", "password": "passwordB"})
	reqB, _ := http.NewRequest("POST", "/login", bytes.NewBuffer(loginReqBodyB))
	rrB := httptest.NewRecorder()
	LoginHandler(rrB, reqB)

	if rrB.Code != http.StatusOK {
		t.Fatalf("User B login failed: got %v, want %v", rrB.Code, http.StatusOK)
	}

	// User A makes a payment
	paymentReqBody, _ := json.Marshal(map[string]interface{}{"amount": 100, "merchant_name": "merchant1"})
	reqPayment, _ := http.NewRequest("POST", "/payment", bytes.NewBuffer(paymentReqBody))
	reqPayment.Header.Set("Authorization", "Bearer "+tokenA)
	rrPayment := httptest.NewRecorder()
	AuthMiddleware(http.HandlerFunc(PaymentHandler)).ServeHTTP(rrPayment, reqPayment)

	if rrPayment.Code != http.StatusOK {
		t.Fatalf("Payment failed: got %v, want %v. Body: %s", rrPayment.Code, http.StatusOK, rrPayment.Body.String())
	}

	// Verify balances
	customersFile, _ := os.ReadFile("data/customers.json")
	var customers []models.Customer
	json.Unmarshal(customersFile, &customers)

	for _, customer := range customers {
		if customer.Username == "userA" {
			if customer.Balance != 900 {
				t.Errorf("User A balance is incorrect: got %v, want %v", customer.Balance, 900)
			}
		}
		if customer.Username == "userB" {
			if customer.Balance != 500 {
				t.Errorf("User B balance is incorrect: got %v, want %v", customer.Balance, 500)
			}
		}
	}
}
