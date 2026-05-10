package browser

import (
	"fmt"
	"os"

	"github.com/playwright-community/playwright-go"
)

// Browser представляет обертку над экземпляром Playwright и жизненным циклом браузера.
type Browser struct {
	pw      *playwright.Playwright
	Browser playwright.Browser
}

// Config содержит параметры конфигурации браузера.
type Config struct {
	Headless       bool
	ExecutablePath string
	Proxy          *playwright.Proxy
}

// NewBrowser создает и инициализирует новый экземпляр браузера Camoufox.
func NewBrowser(cfg Config) (*Browser, error) {
	pw, err := playwright.Run()
	if err != nil {
		return nil, fmt.Errorf("ошибка запуска playwright: %w", err)
	}

	execPath := cfg.ExecutablePath
	if execPath == "" {
		execPath = os.Getenv("CAMOUFOX_PATH")
	}
	if execPath == "" {
		// Путь по умолчанию для Windows при отсутствии переменной окружения.
		execPath = `./camoufox/camoufox.exe`
	}

	launchOptions := playwright.BrowserTypeLaunchOptions{
		ExecutablePath: playwright.String(execPath),
		Headless:       playwright.Bool(cfg.Headless),
		Args: []string{
			"--disable-blink-features=AutomationControlled",
		},
	}

	if cfg.Proxy != nil {
		launchOptions.Proxy = cfg.Proxy
	}

	// Инициализация браузера на базе Firefox (ядро Camoufox).
	browser, err := pw.Firefox.Launch(launchOptions)
	if err != nil {
		_ = pw.Stop()
		return nil, fmt.Errorf("ошибка запуска camoufox по пути %s: %w", execPath, err)
	}

	return &Browser{
		pw:      pw,
		Browser: browser,
	}, nil
}

// Close корректно завершает работу браузера и Playwright.
func (b *Browser) Close() error {
	if err := b.Browser.Close(); err != nil {
		_ = b.pw.Stop()
		return err
	}
	return b.pw.Stop()
}

// NewPageWithAntiDetect создает новую страницу в чистом контексте.
func (b *Browser) NewPageWithAntiDetect() (playwright.Page, error) {
	// Camoufox автоматически скрывает признаки автоматизации на уровне ядра.
	context, err := b.Browser.NewContext()
	if err != nil {
		return nil, fmt.Errorf("ошибка создания контекста: %w", err)
	}

	return context.NewPage()
}
