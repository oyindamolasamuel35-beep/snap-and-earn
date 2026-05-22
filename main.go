package main

import (
	"fmt"
	"snap-and-earn/models"
)

func main() {

	// ===== SIMULATED USER DATABASE =====
	user := models.User{
		ID:     "HK001",
		Wallet: 0,
	}

	fmt.Println("=== SNAP & EARN PLATFORM ===")

	// ===== REGISTER =====
	fmt.Println("\n--- REGISTER ---")

	fmt.Print("Enter Username: ")
	fmt.Scanln(&user.Username)

	fmt.Print("Enter Email: ")
	fmt.Scanln(&user.Email)

	fmt.Print("Enter Password: ")
	fmt.Scanln(&user.Password)

	fmt.Println("\nRegistration Successful!")

	// ===== LOGIN =====
	var email, password string

	fmt.Println("\n--- LOGIN ---")

	fmt.Print("Enter Email: ")
	fmt.Scanln(&email)

	fmt.Print("Enter Password: ")
	fmt.Scanln(&password)

	if email == user.Email && password == user.Password {

		fmt.Println("\nLogin Successful!")
		fmt.Println("Welcome,", user.Username)

		// ===== DASHBOARD LOOP =====
		for {

			fmt.Println("\n--- DASHBOARD ---")
			fmt.Println("1. Upload Image")
			fmt.Println("2. View Wallet")
			fmt.Println("3. Convert to Crypto")
			fmt.Println("4. Withdraw via QR")
			fmt.Println("5. Exit")
			fmt.Print("Choose option: ")

			var choice int
			fmt.Scanln(&choice)

			switch choice {

			case 1:
				// ===== UPLOAD IMAGE =====
				var title string
				var price float64
				var uploadChoice int

				fmt.Println("\n--- UPLOAD IMAGE ---")
				fmt.Println("1. Take Picture")
				fmt.Println("2. Upload from Gallery")
				fmt.Print("Choose option: ")
				fmt.Scanln(&uploadChoice)

				switch uploadChoice {
				case 1:
					fmt.Println("Opening Camera... (simulated)")
				case 2:
					fmt.Println("Opening Gallery... (simulated)")
				default:
					fmt.Println("Invalid option")
				}

				fmt.Print("Enter image title: ")
				fmt.Scanln(&title)

				fmt.Print("Set your selling price: ")
				fmt.Scanln(&price)

				fmt.Println("\nImage Uploaded Successfully!")
				fmt.Println("Title:", title)
				fmt.Println("Price:", price)
				fmt.Println("Status: Pending Approval")

				// Earnings simulation
				earnings := price * 0.7
				user.Wallet += earnings

				fmt.Println("You earned:", earnings)

			case 2:
				// ===== VIEW WALLET =====
				fmt.Println("\n--- WALLET ---")
				fmt.Println("User:", user.Username)
				fmt.Println("Balance:", user.Wallet)

			case 3:
				// ===== CRYPTO CONVERSION =====
				var amount float64

				fmt.Println("\n--- CRYPTO CONVERSION ---")
				fmt.Println("Wallet Balance:", user.Wallet)

				fmt.Print("Enter amount to convert: ")
				fmt.Scanln(&amount)

				if amount <= user.Wallet {
					user.Wallet -= amount
					fmt.Println("Converted", amount, "to crypto (simulated)")
					fmt.Println("New Balance:", user.Wallet)
				} else {
					fmt.Println("Insufficient balance")
				}

			case 4:
				// ===== QR WITHDRAWAL =====
				var withdraw float64

				fmt.Println("\n--- QR WITHDRAWAL ---")
				fmt.Println("Wallet Balance:", user.Wallet)

				fmt.Print("Enter amount to withdraw: ")
				fmt.Scanln(&withdraw)

				if withdraw <= user.Wallet {
					user.Wallet -= withdraw
					fmt.Println("Generating QR Code...")
					fmt.Println("QR Code: SNAP-EARN-QR-001 (simulated)")
					fmt.Println("Withdraw successful:", withdraw)
				} else {
					fmt.Println("Insufficient balance")
				}

			case 5:
				fmt.Println("Logging out... Goodbye!")
				return

			default:
				fmt.Println("Invalid option selected")
			}
		}

	} else {
		fmt.Println("Invalid login details!")
	}
}
