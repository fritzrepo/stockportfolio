package comdirect

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Config struct {
	URL                    string `json:"url"`
	OAuthURL               string `json:"oauthUrl"`
	UserAccountsURL        string `json:"userAccountsUrl"`
	AccountBalanceURL      string `json:"accountBalanceUrl"`
	AccountTransactionsURL string `json:"accountTransactionsUrl"`
	DepotsURL              string `json:"depotsUrl"`
	DepotPositionsURL      string `json:"depotPositionsUrl"`
	DepotTransactionsURL   string `json:"depotTransactionsUrl"`
	InstrumentsURL         string `json:"instrumentsUrl"`
	OrderURL               string `json:"orderUrl"`
	OrderBookURL           string `json:"orderBookUrl"`
}

type Communication struct {
	config        Config
	creds         Credentials
	mu            sync.RWMutex
	accessToken   string
	refreshToken  string
	infoHeader    string // value for x-http-request-info header.
	ticker        *time.Ticker
	stopChan      chan struct{}
	isTimerActive bool
	client        *Client
	sessionCtx    context.Context
	sessionCancel context.CancelFunc
}

func NewCommunication(pathToConfig string, pathToCreds string) (*Communication, error) {
	var creds Credentials
	err := loadConfig(pathToCreds, &creds)
	if err != nil {
		return nil, err
	}
	var config Config
	err = loadConfig(pathToConfig, &config)
	if err != nil {
		return nil, err
	}

	httpClient, err := NewClient(15 * time.Second)
	if err != nil {
		return nil, err
	}

	hdrs := http.Header{}
	hdrs.Set("Accept", "application/json")
	httpClient.SetDefaultHeaders(hdrs)

	return &Communication{
		config:        config,
		creds:         creds,
		accessToken:   "",
		refreshToken:  "",
		stopChan:      nil,
		isTimerActive: false,
		client:        httpClient,
	}, nil
}

func (c *Communication) StartSession() error {
	// Implementation for starting a session with Comdirect
	if c.sessionCtx != nil {
		return fmt.Errorf("session already started")
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.sessionCtx = ctx
	c.sessionCancel = cancel

	err := c.getAccessTokens()
	if err != nil {
		c.EndSession()
		return err
	}
	return nil
}

func (c *Communication) EndSession() error {
	// For Comdirect is no explicit session termination required
	c.stopTimer()
	c.revokeToken()
	if c.sessionCancel != nil {
		c.sessionCancel()
		c.sessionCancel = nil
		c.sessionCtx = nil
	}
	return nil
}

func (c *Communication) GetAccountBalances() ([]AccountBalance, error) {
	var accountBalances AccountBalancesResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)

	url := c.config.URL + c.config.UserAccountsURL
	response, err := c.client.GetJSON(ctx, url, &accountBalances)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get account balance, status code: %d", response.StatusCode)
	}

	return accountBalances.Values, nil
}

func (c *Communication) GetAccoutBalance(accountId string) (AccountBalance, error) {
	var accountBalance AccountBalance

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.AccountBalanceURL, "{{accountUUID}}", accountId)

	response, err := c.client.GetJSON(ctx, fullURL, &accountBalance)
	if err != nil {
		return AccountBalance{}, err
	}

	if response.StatusCode != 200 {
		return AccountBalance{}, fmt.Errorf("failed to get account balance for account %s, status code: %d", accountId, response.StatusCode)
	}

	return accountBalance, nil
}

func (c *Communication) GetLastAccountTransactions(accountId string) ([]AccountTransaction, error) {
	var accountTransactions AccountTransactionsResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.AccountTransactionsURL, "{{accountUUID}}", accountId)

	response, err := c.client.GetJSON(ctx, fullURL, &accountTransactions)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get account transactions for account %s, status code: %d", accountId, response.StatusCode)
	}

	return accountTransactions.Values, nil
}

func (c *Communication) GetDepots() ([]Depot, error) {
	var depotsResponse DepotsResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.DepotsURL

	response, err := c.client.GetJSON(ctx, fullURL, &depotsResponse)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get depots, status code: %d", response.StatusCode)
	}

	return depotsResponse.Values, nil
}

func (c *Communication) GetDepotPositions(depotId string) (DepotPositionsResponse, error) {
	var depotPositionsResponse DepotPositionsResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.DepotPositionsURL, "{{depotUUID}}", depotId)

	response, err := c.client.GetJSON(ctx, fullURL, &depotPositionsResponse)
	if err != nil {
		return DepotPositionsResponse{}, err
	}

	if response.StatusCode != 200 {
		return DepotPositionsResponse{}, fmt.Errorf("failed to get depot positions for depot %s, status code: %d", depotId, response.StatusCode)
	}

	return depotPositionsResponse, nil
}

func (c *Communication) GetDepotPosition(depotId string, position string) (DepotPosition, error) {
	var depotPosition DepotPosition

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.DepotPositionsURL, "{{depotUUID}}", depotId) + "/" + position

	response, err := c.client.GetJSON(ctx, fullURL, &depotPosition)
	if err != nil {
		return DepotPosition{}, err
	}

	if response.StatusCode != 200 {
		return DepotPosition{}, fmt.Errorf("failed to get depot position %s for depot %s, status code: %d", position, depotId, response.StatusCode)
	}

	return depotPosition, nil
}

func (c *Communication) GetDepotTransactions(depotId string) ([]DepotTransaction, error) {
	var depotTransactionsResponse DepotTransactionsResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.DepotTransactionsURL, "{{depotUUID}}", depotId)

	response, err := c.client.GetJSON(ctx, fullURL, &depotTransactionsResponse)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get depot transactions for depot %s, status code: %d", depotId, response.StatusCode)
	}

	return depotTransactionsResponse.Values, nil
}

// GetInstrumentDetails retrieves the details of a financial instrument based on its WKN
// Das Response Model ist abhängig vom Wertpapier und daher nicht immer gleich.
// Ob das dem REST-Patern entspricht, ist fraglich.
func (c *Communication) GetInstrumentDetails(wkn string) ([]Instrument, error) {
	var instrumentResponse InstrumentDetailsResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.InstrumentsURL + "/" + wkn

	response, err := c.client.GetJSON(ctx, fullURL, &instrumentResponse)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get instrument details for WKN %s, status code: %d", wkn, response.StatusCode)
	}

	return instrumentResponse.Values, nil
}

// Retrieves the order dimensions for a specific instrument based on its WKN
// Abruf des Handelsplatzes für ein bestimmtes Wertpapier, weil dieser für die Orderaufgabe benötigt wird.
func (c *Communication) GetOrderDimensions(searchParams string) ([]OrderVenueDetail, error) {
	var venuesResponse VenuesResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.OrderURL + "/dimensions?" + searchParams

	response, err := c.client.GetJSON(ctx, fullURL, &venuesResponse)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get venues for search params %s, status code: %d", searchParams, response.StatusCode)
	}

	return venuesResponse.Values[0].Venues, nil
}

func (c *Communication) OrderValidation(order OrderBody) (string, error) {
	// Der Rückagbewert wird zur Zeit nicht benötigt.
	// Wir brauchen nur die Challenge-ID, die im Header x-once-authentication-info zurückgegeben wird.
	var orderValidationResponse OrderValidationResponse
	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.OrderURL + "/validation"

	response, err := c.client.PostJSON(ctx, fullURL, order, &orderValidationResponse)
	if err != nil {
		return "", err
	}

	if response.StatusCode != 201 {
		return "", fmt.Errorf("failed to validate order , status code: %d", response.StatusCode)
	}

	//x-once-authentication-info Header auswerten
	authInfoHeader := response.Header.Get("x-once-authentication-info")
	if authInfoHeader == "" {
		return "", fmt.Errorf("missing x-once-authentication-info header in response")
	}
	// Lese der Header aus, um die Challenge-ID zu erhalten, die für die Orderaufgabe benötigt wird.
	var onceAuthInfo OnceAuthenticationInfoHeader
	err = json.Unmarshal([]byte(authInfoHeader), &onceAuthInfo)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal x-once-authentication-info header: %v", err)
	}

	if onceAuthInfo.Id == "" {
		return "", fmt.Errorf("invalid once authentication info received, missing challenge ID")
	}

	return onceAuthInfo.Id, nil
}

// Approves an order using the provided order details and challenge ID
func (c *Communication) ApproveOrder(order OrderBody, challengeId string) (string, error) {

	var orderValidationResponse OrderValidationResponse
	reqHdr := getReadHeaders(c)
	reqHdr.Set("x-once-authentication-info", fmt.Sprintf("{\"id\":\"%s\"}", challengeId))
	reqHdr.Set("x-once-authentication", "TAN_FREI")

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.OrderURL

	response, err := c.client.PostJSON(ctx, fullURL, order, &orderValidationResponse)
	if err != nil {
		return "", err
	}

	if response.StatusCode != 201 {
		return "", fmt.Errorf("failed to approve order , status code: %d", response.StatusCode)
	}

	return orderValidationResponse.Side, nil
}

// Read order book
func (c *Communication) GetOrderBook(depotId string) ([]OrderBookEntry, error) {
	var orderBookResponse OrderBookResponse

	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + strings.ReplaceAll(c.config.OrderBookURL, "{{depotUUID}}", depotId)

	response, err := c.client.GetJSON(ctx, fullURL, &orderBookResponse)
	if err != nil {
		return nil, err
	}

	if response.StatusCode != 200 {
		return nil, fmt.Errorf("failed to get order book for depot %s, status code: %d", depotId, response.StatusCode)
	}

	return orderBookResponse.Values, nil
}

func (c *Communication) DeleteOrderValidation(depotId string, orderId string) (string, error) {
	// Body ist leer.
	reqHdr := getReadHeaders(c)

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.OrderURL + "/" + orderId + "/validation"
	response, err := c.client.PostJSON(ctx, fullURL, struct{}{}, nil)
	if err != nil {
		return "", err
	}

	if response.StatusCode != 201 {
		return "", fmt.Errorf("failed to validate order , status code: %d", response.StatusCode)
	}

	//x-once-authentication-info Header auswerten
	authInfoHeader := response.Header.Get("x-once-authentication-info")
	if authInfoHeader == "" {
		return "", fmt.Errorf("missing x-once-authentication-info header in response")
	}
	// Lese der Header aus, um die Challenge-ID zu erhalten, die für die Orderaufgabe benötigt wird.
	var onceAuthInfo OnceAuthenticationInfoHeader
	err = json.Unmarshal([]byte(authInfoHeader), &onceAuthInfo)
	if err != nil {
		return "", fmt.Errorf("failed to unmarshal x-once-authentication-info header: %v", err)
	}

	if onceAuthInfo.Id == "" {
		return "", fmt.Errorf("invalid once authentication info received, missing challenge ID")
	}

	return onceAuthInfo.Id, nil
}

func (c *Communication) DeleteOrder(challengeId string, orderId string) error {
	// Body ist leer.
	reqHdr := getReadHeaders(c)
	reqHdr.Set("x-once-authentication-info", fmt.Sprintf("{\"id\":\"%s\"}", challengeId))
	reqHdr.Set("x-once-authentication", "TAN_FREI")

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	ctx = WithHeaders(ctx, reqHdr)
	fullURL := c.config.URL + c.config.OrderURL + "/" + orderId
	// Mit leerem Body
	response, err := c.client.Delete(ctx, fullURL)
	if err != nil {
		return err
	}

	if response.StatusCode != 200 {
		return fmt.Errorf("failed to delete order , status code: %d", response.StatusCode)
	}

	return nil
}

// RefreshTokenPeriodically starts a timer that periodically refreshes the access token
func (c *Communication) RefreshTokenPeriodically(interval time.Duration) error {
	return c.startTimer(interval, func() {
		fmt.Println("Refreshing access token...")
		err := c.refreshAccessToken()
		if err != nil {
			c.stopTimer()
			fmt.Printf("Error refreshing token: %v\n", err)
		} else {
			fmt.Println("Access token refreshed successfully")
		}
	})
}

// IsTimerActive returns whether the timer is currently running
func (c *Communication) IsTimerActive() bool {
	return c.isTimerActive
}

func (c *Communication) getAccessTokens() error {

	fmt.Println("Start workflow for getting access token...")
	var response *http.Response
	var err error

	//step 1: OAuth2 Token anfordern (OAuth2 Resource Owner Password Credentials Flow)
	var token ResponseOAuth2Flow

	data := url.Values{}
	data.Set("client_id", c.creds.ClientID)
	data.Set("client_secret", c.creds.ClientSecret)
	data.Set("grant_type", "password")
	data.Set("username", c.creds.AccountID)
	data.Set("password", c.creds.Pin)

	// Code block, damit "defer cancel()" möglichst nah am letzten Gebrauch des Contexts ist.
	{
		ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
		defer cancel()

		response, err = c.client.PostForm(ctx, c.config.OAuthURL, data, &token)
		if err != nil {
			return err
		}
	}

	if response.StatusCode != 200 {
		return fmt.Errorf("failed to get access token, status code: %d", response.StatusCode)
	}

	//step 2 (Session status)

	// session id bauen
	sessionId := uuid.New().String()

	// Request ID bauen aus den letzten 9 Zeichen des aktuellen Timestamps in ms.
	timestamp := time.Now().UnixNano() / int64(time.Millisecond)
	timestampStr := fmt.Sprintf("%d", timestamp)
	requestId := timestampStr[len(timestampStr)-9:]

	//{"clientRequestId":{"sessionId":"{{session_id}}","requestId":"{{request_id}}"}}
	c.infoHeader = fmt.Sprintf("{\"clientRequestId\":{\"sessionId\":\"%s\",\"requestId\":\"%s\"}}", sessionId, requestId)

	var sessionObjs []SessionObject

	//Headers setzen
	reqHdr := http.Header{}
	reqHdr.Set("Content-Type", "application/json")
	reqHdr.Set("Authorization", "Bearer "+token.AccessToken)
	reqHdr.Set("x-http-request-info", c.infoHeader)

	{
		ctx2, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
		defer cancel()

		ctx2 = WithHeaders(ctx2, reqHdr)

		response, err = c.client.GetJSON(ctx2, c.config.URL+"/session/clients/user/v1/sessions", &sessionObjs)
		if err != nil {
			return err
		}
	}

	if response.StatusCode != 200 {
		return fmt.Errorf("failed to get session id, status code: %d", response.StatusCode)
	}

	//step 3 Anlage Validierung einer Session-TAN

	// Um auf ein anderes TAN-Verfahren zu wechseln (Beispiel: P_TAN), wird diese Validation-Schnittstelle
	// erneut aufgerufen. Dabei muss im Header folgende Informationen hinzugefügt werden:
	// x-once-authentication-info: {"typ":"P_TAN"}

	var responseSessionObj SessionObject
	var requestSessionObj SessionObject
	requestSessionObj.Identifier = sessionObjs[0].Identifier
	requestSessionObj.SessionTanActive = true
	requestSessionObj.Activated2FA = true

	sessionUuid := sessionObjs[0].Identifier

	{
		//Headers bleiben gleich
		ctx3, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
		defer cancel()

		ctx3 = WithHeaders(ctx3, reqHdr)

		validateUrl := fmt.Sprintf("%s/session/clients/user/v1/sessions/%s/validate", c.config.URL, sessionUuid)
		response, err = c.client.PostJSON(ctx3, validateUrl, &requestSessionObj, &responseSessionObj)
		if err != nil {
			return err
		}
	}

	if response.StatusCode != 201 {
		return fmt.Errorf("failed to validate session, status code: %d", response.StatusCode)
	}

	//x-once-authentication-info Header auswerten
	authInfoHeader := response.Header.Get("x-once-authentication-info")
	if authInfoHeader == "" {
		return fmt.Errorf("missing x-once-authentication-info header in response")
	}

	var onceAuthInfo OnceAuthenticationInfoHeader
	err = json.Unmarshal([]byte(authInfoHeader), &onceAuthInfo)
	if err != nil {
		return fmt.Errorf("failed to unmarshal x-once-authentication-info header: %v", err)
	}

	// Prüfen
	if !responseSessionObj.SessionTanActive {
		return fmt.Errorf("session tan not active after validation")
	}
	if (onceAuthInfo.Id == "") || (onceAuthInfo.Typ == "") {
		return fmt.Errorf("invalid once authentication info received")
	}

	fmt.Println()

	//Warten auf Phototan Push
	fmt.Println("\nPress Enter after approving the PhotoTAN Push on your device...")
	fmt.Scanln()

	// Step 4: Aktivierung einer Session-Tan

	// Bei Phototan Push muss kein
	// x-once-authentication:123456 //die eigentliche TAN
	// Header gesetzt werden.

	// Setzen des once authentication info headers
	// x-once-authentication-info:{"id":"7654321"} //id der Challenge
	reqHdr.Set("x-once-authentication-info", fmt.Sprintf("{\"id\":\"%s\"}", onceAuthInfo.Id))

	{
		ctx4, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
		defer cancel()

		ctx4 = WithHeaders(ctx4, reqHdr)

		activateUrl := fmt.Sprintf("%s/session/clients/user/v1/sessions/%s", c.config.URL, sessionUuid)
		response, err = c.client.PatchJSON(ctx4, activateUrl, &requestSessionObj, &responseSessionObj)
		if err != nil {
			return err
		}
	}

	if response.StatusCode != 200 {
		return fmt.Errorf("failed to activate session tan, status code: %d", response.StatusCode)
	}

	// Prüfen
	if !responseSessionObj.SessionTanActive {
		return fmt.Errorf("session tan not active after validation")
	}

	// Step5: Zugriffsrechte innerhalb der Session erweitern

	data = url.Values{}
	data.Set("client_id", c.creds.ClientID)
	data.Set("client_secret", c.creds.ClientSecret)
	data.Set("grant_type", "cd_secondary")
	data.Set("token", token.AccessToken)

	{
		ctx5, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
		defer cancel()

		response, err = c.client.PostForm(ctx5, c.config.OAuthURL, data, &token)
		if err != nil {
			return err
		}
	}

	c.mu.Lock()
	c.accessToken = token.AccessToken
	c.refreshToken = token.RefreshToken
	c.mu.Unlock()

	fmt.Println("Session-TAN activated successfully.")
	fmt.Println("Scope:", token.Scope)
	fmt.Printf("Token expires in %d seconds\n", token.ExpiresIn)

	return nil
}

func loadConfig(path string, out interface{}) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	decoder := json.NewDecoder(file)
	err = decoder.Decode(out)
	if err != nil {
		return err
	}
	return nil
}

// startTimer starts a periodic timer that calls the specified function at the given interval
func (c *Communication) startTimer(interval time.Duration, callback func()) error {
	c.mu.Lock()
	if c.isTimerActive {
		c.mu.Unlock()
		return fmt.Errorf("timer is already active")
	}
	c.isTimerActive = true
	c.stopChan = make(chan struct{})
	c.mu.Unlock()

	c.ticker = time.NewTicker(interval)

	go func() {
		defer func() {
			c.mu.Lock()
			c.isTimerActive = false
			c.mu.Unlock()
		}()

		for {
			select {
			case <-c.ticker.C:
				// Call the callback function
				callback()
			case <-c.stopChan:
				// Timer was stopped
				return
			}
		}
	}()

	fmt.Printf("Timer started with interval: %v\n", interval)
	return nil
}

// stopTimer stops the periodic timer
func (c *Communication) stopTimer() {
	c.mu.RLock()
	if !c.isTimerActive {
		c.mu.RUnlock()
		return
	}
	c.mu.RUnlock()

	if c.ticker != nil {
		c.ticker.Stop()
	}

	// Signal the goroutine to stop

	close(c.stopChan)

	// Recreate the stop channel for potential future use
	//c.stopChan = make(chan struct{})

	c.mu.Lock()
	c.isTimerActive = false
	c.mu.Unlock()
	fmt.Println("Timer stopped")
}

func (c *Communication) refreshAccessToken() error {

	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	data := url.Values{}
	data.Set("client_id", c.creds.ClientID)
	data.Set("client_secret", c.creds.ClientSecret)
	data.Set("grant_type", "refresh_token")
	data.Set("refresh_token", c.accessRefreshTokenSnapshot())

	var token ResponseOAuth2Flow

	response, err := c.client.PostForm(ctx, c.config.OAuthURL, data, &token)
	if err != nil {
		return err
	}

	if response.StatusCode != 200 {
		return fmt.Errorf("failed to refresh access token, status code: %d", response.StatusCode)
	}

	c.mu.Lock()
	c.accessToken = token.AccessToken
	c.refreshToken = token.RefreshToken
	c.mu.Unlock()

	fmt.Printf("Token expires in %d seconds\n", token.ExpiresIn)

	return nil
}

func (c *Communication) revokeToken() error {
	ctx, cancel := context.WithTimeout(c.sessionCtx, 5*time.Second)
	defer cancel()

	reqHdr := http.Header{}
	reqHdr.Set("Content-Type", "application/x-www-form-urlencoded")
	reqHdr.Set("Authorization", "Bearer "+c.accessTokenSnapshot())
	ctx = WithHeaders(ctx, reqHdr)

	response, err := c.client.Delete(ctx, c.config.OAuthURL+"/revoke")
	if err != nil {
		return err
	}

	if response.StatusCode != 204 {
		return fmt.Errorf("failed to revoke token, status code: %d", response.StatusCode)
	}

	fmt.Println("Access token revoked successfully.")
	return nil
}

func getReadHeaders(c *Communication) http.Header {
	reqHdr := http.Header{}
	reqHdr.Set("Authorization", "Bearer "+c.accessTokenSnapshot())
	reqHdr.Set("x-http-request-info", c.infoHeader)
	reqHdr.Set("Content-Type", "application/json")
	return reqHdr
}

func (c *Communication) accessTokenSnapshot() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.accessToken
}

func (c *Communication) accessRefreshTokenSnapshot() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.refreshToken
}
