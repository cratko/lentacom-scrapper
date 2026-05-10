package lenta

import (
	"encoding/json"
	"fmt"
	"parser/internal/models"
	"strings"
	"time"
)

// GetStores возвращает список доступных магазинов через внутреннее API.
// Реализует механизм повторных попыток при получении ошибки 429 (Too Many Requests).
func (c *Client) GetStores() ([]models.Store, error) {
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

                    const res = await fetch("https://lenta.com/api-gateway/v1/stores/pickup/search", {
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
                        "body": JSON.stringify({}),
                        "credentials": "include"
                    });

                    if (!res.ok) {
                        throw new Error("API_STATUS_" + res.status);
                    }

                    return await res.json();
                } catch (e) {
                    console.error('Error in GetStores script:', e);
                    throw e;
                }
            })()
        `, sharedJSHelpers)

		rawResult, err := c.page.Evaluate(script)
		if err != nil {
			if strings.Contains(err.Error(), "API_STATUS_429") {
				pauseSec := try * 10
				fmt.Printf("⚠️ Too Many Requests (429) при получении магазинов. Пауза %d сек...\n", pauseSec)
				time.Sleep(time.Duration(pauseSec) * time.Second)
				continue
			}
			return nil, fmt.Errorf("ошибка выполнения скрипта получения магазинов: %w", err)
		}

		byteData, err := json.Marshal(rawResult)
		if err != nil {
			return nil, fmt.Errorf("ошибка маршалинга данных магазинов: %w", err)
		}

		var response models.StoresResponse
		if err := json.Unmarshal(byteData, &response); err != nil {
			return nil, fmt.Errorf("ошибка демаршалинга ответа API магазинов: %w (data: %s)", err, string(byteData))
		}

		return response.Items, nil
	}

	return nil, fmt.Errorf("превышено количество попыток при ошибке 429 для магазинов")
}
