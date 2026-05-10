package browser

import (
	"encoding/json"
	"fmt"
	"os"
	"parser/internal/models"
	"sync"

	"github.com/playwright-community/playwright-go"
)

// ProxyPool управляет списком прокси и их ротацией.
type ProxyPool struct {
	proxies []models.ProxyConfig
	current int
	mu      sync.Mutex
}

// NewProxyPool создает новый пул прокси из JSON-файла.
func NewProxyPool(filePath string) (*ProxyPool, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения файла прокси: %w", err)
	}

	var proxies []models.ProxyConfig
	if err := json.Unmarshal(data, &proxies); err != nil {
		return nil, fmt.Errorf("ошибка демаршалинга JSON прокси: %w", err)
	}

	if len(proxies) == 0 {
		return nil, fmt.Errorf("пул прокси пуст")
	}

	return &ProxyPool{
		proxies: proxies,
		current: 0,
	}, nil
}

// GetNext возвращает следующий прокси из пула в формате Playwright.
func (p *ProxyPool) GetNext() *playwright.Proxy {
	p.mu.Lock()
	defer p.mu.Unlock()

	cfg := p.proxies[p.current]
	p.current = (p.current + 1) % len(p.proxies)

	proxy := &playwright.Proxy{
		Server: cfg.Server,
	}
	if cfg.Username != "" {
		proxy.Username = playwright.String(cfg.Username)
	}
	if cfg.Password != "" {
		proxy.Password = playwright.String(cfg.Password)
	}

	return proxy
}

// Total возвращает общее количество прокси в пуле.
func (p *ProxyPool) Total() int {
	return len(p.proxies)
}
