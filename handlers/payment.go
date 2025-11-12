package handlers

import (
	"encoding/json"
	"fmt"
	"merchant_bank_api/models"
	"net/http"
	"os"
)

// PaymentHandler godoc
// @Summary Make a payment
// @Description Allows a logged-in customer to make a payment to a merchant
// @Tags payment
// @Security ApiKeyAuth
// @Accept  json
// @Produce  json
// @Param payment body map[string]interface{} true "Payment Request"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /payment [post]
func PaymentHandler(w http.ResponseWriter, r *http.Request) {
	username, ok := r.Context().Value("username").(string)
	if !ok {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var paymentRequest struct {
		Amount       int    `json:"amount"`
		MerchantName string `json:"merchant_name"`
	}

	err := json.NewDecoder(r.Body).Decode(&paymentRequest)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}

	// Load customer data
	customersFile, _ := os.ReadFile("data/customers.json")
	var customers []models.Customer
	json.Unmarshal(customersFile, &customers)

	var currentCustomer *models.Customer
	customerIndex := -1
	for i, customer := range customers {
		if customer.Username == username {
			currentCustomer = &customers[i]
			customerIndex = i
			break
		}
	}

	if currentCustomer == nil {
		http.Error(w, "Customer not found", http.StatusNotFound)
		return
	}

	// Load merchants data
	merchantsFile, _ := os.ReadFile("data/merchants.json")
	var merchants []models.Merchant
	json.Unmarshal(merchantsFile, &merchants)

	var validMerchant *models.Merchant
	for i := range merchants {
		if merchants[i].Name == paymentRequest.MerchantName {
			validMerchant = &merchants[i]
			break
		}
	}

	if validMerchant == nil {
		http.Error(w, "Merchant not found", http.StatusNotFound)
		return
	}

	if currentCustomer.Balance < paymentRequest.Amount {
		http.Error(w, "Insufficient balance", http.StatusBadRequest)
		return
	}

	currentCustomer.Balance -= paymentRequest.Amount
	customers[customerIndex] = *currentCustomer

	// Save updated customer data
	customersData, _ := json.MarshalIndent(customers, "", "  ")
	os.WriteFile("data/customers.json", customersData, 0644)

	logHistory(username, fmt.Sprintf("Payment of %d to %s", paymentRequest.Amount, validMerchant.Name))

	json.NewEncoder(w).Encode(map[string]string{"message": "Payment successful"})
}

func logHistory(username, action string) {
	file, _ := os.ReadFile("data/history.json")
	var history []models.History
	json.Unmarshal(file, &history)

	history = append(history, models.History{
		ID:        len(history) + 1,
		Customer:  username,
		Action:    action,
		Timestamp: "2024-10-03T00:00:00Z", // mock timestamp for simplicity
	})

	historyData, _ := json.Marshal(history)
	os.WriteFile("data/history.json", historyData, 0644)
}
