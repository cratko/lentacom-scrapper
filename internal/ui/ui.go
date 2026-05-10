package ui

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"parser/internal/lenta"
	"parser/internal/models"
	"strconv"
)

type Server struct {
	client *lenta.Client
}

func NewServer(client *lenta.Client) *Server {
	return &Server{client: client}
}

func (s *Server) Start(port int) error {
	http.HandleFunc("/", s.handleIndex)
	http.HandleFunc("/api/stores", s.handleStores)
	http.HandleFunc("/api/categories", s.handleCategories)
	http.HandleFunc("/api/items", s.handleItems)
	http.HandleFunc("/api/set-store", s.handleSetStore)

	log.Printf("🚀 UI сервер запущен на http://localhost:%d\n", port)
	return http.ListenAndServe(fmt.Sprintf(":%d", port), nil)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlTemplate)
}

func (s *Server) handleStores(w http.ResponseWriter, r *http.Request) {
	stores, err := s.client.GetStores()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stores)
}

func (s *Server) handleCategories(w http.ResponseWriter, r *http.Request) {
	categories, err := s.client.GetCategories()
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(categories)
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
	catIDStr := r.URL.Query().Get("catId")
	offsetStr := r.URL.Query().Get("offset")
	
	catID, err := strconv.Atoi(catIDStr)
	if err != nil || catID == 0 {
		log.Printf("⚠️ Ошибка парсинга catId: %s, использую по умолчанию 153", catIDStr)
		catID = 153
	}

	offset, _ := strconv.Atoi(offsetStr)
	
	log.Printf("📥 Запрос товаров: catId=%d, offset=%d", catID, offset)
	items, err := s.client.GetItems(catID, offset, 40)
	if err != nil {
		log.Printf("❌ Ошибка GetItems: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(500)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (s *Server) handleSetStore(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	log.Printf("📥 Смена магазина на ID: %s", id)
	stores, _ := s.client.GetStores()
	var foundStore *models.Store
	for _, st := range stores {
		if st.Alias == id {
			foundStore = &st
			break
		}
	}
	if foundStore != nil {
		if err := s.client.SetStore(*foundStore); err != nil {
			log.Printf("❌ Ошибка при смене магазина: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(500)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		log.Printf("✅ Успешно переключено на %s", foundStore.Title)
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(foundStore)
		return
	}
	http.Error(w, "Store not found", 404)
}

const htmlTemplate = `
<!DOCTYPE html>
<html lang="ru">
<head>
    <meta charset="UTF-8">
    <title>Lenta Parser Dashboard</title>
    <style>
        body { font-family: -apple-system, system-ui, sans-serif; margin: 0; background: #f0f2f5; display: flex; flex-direction: column; height: 100vh; }
        header { background: #004697; color: white; padding: 12px 20px; display: flex; justify-content: space-between; align-items: center; box-shadow: 0 2px 4px rgba(0,0,0,0.2); z-index: 100; }
        .main { display: flex; flex: 1; overflow: hidden; padding: 15px; gap: 15px; }
        .column { background: white; border-radius: 8px; display: flex; flex-direction: column; overflow: hidden; box-shadow: 0 1px 3px rgba(0,0,0,0.1); border: 1px solid #ddd; }
        .col-stores { width: 320px; }
        .col-cats { width: 280px; }
        .col-items { flex: 1; }
        .padding { padding: 12px 15px; border-bottom: 1px solid #eee; background: #fafafa; }
        h2 { margin: 0; font-size: 1.1em; color: #333; }
        .scroll { flex: 1; overflow-y: auto; }
        .list-item { padding: 10px 15px; border-bottom: 1px solid #f0f0f0; cursor: pointer; font-size: 0.95em; }
        .list-item:hover { background: #f8f9fa; }
        .active { background: #e0efff; border-left: 4px solid #004697; color: #004697; font-weight: 600; }
        .price-tag { color: #d32f2f; font-weight: bold; font-size: 1.1em; }
        #loader { display: none; background: #ffc107; color: #000; padding: 6px 16px; border-radius: 20px; font-weight: bold; font-size: 0.85em; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        .load-more { text-align: center; padding: 20px; border-top: 1px solid #eee; }
        .btn { background: #004697; color: white; border: none; padding: 8px 16px; border-radius: 6px; cursor: pointer; font-weight: bold; }
        .btn:hover { background: #00336d; }
        #store-badge { background: #fff3cd; color: #856404; padding: 6px 12px; border-radius: 6px; font-size: 0.9em; border: 1px solid #ffeeba; font-weight: 600; }
    </style>
</head>
<body>
    <header>
        <h1 style="margin:0; font-size: 1.4em;">🛰️ Lenta Parser Dashboard</h1>
        <div id="loader">⚙️ ОБРАБОТКА В БРАУЗЕРЕ...</div>
        <div id="store-badge">Магазин не выбран</div>
    </header>

    <div class="main">
        <div class="column col-stores">
            <div class="padding"><h2>🏢 Выбор магазина</h2></div>
            <div id="stores-list" class="scroll"></div>
        </div>
        
        <div class="column col-cats">
            <div class="padding"><h2>📂 Категории</h2></div>
            <div id="categories-list" class="scroll"></div>
        </div>

        <div class="column col-items">
            <div class="padding">
                <div style="display:flex; justify-content: space-between; align-items: center;">
                    <h2>🛒 Товары <span id="items-total-info" style="color:#666; font-weight:normal; font-size:0.8em;"></span></h2>
                </div>
            </div>
            <div id="items-container" class="scroll"></div>
            <div id="load-more-container" class="load-more" style="display:none;">
                <button id="btn-load-more" class="btn" onclick="fetchMore()">Показать еще (+40)</button>
            </div>
        </div>
    </div>

    <script>
        let state = {
            currentStore: null,
            currentCatId: null,
            currentOffset: 0,
            totalItems: 0,
            stores: []
        };

        const loader = document.getElementById('loader');

        async function request(path) {
            console.log("-> Requesting:", path);
            loader.style.display = 'block';
            try {
                const res = await fetch(path);
                const data = await res.json();
                if (!res.ok) throw new Error(data.error || 'API Error');
                return data;
            } catch (e) {
                console.error("!! Request failed:", e);
                alert('Ошибка: ' + e.message);
                return null;
            } finally {
                loader.style.display = 'none';
            }
        }

        async function loadStores() {
            const data = await request('/api/stores');
            if(!data) return;
            state.stores = data;
            renderStores();
        }

        function renderStores() {
            const div = document.getElementById('stores-list');
            div.innerHTML = state.stores.map(s => {
                const activeClass = (state.currentStore && state.currentStore.alias === s.alias) ? 'active' : '';
                return '<div class="list-item ' + activeClass + '" onclick="selectStore(\'' + s.alias + '\')">' +
                       '<strong>' + s.title + '</strong> <small style="color:#777">#' + s.alias + '</small><br>' +
                       '<small>' + s.addressFull + '</small>' +
                       '</div>';
            }).join('');
        }

        async function selectStore(alias) {
            const store = state.stores.find(s => s.alias === alias);
            if(!store) return;
            
            console.log("Setting store context to:", alias);
            const res = await request('/api/set-store?id=' + alias);
            if(res) {
                state.currentStore = store;
                document.getElementById('store-badge').innerText = '📍 ' + store.title + ' (' + store.alias + ')';
                renderStores();
                if(state.currentCatId) {
                    console.log("Refreshing items for current category after store change");
                    reloadItems();
                }
            }
        }

        async function loadCategories() {
            const data = await request('/api/categories');
            if(!data) return;
            const div = document.getElementById('categories-list');
            div.innerHTML = data.map(c => 
                '<div id="cat-row-' + c.id + '" class="list-item" onclick="selectCategory(' + c.id + ')">' +
                c.name +
                '</div>'
            ).join('');
        }

        function selectCategory(id) {
            console.log("Category selected:", id);
            document.querySelectorAll(".col-cats .list-item").forEach(i => i.classList.remove("active"));
            const el = document.getElementById('cat-row-' + id);
            if(el) el.classList.add('active');
            
            state.currentCatId = id;
            reloadItems();
        }

        async function reloadItems() {
            state.currentOffset = 0;
            document.getElementById('items-container').innerHTML = '';
            document.getElementById('items-total-info').innerText = '';
            await fetchMore();
        }

        async function fetchMore() {
            if(!state.currentCatId) {
                console.warn("Attempted to fetch items without category ID");
                return;
            }
            
            const url = '/api/items?catId=' + state.currentCatId + '&offset=' + state.currentOffset;
            console.log("Fetching items:", url);
            const data = await request(url);
            if(!data) return;

            state.totalItems = data.total;
            const container = document.getElementById('items-container');
            
            if(data.items && data.items.length > 0) {
                const html = data.items.map(item => {
                    const imgUrl = (item.images && item.images.length > 0) ? item.images[0].medium : 'https://via.placeholder.com/100';
                    const productUrl = 'https://lenta.com/product/' + item.slug + '-' + item.id + '/';
                    
                    return '<div class="list-item">' +
                           '<div style="display:flex; gap: 15px; align-items:center;">' +
                           '<img src="' + imgUrl + '" style="width: 60px; height: 60px; object-fit: contain; border-radius: 4px; border: 1px solid #eee;">' +
                           '<div style="flex:1;">' +
                           '<a href="' + productUrl + '" target="_blank" style="text-decoration:none; color:#004697; font-weight: 500;">' + item.name + '</a><br>' +
                           '<small style="color:#888;">' + (item.brand || 'Без бренда') + ' (ID: ' + item.id + ')</small>' +
                           '</div>' +
                           '<div class="price-tag">' + (item.prices.price / 100).toFixed(2) + ' ₽</div>' +
                           '</div>' +
                           '</div>';
                }).join('');
                container.innerHTML += html;
                state.currentOffset += data.items.length;
            } else {
                if(state.currentOffset === 0) container.innerHTML = '<div class="padding">Товары не найдены</div>';
            }
            
            document.getElementById('items-total-info').innerText = 'Загружено ' + state.currentOffset + ' из ' + state.totalItems;
            
            const moreContainer = document.getElementById('load-more-container');
            if(state.currentOffset < state.totalItems && data.items && data.items.length > 0) {
                moreContainer.style.display = 'block';
                document.getElementById('btn-load-more').innerText = 'Загрузить еще (осталось ' + (state.totalItems - state.currentOffset) + ')';
            } else {
                moreContainer.style.display = 'none';
            }
        }

        window.addEventListener('DOMContentLoaded', () => {
            loadStores();
            loadCategories();
        });
    </script>
</body>
</html>
`
