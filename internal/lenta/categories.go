package lenta

import (
	"encoding/json"
	"fmt"
	"parser/internal/models"
	"strings"
	"time"
)

// GetCategories загружает полное дерево категорий товаров через внутренний API.
// Реализует механизм повторных попыток при получении ошибки 429 (Too Many Requests).
func (c *Client) GetCategories() ([]models.Category, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isInit {
		return nil, fmt.Errorf("клиент не инициализирован")
	}

	for try := 1; try <= 5; try++ {
		script := fmt.Sprintf(`
            (async () => {
                try {
                    %s
                    const auth = await getLentaAuth();

                    const url = "https://lenta.com/api-gateway/v1/catalog/categories?timestamp=" + Date.now();
                    const res = await fetch(url, {
                        "method": "GET",
                        "headers": {
                            "accept": "application/json",
                            "client": "angular_web_0.0.2",
                            "sessiontoken": auth.token,
                            "deviceid": auth.deviceId,
                            "experiments": auth.experiments,
                            "x-device-web-platform": "desktop_web",
                            "x-domain": "moscow",
                            "x-platform": "omniweb",
                            "x-retail-brand": "lo",
                            "x-user-session-id": auth.siteSessionId
                        },
                        "credentials": "include"
                    });

                    if (!res.ok) {
                        throw new Error("API_STATUS_" + res.status);
                    }

                    return await res.json();
                } catch (e) {
                    console.error('Error in GetCategories script:', e);
                    throw e;
                }
            })()
        `, sharedJSHelpers)

		rawResult, err := c.page.Evaluate(script)
		if err != nil {
			if strings.Contains(err.Error(), "API_STATUS_429") {
				pauseSec := try * 10
				fmt.Printf("⚠️ Too Many Requests (429) при получении категорий. Пауза %d сек...\n", pauseSec)
				time.Sleep(time.Duration(pauseSec) * time.Second)
				continue
			}
			return nil, fmt.Errorf("ошибка выполнения скрипта получения категорий: %w", err)
		}

		byteData, err := json.Marshal(rawResult)
		if err != nil {
			return nil, fmt.Errorf("ошибка маршалинга данных категорий: %w", err)
		}

		var response models.CategoriesResponse
		if err := json.Unmarshal(byteData, &response); err != nil {
			return nil, fmt.Errorf("ошибка демаршалинга ответа API категорий: %w (data: %s)", err, string(byteData))
		}

		return response.Categories, nil
	}

	return nil, fmt.Errorf("превышено количество попыток при ошибке 429 для категорий")
}
