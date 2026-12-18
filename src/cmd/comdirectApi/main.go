package main

import (
	"fmt"
	"log"
	"os"

	"github.com/fritzrepo/stockportfolio/internal/banking/comdirect"
)

func main() {
	var balances = false
	var depot = false
	var instrument = false
	var orders = false
	var orderBook = false
	var deleteOrder = false

	// the first argument is always program name
	argLength := len(os.Args[1:])
	fmt.Printf("Arg length is %d\n", argLength)

	for i, a := range os.Args[1:] {
		fmt.Printf("Arg %d is %s\n", i+1, a)
		if a == "balances" {
			balances = true
		}
		if a == "depot" {
			depot = true
		}
		if a == "instrument" {
			instrument = true
		}
		if a == "orders" {
			orders = true
		}
		if a == "orderBook" {
			orderBook = true
		}
		if a == "deleteOrder" {
			deleteOrder = true
		}
	}

	comm, err := comdirect.NewCommunication("./comdirectConfig.json", "./.comdirectCredentials.json")
	if err != nil {
		log.Println("Error getting communication service:", err)
		return
	}

	fmt.Println("Press Enter to starting session....")
	fmt.Scanln()

	err = comm.StartSession()
	if err != nil {
		log.Println("Error starting session:", err)
		return
	}
	defer comm.EndSession()

	fmt.Println("Session started successfully.")

	// fmt.Println("Starting periodic refresh of access token every 2 minutes...")
	// comm.RefreshTokenPeriodically(2 * time.Minute)

	if balances {

		// Fetch all account balances
		fmt.Println("Press Enter to fetching all account balances...")
		fmt.Scanln()
		accountBalances, err := comm.GetAccountBalances()
		if err != nil {
			log.Println("Error fetching account balances:", err)
			return
		}

		for _, balance := range accountBalances {
			fmt.Printf("Account ID: %s, Balance: %s %s\n", balance.Account.AccountType.Text, balance.Balance.Value, balance.Balance.Unit)
		}

		var accountId string
		accountId = accountBalances[0].Account.AccountId

		// Fetch balance for specific account
		fmt.Printf("Press Enter to fetching balance for account ID: %s...\n", accountId)
		fmt.Scanln()
		accountBalance, err := comm.GetAccoutBalance(accountId)
		if err != nil {
			log.Println("Error fetching account balance:", err)
			return
		}
		fmt.Printf("Account ID: %s, Balance: %s %s\n", accountBalance.Account.AccountType.Text, accountBalance.Balance.Value, accountBalance.Balance.Unit)

		// Fetch transactions for specific account
		fmt.Printf("Press Enter to fetching transactions for account ID: %s...\n", accountId)
		fmt.Scanln()
		accountTransactions, err := comm.GetLastAccountTransactions(accountId)
		if err != nil {
			log.Println("Error fetching account transactions:", err)
			return
		}

		for _, transaction := range accountTransactions {
			fmt.Printf("Reference ID: %s, Amount: %s %s, Booking Date: %s, Infotext: %s\n", transaction.Reference, transaction.Amount.Value, transaction.Amount.Unit, transaction.BookingDate, transaction.RemittanceInfo)
		}
	}

	if depot {

		//Load depots
		fmt.Println("Press Enter to fetching depots...")
		fmt.Scanln()
		depots, err := comm.GetDepots()
		if err != nil {
			log.Println("Error fetching depots:", err)
			return
		}

		for _, depot := range depots {
			fmt.Printf("Depot ID: %s, Depot type: %s\n", depot.DepotId, depot.DepotType)
		}

		var depotId = depots[0].DepotId

		// Fetch depot details
		fmt.Printf("Press Enter to fetching details for depot ID: %s...\n", depotId)
		fmt.Scanln()
		depotDetailsResponse, err := comm.GetDepotPositions(depotId)
		if err != nil {
			log.Println("Error fetching depot details:", err)
			return
		}
		depotDetails := depotDetailsResponse.Values
		aggregated := depotDetailsResponse.Aggregated
		fmt.Printf("Current value: %s,  Profit/Loss: %s\n", aggregated.CurrentValue.Value, aggregated.ProfitLossPurchaseAbs)

		for _, position := range depotDetails {
			fmt.Printf("Position ID: %s, WKN: %s, Quantity: %s\n", position.PositionId, position.Wkn, position.Quantity.Value)
		}

		// Fetch the first depot position
		fmt.Printf("Press Enter to fetching details for position ID: %s...\n", depotDetails[0].PositionId)
		fmt.Scanln()
		positionDetails, err := comm.GetDepotPosition(depotId, depotDetails[0].PositionId)
		if err != nil {
			log.Println("Error fetching position details:", err)
			return
		}
		fmt.Printf("Position ID: %s, WKN: %s, Quantity: %s, Current Price: %s\n", positionDetails.PositionId, positionDetails.Wkn, positionDetails.Quantity.Value, positionDetails.CurrentPrice.Price.Value)

		// Fetch depot transactions
		fmt.Printf("Press Enter to fetching transactions for depot ID: %s...\n", depotId)
		fmt.Scanln()
		depotTransactions, err := comm.GetDepotTransactions(depotId)
		if err != nil {
			log.Println("Error fetching depot transactions:", err)
			return
		}

		for _, transaction := range depotTransactions {
			fmt.Printf("Transaction ID: %s, WKN: %s, Quantity: %s, Booking Date: %s\n", transaction.TransactionId, transaction.Instrument.Wkn, transaction.Quantity.Value, transaction.BookingDate)
		}
	}

	if instrument {

		// Fetch instrument details for TRAT0N. Bei Traton ist die wkn tatsächlich TRAT0N, die ISIN ist DE000TRAT0N7.
		fmt.Printf("Press Enter to fetching details for instrument with WKN: %s...\n", "TRAT0N")
		fmt.Scanln()
		instrumentDetails, err := comm.GetInstrumentDetails("TRAT0N")
		if err != nil {
			log.Println("Error fetching instrument details:", err)
			return
		}
		for _, instrument := range instrumentDetails {
			fmt.Printf("WKN: %s, ISIN: %s, Name: %s\n", instrument.Wkn, instrument.Isin, instrument.Name)
		}
	}

	if orders {

		//Load depots
		fmt.Println("Press Enter to fetching depots...")
		fmt.Scanln()
		depots, err := comm.GetDepots()
		if err != nil {
			log.Println("Error fetching depots:", err)
			return
		}

		for _, depot := range depots {
			fmt.Printf("Depot ID: %s, Depot type: %s\n", depot.DepotId, depot.DepotType)
		}

		var depotId = depots[0].DepotId

		var wertPapierWKN = "TRAT0N" // Traton AG, WKN: TRAT0N, ISIN: DE000TRAT0N7

		// Get order dimensions for instrument
		fmt.Printf("Press Enter to fetching order dimensions for instrument with WKN: %s...\n", wertPapierWKN)
		fmt.Scanln()
		searchParams := "wkn=" + wertPapierWKN + "&side=buy&orderType=limit"
		orderDimensions, err := comm.GetOrderDimensions(searchParams)
		if err != nil {
			log.Println("Error fetching order dimensions:", err)
			return
		}
		for _, dimension := range orderDimensions {
			fmt.Printf("Dimension ID: %s, Name: %s\n", dimension.VenueId, dimension.Name)
		}

		// Order validation anlegen
		fmt.Printf("Press Enter to validate order for depot ID: %s, instrument WKN: %s...\n", depotId, wertPapierWKN)
		fmt.Scanln()
		var orderBody = comdirect.OrderBody{
			DepotId:      depotId,
			Side:         "BUY",
			InstrumentId: wertPapierWKN, //wkn
			OrderType:    "LIMIT",
			Quantity:     comdirect.ValueUnit{Value: "1", Unit: "XXX"},
			// Wir nehmen einfach den ersten Handelsplatz, der zurückgegeben wird, um die Orderaufgabe zu demonstrieren.
			VenueId:      orderDimensions[0].VenueId,
			Limit:        comdirect.ValueUnit{Value: "1.00", Unit: "EUR"},
			ValidityType: "GFD", // Good for Day. Validity is use for GTD (Good till Date)), so we can leave it empty.
			//Validity:     "2024-12-31",
		}

		ChallengeId, err := comm.OrderValidation(orderBody)
		if err != nil {
			log.Println("Error validating order:", err)
			return
		}
		fmt.Printf("Order validation successful. Challenge ID: %s\n", ChallengeId)

		// Order aufgeben
		fmt.Printf("Press Enter to place order for depot ID: %s, instrument WKN: %s...\n", depotId, wertPapierWKN)
		fmt.Scanln()
		side, err := comm.ApproveOrder(orderBody, ChallengeId)
		if err != nil {
			log.Println("Error placing order:", err)
			return
		}
		fmt.Printf("%s order placed successfully for depot ID: %s, instrument WKN: %s.\n", side, depotId, wertPapierWKN)
	}

	if orderBook {
		//Load depots
		fmt.Println("Press Enter to fetching depots...")
		fmt.Scanln()
		depots, err := comm.GetDepots()
		if err != nil {
			log.Println("Error fetching depots:", err)
			return
		}

		for _, depot := range depots {
			fmt.Printf("Depot ID: %s, Depot type: %s\n", depot.DepotId, depot.DepotType)
		}

		var depotId = depots[0].DepotId

		// Get order book entries
		fmt.Printf("Press Enter to fetching order book for depot ID: %s...\n", depotId)
		fmt.Scanln()
		orderBook, err := comm.GetOrderBook(depotId)
		if err != nil {
			log.Println("Error fetching order book:", err)
			return
		}
		if len(orderBook) == 0 {
			fmt.Println("No orders found in the order book.")
			return
		}

		for _, entry := range orderBook {
			fmt.Printf("Order ID: %s, Instrument WKN: %s, Side: %s\n", entry.OrderId, entry.InstrumentId, entry.Side)
			fmt.Printf("Order state: %s\n", entry.OrderStatus)
		}
	}

	if deleteOrder {
		//Load depots
		fmt.Println("Press Enter to fetching depots...")
		fmt.Scanln()
		depots, err := comm.GetDepots()
		if err != nil {
			log.Println("Error fetching depots:", err)
			return
		}

		for _, depot := range depots {
			fmt.Printf("Depot ID: %s, Depot type: %s\n", depot.DepotId, depot.DepotType)
		}

		var depotId = depots[0].DepotId

		// Get order book entries
		fmt.Printf("Press Enter to fetching order book for depot ID: %s...\n", depotId)
		fmt.Scanln()
		orderBook, err := comm.GetOrderBook(depotId)
		if err != nil {
			log.Println("Error fetching order book:", err)
			return
		}
		for i, entry := range orderBook {
			fmt.Printf("%d. Order ID: %s, Instrument WKN: %s, Side: %s\n", i+1, entry.OrderId, entry.InstrumentId, entry.Side)
		}

		if len(orderBook) > 0 {
			fmt.Printf("Enter the number of the order to delete (1-%d): ", len(orderBook))
			var selection int
			if _, err := fmt.Scanln(&selection); err != nil {
				log.Println("Error reading order selection:", err)
				return
			}
			if selection < 1 || selection > len(orderBook) {
				log.Printf("Invalid order selection %d; enter a number between 1 and %d.\n", selection, len(orderBook))
				return
			}

			orderId := orderBook[selection-1].OrderId
			ChallengeId, err := comm.DeleteOrderValidation(depotId, orderId)
			if err != nil {
				log.Println("Error deleting order:", err)
				return
			}

			fmt.Printf("Order with ID: %s validated successfully.\n", orderId)
			fmt.Printf("Challenge ID: %s\n", ChallengeId)

			fmt.Printf("Press Enter to delete the order...")
			fmt.Scanln()
			err = comm.DeleteOrder(ChallengeId, orderId)
			if err != nil {
				log.Println("Error deleting order:", err)
				return
			}
			fmt.Printf("Order with ID: %s deleted successfully.\n", orderId)

		} else {
			fmt.Println("No orders found in the order book to delete.")
		}
	}

	// Exit application
	fmt.Println("\nPress Enter to exit to  the app...")
	fmt.Scanln()
}
