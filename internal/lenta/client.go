package lenta

import (
	"encoding/json"
	"fmt"
	"log"
	"parser/internal/browser"
	"parser/internal/models"
	"sync"

	"github.com/playwright-community/playwright-go"
)

// Client представляет собой клиент для взаимодействия с API lenta.com через контекст браузера.
type Client struct {
	browser *browser.Browser
	page    playwright.Page
	isInit  bool
	mu      sync.Mutex
}

// NewClient создает и инициализирует новый клиент Lenta.
func NewClient(b *browser.Browser) (*Client, error) {
	page, err := b.NewPageWithAntiDetect()
	if err != nil {
		return nil, fmt.Errorf("ошибка создания страницы: %w", err)
	}

	return &Client{
		browser: b,
		page:    page,
	}, nil
}

// Close корректно закрывает страницу браузера, связанную с клиентом.
func (c *Client) Close() error {
	if c.page != nil {
		return c.page.Close()
	}
	return nil
}

// InitializeSession выполняет первичный переход на сайт для генерации кук и сессионных данных.
func (c *Client) InitializeSession() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	fmt.Println("🌐 Инициализация браузерной сессии Lenta.com...")
	
	// Переход на страницу каталога для гарантированной инициализации всех механизмов авторизации.
	_, err := c.page.Goto("https://lenta.com/catalog/", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateNetworkidle,
	})
	if err != nil {
		return fmt.Errorf("ошибка перехода на lenta.com: %w", err)
	}

	// Ожидание завершения фоновых процессов и прохождения проверок защиты.
	c.page.WaitForTimeout(5000)

	c.isInit = true
	return nil
}

// Page возвращает текущий экземпляр страницы Playwright.
func (c *Client) Page() playwright.Page {
	return c.page
}

// SetStore устанавливает контекст выбранного магазина, используя внедрение JS-скрипта.
func (c *Client) SetStore(store models.Store) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.isInit {
		return fmt.Errorf("клиент не инициализирован")
	}

	fmt.Printf("🏪 Смена магазина на: %s (%s)...\n", store.Alias, store.AddressFull)

	storeJSON, err := json.Marshal(store)
	if err != nil {
		return fmt.Errorf("ошибка маршалинга данных магазина: %w", err)
	}

	// Выполнение скрипта для обновления кук и синхронизации стейта через API-gateway.
	script := fmt.Sprintf(`
        (async () => {
            %s
            const store = %s;
            try {
                return await setLentaStore(store);
            } catch (e) {
                console.error('setLentaStore error:', e);
                throw e;
            }
        })()
    `, sharedJSHelpers, string(storeJSON))

	_, err = c.page.Evaluate(script)
	if err != nil {
		return fmt.Errorf("ошибка JS при смене магазина: %w", err)
	}

	// Переход в каталог для обновления визуального состояния и стейта приложения.
	_, err = c.page.Goto("https://lenta.com/catalog/", playwright.PageGotoOptions{
		WaitUntil: playwright.WaitUntilStateDomcontentloaded,
	})
	if err != nil {
		log.Printf("⚠️ Предупреждение: ошибка обновления страницы: %v", err)
	}
	c.page.WaitForTimeout(1000)

	fmt.Printf("✅ Магазин успешно изменен на: %s\n", store.Alias)
	return nil
}
