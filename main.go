package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"parser/internal/browser"
	"parser/internal/lenta"
	"parser/internal/models"
	"parser/internal/ui"

	"github.com/playwright-community/playwright-go"
)

// App представляет основное приложение, объединяющее клиент, браузер и пул прокси.
type App struct {
	client    *lenta.Client
	browser   *browser.Browser
	proxyPool *browser.ProxyPool
	config    *Config
}

// Config содержит все настройки запуска, передаваемые через флаги.
type Config struct {
	Mode       string
	Headless   bool
	CategoryID int
	StoreAlias string
	Limit      int
	ProxyURL   string
	ProxyFile  string
	OutputFile string
	Port       int
}

func main() {
	cfg := &Config{}
	flag.StringVar(&cfg.Mode, "mode", "items", "Режим работы: items (товары), categories (категории), stores (магазины), mass_items (все товары)")
	uiMode := flag.Bool("ui", false, "Запустить веб-интерфейс Dashboard")
	flag.IntVar(&cfg.Port, "port", 8080, "Порт для Dashboard")
	flag.BoolVar(&cfg.Headless, "headless", true, "Запуск браузера без графического интерфейса")
	flag.IntVar(&cfg.CategoryID, "cat", 153, "ID категории для парсинга")
	flag.StringVar(&cfg.StoreAlias, "store", "", "Alias магазина для фиксации региона")
	flag.IntVar(&cfg.Limit, "limit", 100, "Размер порции данных за один запрос (batch size)")
	flag.StringVar(&cfg.ProxyURL, "proxy", "", "URL одиночного прокси-сервера")
	flag.StringVar(&cfg.ProxyFile, "proxies", "", "Название JSON-файла с пулом прокси (без расширения)")
	flag.StringVar(&cfg.OutputFile, "out", "result", "Название файла для записи результатов (без расширения)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Lenta Parser v2 — Профессиональный инструмент автоматизированного сбора данных.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	app := &App{config: cfg}

	// Инициализация пула прокси при указании соответствующего флага.
	if cfg.ProxyFile != "" {
		pool, err := browser.NewProxyPool(cfg.ProxyFile + ".json")
		if err != nil {
			log.Fatalf("❌ Критическая ошибка пула прокси: %v", err)
		}
		app.proxyPool = pool
		fmt.Printf("🔄 Инициализирован пул на %d прокси.\n", pool.Total())
	}

	// Первичная инициализация клиента с поддержкой ретраев.
	if err := app.initClientWithRetry(); err != nil {
		log.Fatalf("❌ Инициализация невозможна: %v", err)
	}
	defer app.close()

	// Режим интерактивного мониторинга.
	if *uiMode {
		server := ui.NewServer(app.client)
		if err := server.Start(cfg.Port); err != nil {
			log.Fatalf("❌ Ошибка запуска UI-сервера: %v", err)
		}
		return
	}

	// Выбор стратегии выполнения в CLI.
	switch cfg.Mode {
	case "stores":
		app.runStoresMode()
	case "categories":
		app.runCategoriesMode()
	case "items":
		app.runItemsMode()
	case "mass_items":
		app.runMassItemsMode()
	default:
		fmt.Printf("❌ Неподдерживаемый режим: %s\n", cfg.Mode)
	}
}

// initClientWithRetry реализует стратегию циклического перебора прокси до успешной установки сессии.
func (a *App) initClientWithRetry() error {
	maxTries := 1
	if a.proxyPool != nil {
		maxTries = a.proxyPool.Total()
	}

	for i := 0; i < maxTries; i++ {
		err := a.initClient()
		if err == nil {
			return nil
		}

		fmt.Printf("⚠️ Сбой инициализации (попытка %d/%d): %v\n", i+1, maxTries, err)
		a.close()

		if a.proxyPool != nil && i < maxTries-1 {
			fmt.Println("🔄 Переключение на следующий прокси из пула...")
		} else if a.proxyPool == nil {
			return err
		}
	}

	return fmt.Errorf("все методы подключения исчерпаны")
}

// initClient создает базовый браузерный контекст и настраивает сессию.
func (a *App) initClient() error {
	var proxy *playwright.Proxy
	if a.proxyPool != nil {
		proxy = a.proxyPool.GetNext()
	} else if a.config.ProxyURL != "" {
		proxy = &playwright.Proxy{Server: a.config.ProxyURL}
	}

	b, err := browser.NewBrowser(browser.Config{
		Headless:       a.config.Headless,
		ExecutablePath: os.Getenv("CAMOUFOX_PATH"),
		Proxy:          proxy,
	})
	if err != nil {
		return fmt.Errorf("браузер: %w", err)
	}
	a.browser = b

	client, err := lenta.NewClient(b)
	if err != nil {
		return fmt.Errorf("клиент: %w", err)
	}
	a.client = client

	if err := client.InitializeSession(); err != nil {
		return fmt.Errorf("сессия: %w", err)
	}

	return nil
}

// rotate выполняет горячую замену браузерной сессии и прокси в процессе работы.
func (a *App) rotate() error {
	fmt.Println("🔄 Обнаружена блокировка или сбой сетевого узла. Выполняется ротация...")
	a.close()
	return a.initClientWithRetry()
}

// close корректно высвобождает ресурсы системы.
func (a *App) close() {
	if a.client != nil {
		a.client.Close()
		a.client = nil
	}
	if a.browser != nil {
		a.browser.Close()
		a.browser = nil
	}
}

// runStoresMode собирает информацию обо всех точках сети.
func (a *App) runStoresMode() {
	fmt.Println("🏢 Сбор базы магазинов...")
	stores, err := a.client.GetStores()
	if err != nil {
		if a.proxyPool != nil {
			if err := a.rotate(); err == nil {
				a.runStoresMode()
				return
			}
		}
		log.Fatalf("❌ Ошибка сбора магазинов: %v", err)
	}
	saveJSON(a.config.OutputFile, stores)
	renderStoresTable(stores)
}

// runCategoriesMode извлекает иерархию товаров для выбранного региона.
func (a *App) runCategoriesMode() {
	store, _ := getSelectedStore(a.client, a.config.StoreAlias)
	a.client.SetStore(store)

	fmt.Printf("📂 Извлечение дерева категорий для региона %s...\n", store.Alias)
	categories, err := a.client.GetCategories()
	if err != nil {
		if a.proxyPool != nil {
			if err := a.rotate(); err == nil {
				a.runCategoriesMode()
				return
			}
		}
		log.Fatalf("❌ Ошибка сбора категорий: %v", err)
	}
	saveJSON(a.config.OutputFile, categories)
	renderCategoriesTable(categories)
}

// runItemsMode выполняет целевой сбор товаров по конкретной категории.
func (a *App) runItemsMode() {
	store, _ := getSelectedStore(a.client, a.config.StoreAlias)
	a.client.SetStore(store)

	products, err := a.client.GetAllItemsInCategory(a.config.CategoryID, a.config.Limit)
	if err != nil {
		fmt.Printf("⚠️ Сбой на уровне категории: %v. Попытка восстановления через ротацию...\n", err)
		if a.proxyPool != nil {
			if err := a.rotate(); err == nil {
				a.runItemsMode()
				return
			}
		}
		log.Fatalf("❌ Не удалось завершить сбор: %v", err)
	}
	saveJSON(a.config.OutputFile, products)
	renderItemsTable(products)
}

// runMassItemsMode — самый мощный режим для формирования полного слепка данных сети.
func (a *App) runMassItemsMode() {
	stores, err := a.client.GetStores()
	if err != nil {
		fmt.Println("⚠️ Не удалось инициализировать обход сети.")
		return
	}

	var targetStores []models.Store
	if a.config.StoreAlias != "" {
		for _, s := range stores {
			if s.Alias == a.config.StoreAlias {
				targetStores = []models.Store{s}
				break
			}
		}
	} else {
		targetStores = stores
	}

	for _, store := range targetStores {
		fmt.Printf("\n📦 Глобальный сбор: Магазин %s\n", store.Alias)
		a.client.SetStore(store)
		
		categories, err := a.client.GetCategories()
		if err != nil {
			if a.proxyPool != nil && a.rotate() == nil {
				a.client.SetStore(store)
				categories, _ = a.client.GetCategories()
			}
		}

		var storeProducts []models.Product
		for _, cat := range categories {
			fmt.Printf("  ├─ Сбор данных: %s\n", cat.Name)
			prods, err := a.client.GetAllItemsInCategory(cat.ID, a.config.Limit)
			if err != nil {
				if a.proxyPool != nil && a.rotate() == nil {
					a.client.SetStore(store) 
					prods, _ = a.client.GetAllItemsInCategory(cat.ID, a.config.Limit)
				}
			}
			storeProducts = append(storeProducts, prods...)
		}
		saveJSON(fmt.Sprintf("%s_%s", a.config.OutputFile, store.Alias), storeProducts)
	}
}

// Вспомогательные функции рендеринга и обработки.

func renderStoresTable(stores []models.Store) {
	fmt.Printf("\n✅ Объектов найдено: %d\n", len(stores))
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("%-10s | %-20s | %-40s\n", "Alias", "Название", "Адрес")
	fmt.Println("--------------------------------------------------------------------------------")
	for _, s := range stores {
		fmt.Printf("%-10s | %-20s | %-40s\n", s.Alias, truncateString(s.Title, 20), truncateString(s.AddressFull, 40))
	}
}

func renderCategoriesTable(categories []models.Category) {
	fmt.Printf("\n✅ Узлов иерархии: %d\n", len(categories))
	fmt.Println("--------------------------------------------------------------------------------")
	fmt.Printf("%-10s | %-40s\n", "ID", "Название")
	fmt.Println("--------------------------------------------------------------------------------")
	for _, c := range categories {
		fmt.Printf("%-10d | %-40s\n", c.ID, c.Name)
	}
}

func renderItemsTable(products []models.Product) {
	fmt.Printf("\n✅ Результат: %d товаров.\n", len(products))
	fmt.Println("--------------------------------------------------------------------------------------------------------------------------------------------")
	fmt.Printf("%-10s | %-45s | %-12s | %-60s\n", "ID", "Название", "Цена (руб)", "Ссылка")
	fmt.Println("--------------------------------------------------------------------------------------------------------------------------------------------")
	count := 20
	if len(products) < count {
		count = len(products)
	}
	for i := 0; i < count; i++ {
		p := products[i]
		fmt.Printf("%-10d | %-45s | %-12.2f | %-60s\n", p.ID, truncateString(p.Name, 45), float32(p.Prices.Price)/100, p.URL)
	}
}

func getSelectedStore(client *lenta.Client, alias string) (models.Store, error) {
	stores, err := client.GetStores()
	if err != nil {
		return models.Store{}, err
	}
	if alias == "" {
		return stores[0], nil
	}
	for _, s := range stores {
		if s.Alias == alias {
			return s, nil
		}
	}
	return stores[0], nil
}

func saveJSON(path string, data interface{}) {
	finalPath := path + ".json"
	bytes, _ := json.MarshalIndent(data, "", "  ")
	_ = os.WriteFile(finalPath, bytes, 0644)
	fmt.Printf("💾 Файл сформирован: %s\n", finalPath)
}

func truncateString(s string, l int) string {
	if len(s) <= l {
		return s
	}
	return s[:l-3] + "..."
}
