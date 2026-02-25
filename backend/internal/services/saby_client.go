package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"

	"hozshop/internal/models"
)

// SabyClient is a client for the СБИС (Saby) REST/JSON-RPC API.
// It manages session tokens and provides methods for fetching catalog data.
type SabyClient struct {
	baseURL    string
	login      string
	password   string
	mockMode   bool      // set via MOCK_MODE=true; bypasses СБИС and returns test data
	sid        string    // current session token
	sidExpires time.Time // when to refresh the session
	mu         sync.RWMutex
	httpClient *http.Client
}

// jsonRPCRequest is the standard СБИС JSON-RPC request envelope.
type jsonRPCRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params"`
	ID      int         `json:"id"`
}

// NewSabyClient creates a new SabyClient.
// When mockMode is true the client returns test data without any СБИС network calls.
func NewSabyClient(baseURL, login, password string, mockMode bool) *SabyClient {
	if mockMode {
		log.Println("MOCK_MODE=true — serving test data without СБИС")
	} else if login == "" {
		log.Println("Warning: СБИС credentials not set and MOCK_MODE not enabled")
	}
	return &SabyClient{
		baseURL:  baseURL,
		login:    login,
		password: password,
		mockMode: mockMode,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// isMock returns true when mock mode is active.
func (c *SabyClient) isMock() bool { return c.mockMode }

// authenticate obtains a new session token from СБИС.
func (c *SabyClient) authenticate() error {
	reqBody := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  "СБИС.Аутентификация",
		Params: map[string]interface{}{
			"Логин":  c.login,
			"Пароль": c.password,
		},
		ID: 1,
	}

	respBytes, err := c.doPost(c.baseURL+"/auth/service/", reqBody, "")
	if err != nil {
		return fmt.Errorf("authentication request failed: %w", err)
	}

	var resp struct {
		Result string `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &resp); err != nil {
		return fmt.Errorf("failed to parse auth response: %w", err)
	}
	if resp.Error != nil {
		return fmt.Errorf("СБИС auth error %d: %s", resp.Error.Code, resp.Error.Message)
	}

	c.mu.Lock()
	c.sid = resp.Result
	c.sidExpires = time.Now().Add(8 * time.Hour) // sessions are valid for ~8 hours
	c.mu.Unlock()

	log.Println("СБИС authentication successful")
	return nil
}

// getSID returns a valid session token, authenticating if necessary.
func (c *SabyClient) getSID() (string, error) {
	c.mu.RLock()
	sid := c.sid
	expires := c.sidExpires
	c.mu.RUnlock()

	if sid != "" && time.Now().Before(expires) {
		return sid, nil
	}

	if err := c.authenticate(); err != nil {
		return "", err
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.sid, nil
}

// call performs an authenticated JSON-RPC call against https://online.sbis.ru/service/.
// On session expiry (error code 49) it re-authenticates and retries once.
func (c *SabyClient) call(method string, params interface{}) (json.RawMessage, error) {
	sid, err := c.getSID()
	if err != nil {
		return nil, err
	}

	reqBody := jsonRPCRequest{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
		ID:      1,
	}

	respBytes, err := c.doPost(c.baseURL+"/service/", reqBody, sid)
	if err != nil {
		return nil, err
	}

	var result struct {
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("failed to parse СБИС response: %w", err)
	}

	if result.Error != nil {
		// Error code 49 means session expired — re-authenticate and retry
		if result.Error.Code == 49 {
			c.mu.Lock()
			c.sid = ""
			c.mu.Unlock()
			if err := c.authenticate(); err != nil {
				return nil, err
			}
			return c.call(method, params) // single retry
		}
		return nil, fmt.Errorf("СБИС API error %d: %s", result.Error.Code, result.Error.Message)
	}

	return result.Result, nil
}

// doPost sends a POST request with an optional session ID header.
func (c *SabyClient) doPost(url string, body interface{}, sid string) ([]byte, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest("POST", url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if sid != "" {
		req.Header.Set("X-SBISSessionID", sid)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// GetProducts fetches the product nomenclature from СБИС.
// Returns a flat list; stock is populated separately via GetStocks.
func (c *SabyClient) GetProducts(page, perPage int) ([]models.Product, int, error) {
	if c.isMock() {
		return mockProducts, len(mockProducts), nil
	}
	params := map[string]interface{}{
		"Фильтр": map[string]interface{}{
			"Удален": false,
		},
		"Навигация": map[string]interface{}{
			"РазмерСтраницы": perPage,
			"Страница":       page - 1, // СБИС uses 0-based pages
		},
	}

	result, err := c.call("СБИС.СписокНоменклатуры", params)
	if err != nil {
		return nil, 0, err
	}

	// Parse СБИС response — field names are in Russian
	var sabyResp struct {
		Номенклатура []struct {
			НомерНоменклатуры  string  `json:"НомерНоменклатуры"`
			Наименование       string  `json:"Наименование"`
			Описание           string  `json:"Описание"`
			Цена               float64 `json:"Цена"`
			Картинка           string  `json:"Картинка"`
			РазделНоменклатуры string  `json:"РазделНоменклатуры"`
			Единица            string  `json:"Единица"`
		} `json:"Номенклатура"`
		ВсегоЗаписей int `json:"ВсегоЗаписей"`
	}

	if err := json.Unmarshal(result, &sabyResp); err != nil {
		log.Printf("Warning: failed to parse products response: %v", err)
		return []models.Product{}, 0, nil
	}

	products := make([]models.Product, 0, len(sabyResp.Номенклатура))
	for _, item := range sabyResp.Номенклатура {
		products = append(products, models.Product{
			ID:          item.НомерНоменклатуры,
			Name:        item.Наименование,
			Description: item.Описание,
			Price:       item.Цена,
			ImageURL:    item.Картинка,
			CategoryID:  item.РазделНоменклатуры,
			Unit:        item.Единица,
			InStock:     true, // updated by GetStocks
		})
	}

	return products, sabyResp.ВсегоЗаписей, nil
}

// GetStocks returns a map of productID → stock quantity for the given IDs.
func (c *SabyClient) GetStocks(productIDs []string) (map[string]int, error) {
	if c.isMock() {
		stocks := make(map[string]int, len(mockProducts))
		for _, p := range mockProducts {
			stocks[p.ID] = p.Stock
		}
		return stocks, nil
	}
	params := map[string]interface{}{
		"Номенклатура": productIDs,
	}

	result, err := c.call("СБИС.ОстаткиНоменклатуры", params)
	if err != nil {
		return nil, err
	}

	var sabyResp []struct {
		НомерНоменклатуры string  `json:"НомерНоменклатуры"`
		Количество        float64 `json:"Количество"`
	}

	stocks := make(map[string]int)
	if err := json.Unmarshal(result, &sabyResp); err != nil {
		log.Printf("Warning: failed to parse stocks response: %v", err)
		return stocks, nil
	}

	for _, item := range sabyResp {
		stocks[item.НомерНоменклатуры] = int(item.Количество)
	}
	return stocks, nil
}

// GetCategories fetches the category tree from СБИС.
func (c *SabyClient) GetCategories() ([]models.Category, error) {
	if c.isMock() {
		return mockCategories, nil
	}
	result, err := c.call("СБИС.СписокРазделовНоменклатуры", map[string]interface{}{})
	if err != nil {
		return nil, err
	}

	var sabyResp []struct {
		Идентификатор string `json:"Идентификатор"`
		Наименование  string `json:"Наименование"`
		Родитель      string `json:"Родитель"`
	}

	if err := json.Unmarshal(result, &sabyResp); err != nil {
		log.Printf("Warning: failed to parse categories response: %v", err)
		return []models.Category{}, nil
	}

	// Build id → *Category map
	catMap := make(map[string]*models.Category, len(sabyResp))
	order := make([]string, 0, len(sabyResp))
	for _, item := range sabyResp {
		cat := &models.Category{
			ID:       item.Идентификатор,
			Name:     item.Наименование,
			ParentID: item.Родитель,
		}
		catMap[item.Идентификатор] = cat
		order = append(order, item.Идентификатор)
	}

	// Attach children to parents; collect roots
	var roots []models.Category
	for _, id := range order {
		cat := catMap[id]
		if cat.ParentID == "" {
			roots = append(roots, *cat)
		} else if parent, ok := catMap[cat.ParentID]; ok {
			parent.Children = append(parent.Children, *cat)
		}
	}

	return roots, nil
}

// CreateOrder sends an order document to СБИС.
func (c *SabyClient) CreateOrder(order *models.Order) error {
	if c.isMock() {
		log.Printf("Mock mode: order %s from %s accepted (not sent to СБИС)", order.ID, order.CustomerName)
		return nil
	}
	items := make([]map[string]interface{}, 0, len(order.Items))
	for _, item := range order.Items {
		items = append(items, map[string]interface{}{
			"Номенклатура": item.ProductID,
			"Количество":   item.Quantity,
			"Цена":         item.Price,
		})
	}

	params := map[string]interface{}{
		"Документ": map[string]interface{}{
			"Тип":         "РеализацияТоваровУслуг",
			"Контрагент":  order.CustomerName,
			"Телефон":     order.Phone,
			"Адрес":       order.Address,
			"Комментарий": order.Comment,
			"Доставка":    order.Delivery,
			"Товары":      items,
		},
	}

	_, err := c.call("СБИС.ЗаписатьДокумент", params)
	return err
}
