package lenta

import (
	"encoding/json"
	"fmt"
	"parser/internal/models"
	"strings"
	"time"
)

// GetItems загружает одну страницу товаров для указанной категории.
// Данные извлекаются через прямой вызов внутреннего API во внутреннем контексте страницы.
// Поддерживает автоматическую обработку лимитов (429 Too Many Requests).
func (c *Client) GetItems(categoryID int, offset int, limit int) (*models.ItemsResponse, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isInit {
		return nil, fmt.Errorf("клиент не инициализирован")
	}

	args := map[string]interface{}{
		"catID":  categoryID,
		"offset": offset,
		"limit":  limit,
	}

	for try := 1; try <= 5; try++ {
		script := fmt.Sprintf(`
            async (args) => {
                %s
                const auth = await getLentaAuth();

                const payload = {
                    "categoryId": parseInt(args.catID),
                    "limit": parseInt(args.limit) || 40,
                    "offset": parseInt(args.offset) || 0,
                    "filters": { "checkbox": [], "multicheckbox": [], "range": [] },
                    "sort": { "type": "popular", "order": "desc" }
                };

                const res = await fetch("https://lenta.com/api-gateway/v1/catalog/items", {
                    "method": "POST",
                    "headers": {
                        "accept": "application/json",
                        "content-type": "application/json",
                        "client": "angular_web_0.0.2",
                        "sessiontoken": auth.token,
                        "deviceid": auth.deviceId,
                        "experiments": auth.experiments,
                        "x-device-web-platform": "desktop_web",
                        "x-domain": "moscow",
                        "x-delivery-mode": "pickup",
                        "x-platform": "omniweb",
                        "x-retail-brand": "lo",
                        "x-user-session-id": auth.siteSessionId
                    },
                    "body": JSON.stringify(payload),
                    "credentials": "include"
                });

                if (!res.ok) throw new Error("API_STATUS_" + res.status);
                return await res.json();
            }
        `, sharedJSHelpers)

		rawResult, err := c.page.Evaluate(script, args)
		if err != nil {
			if strings.Contains(err.Error(), "API_STATUS_429") {
				pauseSec := try * 10
				fmt.Printf("⚠️ Too Many Requests (429). Категория %d. Пауза %d сек (попытка %d/5)...\n", categoryID, pauseSec, try)
				time.Sleep(time.Duration(pauseSec) * time.Second)
				continue
			}
			return nil, fmt.Errorf("ошибка выполнения скрипта получения товаров: %w", err)
		}

		byteData, err := json.Marshal(rawResult)
		if err != nil {
			return nil, fmt.Errorf("ошибка маршалинга данных товаров: %w", err)
		}

		var response models.ItemsResponse
		if err := json.Unmarshal(byteData, &response); err != nil {
			return nil, fmt.Errorf("ошибка демаршалинга ответа API товаров: %w", err)
		}

		return &response, nil
	}

	return nil, fmt.Errorf("превышено количество попыток при ошибке 429 для категории %d", categoryID)
}

// GetAllItemsInCategory последовательно загружает все товары в категории, обходя страницы пагинации.
// Параметр limit задает количество товаров за один запрос (batch size).
func (c *Client) GetAllItemsInCategory(categoryID int, limit int) ([]models.Product, error) {
	var allItems []models.Product
	if limit <= 0 {
		limit = 100
	}
	offset := 0

	for {
		resp, err := c.GetItems(categoryID, offset, limit)
		if err != nil {
			return nil, err
		}

		for i := range resp.Items {
			resp.Items[i].URL = resp.Items[i].GetURL()
		}

		allItems = append(allItems, resp.Items...)
		
		if len(allItems) >= resp.Total || len(resp.Items) == 0 {
			break
		}
		
		offset += limit
		fmt.Printf("⏳ Сбор данных категории %d: загружено %d из %d...\n", categoryID, len(allItems), resp.Total)
	}

	return allItems, nil
}
