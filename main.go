package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type Lot struct {
	ID          int               `json:"id"`
	Category    string            `json:"category"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	ImageURL    string            `json:"image_url"`
	Details     map[string]string `json:"details"`
	Price       int               `json:"price"`
	Leader      string            `json:"leader"`
	EndTime     time.Time         `json:"end_time"`
	IsFinished  bool              `json:"is_finished"`
}

type Bid struct {
	LotID    int    `json:"lot_id"`
	LotTitle string `json:"lot_title"`
	User     string `json:"user"`
	Amount   int    `json:"amount"`
	Time     string `json:"time"`
}

var (
	mu     sync.Mutex
	nextID = 3
	lots   = []Lot{
		{
			ID:          1,
			Category:    "Транспорт и техника",
			Title:       "Легковой автомобиль BMW M5 (F90)",
			Description: "Автомобиль в отличном состоянии, один владелец, полное ТО у официального дилера. Зимняя резина в комплекте.",
			ImageURL:    "https://images.unsplash.com/photo-1555215695-3004980adade?auto=format&fit=crop&w=600&q=80",
			Details: map[string]string{
				"Марка":         "BMW",
				"Модель":        "M5 (F90)",
				"Год выпуска":   "2019",
				"Пробег":        "68 000 км",
				"VIN":           "WBSJF010X0B459102",
				"Тип двигателя": "Бензин",
			},
			Price:   1200000,
			Leader:  "—",
			EndTime: time.Now().Add(5 * time.Minute),
		},
		{
			ID:          2,
			Category:    "Недвижимость",
			Title:       "Нежилое помещение свободного назначения",
			Description: "Помещение на первом этаже с отдельным входом, подходит под офис или торговую точку. Высокие потолки.",
			ImageURL:    "https://images.unsplash.com/photo-1497366216548-37526070297c?auto=format&fit=crop&w=600&q=80",
			Details: map[string]string{
				"Тип объекта":       "Офисное помещение",
				"Площадь":           "84.5 м²",
				"Этаж":              "1 из 5",
				"Регион / Адрес":    "г. Челябинск, пр-т Комсомольский, 42",
				"Кадастровый номер": "74:36:0704002:1184",
			},
			Price:   3400000,
			Leader:  "—",
			EndTime: time.Now().Add(8 * time.Minute),
		},
	}
	bids = []Bid{}
)

func main() {
	http.HandleFunc("/", handleIndex)
	http.HandleFunc("/state", handleState)
	http.HandleFunc("/create", handleCreate)
	http.HandleFunc("/bid", handleBid)

	fmt.Println("ГИС Торги (локальный портал): http://localhost:8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Ошибка запуска сервера: %v\n", err)
	}
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, htmlPage)
}

func handleState(w http.ResponseWriter, r *http.Request) {
	mu.Lock()
	defer mu.Unlock()

	for i := range lots {
		if time.Now().After(lots[i].EndTime) {
			lots[i].IsFinished = true
		}
	}

	response := map[string]any{
		"lots": lots,
		"bids": bids,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, "Ошибка кодирования ответа", http.StatusInternalServerError)
	}
}

func handleCreate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Только POST", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Category    string            `json:"category"`
		Title       string            `json:"title"`
		Description string            `json:"description"`
		ImageURL    string            `json:"image_url"`
		Details     map[string]string `json:"details"`
		Price       int               `json:"price"`
		Sec         int               `json:"sec"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}
	if req.Title == "" || req.Price <= 0 {
		http.Error(w, "Укажите наименование лота и начальную цену", http.StatusBadRequest)
		return
	}
	if req.Sec < 10 {
		req.Sec = 120
	}

	if req.Details == nil {
		req.Details = make(map[string]string)
	}

	mu.Lock()
	defer mu.Unlock()

	newLot := Lot{
		ID:          nextID,
		Category:    req.Category,
		Title:       req.Title,
		Description: req.Description,
		ImageURL:    req.ImageURL,
		Details:     req.Details,
		Price:       req.Price,
		Leader:      "—",
		EndTime:     time.Now().Add(time.Duration(req.Sec) * time.Second),
	}
	nextID++

	lots = append(lots, newLot)
	w.WriteHeader(http.StatusCreated)
}

func handleBid(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	amountStr := r.URL.Query().Get("amount")
	user := r.URL.Query().Get("user")

	if user == "" {
		user = "Участник №1"
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Некорректный ID лота", http.StatusBadRequest)
		return
	}

	amount, err := strconv.Atoi(amountStr)
	if err != nil {
		http.Error(w, "Некорректная сумма ставки", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	for i := range lots {
		if lots[i].ID == id {
			if time.Now().After(lots[i].EndTime) {
				lots[i].IsFinished = true
				http.Error(w, "Приём ценовых предложений окончен", http.StatusBadRequest)
				return
			}
			if amount <= lots[i].Price {
				http.Error(w, "Предложение должно превышать текущую цену лота", http.StatusBadRequest)
				return
			}

			lots[i].Price = amount
			lots[i].Leader = user

			if time.Until(lots[i].EndTime) < 10*time.Second {
				lots[i].EndTime = lots[i].EndTime.Add(10 * time.Second)
			}

			newBid := Bid{
				LotID:    id,
				LotTitle: lots[i].Title,
				User:     user,
				Amount:   amount,
				Time:     time.Now().Format("15:04:05"),
			}
			bids = append(bids, newBid)

			w.WriteHeader(http.StatusOK)
			return
		}
	}

	http.Error(w, "Извещение не найдено", http.StatusNotFound)
}

const htmlPage = `<!DOCTYPE html>
<html lang="ru">
<head>
	<meta charset="utf-8">
	<title>ГИС Торги — Официальный портал проведения торгов</title>
	<link rel="icon" href="data:image/svg+xml,<svg xmlns=%22http://www.w3.org/2000/svg%22 viewBox=%220 0 100 100%22><text y=%22.9em%22 font-size=%2290%22>🏛️</text></svg>">
	<style>
		:root {
			--red: #d52b1e;
			--red-dark: #b01e14;
			--red-light: #fef2f2;
			--bg: #f4f5f7;
			--border: #dcdfe4;
			--text: #1f2937;
			--muted: #6b7280;
		}
		* { box-sizing: border-box; }
		body {
			font-family: system-ui, -apple-system, "Segoe UI", Roboto, sans-serif;
			font-size: 15px; line-height: 1.5; margin: 0; background: var(--bg); color: var(--text);
		}
		header { background: #ffffff; border-bottom: 3px solid var(--red); padding: 16px 0; }
		.container { max-width: 1180px; margin: 0 auto; padding: 0 20px; }
		.brand { display: flex; align-items: center; gap: 14px; }
		.emblem {
			width: 42px; height: 42px; background: var(--red); color: #fff; font-weight: 800;
			font-size: 18px; display: flex; align-items: center; justify-content: center; border-radius: 4px;
		}
		.brand-title { font-size: 20px; font-weight: 700; color: #111; }
		.brand-sub { font-size: 13px; color: var(--muted); }
		.tabs { display: flex; flex-wrap: wrap; gap: 8px; margin: 22px 0; }
		.tab {
			background: #fff; border: 1px solid var(--border); color: var(--text);
			padding: 9px 16px; border-radius: 4px; cursor: pointer; font-weight: 500; transition: 0.15s;
		}
		.tab:hover { border-color: var(--red); color: var(--red); }
		.tab.active { background: var(--red); border-color: var(--red); color: #fff; }
		.grid { display: grid; grid-template-columns: 1.7fr 1fr; gap: 24px; align-items: start; padding-bottom: 40px; }
		@media (max-width: 900px) { .grid { grid-template-columns: 1fr; } }
		.card { background: #fff; border: 1px solid var(--border); border-radius: 6px; padding: 20px; margin-bottom: 18px; }
		.card-title {
			font-size: 17px; font-weight: 700; margin: 0 0 14px 0; padding-bottom: 10px;
			border-bottom: 1px solid var(--border); display: flex; justify-content: space-between; align-items: center;
		}
		.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 12px; }
		.field { display: flex; flex-direction: column; gap: 4px; }
		.field.full { grid-column: 1 / -1; }
		label { font-size: 13px; font-weight: 600; color: #374151; }
		input, select, textarea {
			font-size: 15px; padding: 9px 12px; border: 1px solid #cbd5e1; border-radius: 4px; background: #fff; font-family: inherit;
		}
		textarea { resize: vertical; min-height: 80px; }
		input:focus, select:focus, textarea:focus { outline: none; border-color: var(--red); }
		button.btn-red {
			background: var(--red); color: #fff; border: 1px solid var(--red); font-size: 15px;
			font-weight: 600; padding: 10px 18px; border-radius: 4px; cursor: pointer; transition: all 0.2s ease-in-out;
		}
		button.btn-red:hover { background: #fff; color: var(--red); }
		button.btn-red:disabled { background: #9ca3af; border-color: #9ca3af; cursor: default; }
		button.btn-outline {
			background: #fff; color: var(--text); border: 1px solid var(--border); font-size: 14px;
			font-weight: 500; padding: 8px 14px; border-radius: 4px; cursor: pointer; transition: 0.15s;
		}
		button.btn-outline:hover { border-color: var(--red); color: var(--red); }
		button.btn-sm { padding: 6px 10px; font-size: 13px; }
		
		.lot { background: #fff; border: 1px solid var(--border); border-left: 4px solid var(--red); border-radius: 6px; margin-bottom: 16px; overflow: hidden; }
		.lot.done { border-left-color: #9ca3af; opacity: 0.85; }
		.lot-img { width: 100%; height: 200px; object-fit: cover; background: #f3f4f6; }
		.lot-body { padding: 18px 20px; }
		.lot-header { display: flex; justify-content: space-between; align-items: flex-start; gap: 12px; margin-bottom: 10px; }
		.badge-cat {
			display: inline-block; font-size: 12px; font-weight: 600; color: var(--red);
			background: var(--red-light); border: 1px solid #fecaca; padding: 2px 8px; border-radius: 4px; margin-bottom: 6px; text-decoration: none;
		}
		.badge-status {
			font-size: 13px; font-weight: 600; padding: 4px 10px; border-radius: 4px;
			background: #ecfdf5; color: #065f46; border: 1px solid #a7f3d0; white-space: nowrap;
		}
		.badge-status.closed { background: #f3f4f6; color: #4b5563; border-color: #d1d5db; }
		.lot-title { font-size: 18px; font-weight: 700; margin: 0; color: var(--text); text-decoration: none; }
		.lot-title:hover { color: var(--red); }
		.lot-desc { font-size: 14px; color: var(--muted); margin: 10px 0; line-height: 1.5; }
		.specs {
			display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 8px 16px;
			background: #f9fafb; border: 1px solid #e5e7eb; padding: 12px 14px; border-radius: 4px; margin: 12px 0; font-size: 14px;
		}
		.spec-label { color: var(--muted); font-size: 12px; }
		.spec-val { font-weight: 600; }
		.price-bar {
			display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap;
			gap: 12px; padding-top: 12px; border-top: 1px solid var(--border);
		}
		.price-num { font-size: 20px; font-weight: 800; color: var(--red); }
		.bid-controls { display: flex; gap: 8px; }
		
		.bid-item { padding: 10px 0; border-bottom: 1px solid #f0f0f0; font-size: 14px; }
		.bid-item:last-child { border-bottom: none; }
		.bid-top { display: flex; justify-content: space-between; font-weight: 600; }
		.bid-price { color: var(--red); }
		.bid-meta { font-size: 13px; color: var(--muted); margin-top: 2px; }

		#detailView { display: none; }
		.detail-header { display: flex; align-items: center; gap: 12px; margin-bottom: 20px; }
		.detail-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 24px; }
		@media (max-width: 900px) { .detail-grid { grid-template-columns: 1fr; } }
		.detail-img { width: 100%; border-radius: 6px; object-fit: cover; max-height: 400px; background: #f3f4f6; }
		
		.toggle-icon { transition: transform 0.2s ease; display: inline-block; }
		.toggle-icon.collapsed { transform: rotate(-90deg); }
	</style>
</head>
<body>
	<header>
		<div class="container">
			<div class="brand">
				<div class="emblem">РФ</div>
				<div>
					<div class="brand-title">ГИС ТОРГИ</div>
					<div class="brand-sub">Официальный портал для размещения информации о проведении торгов</div>
				</div>
			</div>
		</div>
	</header>

	<div class="container">
		<div id="mainView">
			<div class="tabs" id="categoryTabs">
				<div class="tab active" onclick="setFilter('Все', this)">Все категории</div>
				<div class="tab" onclick="setFilter('Транспорт и техника', this)">Транспорт и техника</div>
				<div class="tab" onclick="setFilter('Недвижимость', this)">Недвижимость</div>
				<div class="tab" onclick="setFilter('Земельные участки', this)">Земельные участки</div>
				<div class="tab" onclick="setFilter('Имущество и оборудование', this)">Имущество и оборудование</div>
			</div>

			<div class="grid">
				<div class="left-col">
					<div class="card">
						<div class="card-title" style="cursor: pointer; user-select: none;" onclick="toggleCreateForm()">
							<span>Размещение нового извещения о торгах</span>
							<span id="createFormIcon" class="toggle-icon">▼</span>
						</div>
						<div id="createFormContent">
							<div class="form-grid">
								<div class="field">
									<label>Категория торгов</label>
									<select id="catSelect" onchange="renderCategoryFields()">
										<option>Транспорт и техника</option>
										<option>Недвижимость</option>
										<option>Земельные участки</option>
										<option>Имущество и оборудование</option>
									</select>
								</div>
								<div class="field">
									<label>Начальная цена (₽)</label>
									<input type="number" id="price" placeholder="1000000">
								</div>
								<div class="field full">
									<label>Наименование лота</label>
									<input type="text" id="title" placeholder="Например, Легковой автомобиль BMW...">
								</div>
								<div class="field full">
									<label>Описание лота</label>
									<textarea id="description" placeholder="Подробное описание состояния, особенностей и т.д."></textarea>
								</div>
								<div class="field full">
									<label>Фотография лота (необязательно)</label>
									<input type="file" id="lotImage" accept="image/*">
								</div>
								<div class="field full" id="dynamicFields"></div>
								<div class="field full">
									<button type="button" class="btn-outline btn-sm" onclick="addCustomField()" style="width: fit-content; margin-top: 8px;">+ Добавить свою характеристику</button>
								</div>
								<div class="field">
									<label>Длительность торгов (сек.)</label>
									<input type="number" id="sec" value="120" min="10">
								</div>
								<div class="field" style="justify-content: flex-end;">
									<button class="btn-red" onclick="createLot()">Опубликовать извещение</button>
								</div>
							</div>
						</div>
					</div>
					<div id="lots"></div>
				</div>

				<div class="right-col">
					<div class="card">
						<div class="card-title">Реестр ценовых предложений (Bids)</div>
						<div id="bids">
							<div style="color: var(--muted); text-align: center; padding: 20px;">
								Предложения ещё не поступали
							</div>
						</div>
					</div>
				</div>
			</div>
		</div>

		<div id="detailView">
			<div class="detail-header">
				<button class="btn-outline" onclick="window.location.hash=''">← Вернуться к списку</button>
				<span id="detailCategory" class="badge-cat"></span>
				<span id="detailStatus" class="badge-status"></span>
			</div>
			<div class="detail-grid">
				<div>
					<div id="detailImageContainer" style="display: none; margin-bottom: 16px;">
						<img id="detailImage" class="detail-img" src="" alt="Фото лота">
					</div>
					<div class="card">
						<div class="card-title">Характеристики</div>
						<div id="detailSpecs" class="specs"></div>
					</div>
				</div>
				<div>
					<div class="card">
						<h2 id="detailTitle" style="margin-top:0; font-size: 22px;"></h2>
						<p id="detailDesc" style="color: var(--muted); line-height: 1.6;"></p>
						<div style="margin-top: 20px; padding-top: 20px; border-top: 1px solid var(--border);">
							<div class="spec-label">Текущая цена (Лидер: <span id="detailLeader" style="font-weight:600; color:var(--text);">—</span>)</div>
							<div class="price-num" id="detailPrice" style="font-size: 28px; margin: 8px 0;"></div>
							<div id="detailTime" class="badge-status" style="display:inline-block; margin-bottom: 16px;"></div>
							
							<div class="bid-controls" style="margin-top: 12px;">
								<input type="text" id="detailUser" placeholder="Ваше имя" style="width: 160px;">
								<input type="number" id="detailAmount" placeholder="Ваша ставка" style="width: 140px;">
								<button class="btn-red" id="detailBidBtn" onclick="sendBidFromDetail()">Подать ставку</button>
							</div>
						</div>
					</div>
					<div class="card">
						<div class="card-title">История ставок</div>
						<div id="detailBids"></div>
					</div>
				</div>
			</div>
		</div>
	</div>

	<script>
		const categorySchemas = {
			"Транспорт и техника": ["Марка", "Модель", "Год выпуска", "Пробег (км)", "VIN", "Тип двигателя"],
			"Недвижимость": ["Тип объекта", "Площадь (м²)", "Этаж", "Регион / Адрес", "Кадастровый номер"],
			"Земельные участки": ["Категория земель", "Вид разрешенного использования", "Площадь (соток)", "Кадастровый номер", "Регион"],
			"Имущество и оборудование": ["Наименование", "Состояние (новое/б.у.)", "Комплектность", "Инвентарный номер", "Местонахождение"]
		};
		let currentFilter = "Все";
		let drawnLots = 0;
		let currentDetailLotId = null;
		let isFormCollapsed = false;

		function toggleCreateForm() {
			const content = document.getElementById('createFormContent');
			const icon = document.getElementById('createFormIcon');
			isFormCollapsed = !isFormCollapsed;
			if (isFormCollapsed) {
				content.style.display = 'none';
				icon.classList.add('collapsed');
			} else {
				content.style.display = 'block';
				icon.classList.remove('collapsed');
			}
		}

		function renderCategoryFields() {
			const cat = document.getElementById('catSelect').value;
			const fields = categorySchemas[cat] || [];
			const box = document.getElementById('dynamicFields');
			const customFields = box.querySelectorAll('.custom-field-row');
			box.innerHTML = ''; 
			customFields.forEach(cf => box.appendChild(cf));

			fields.forEach(name => {
				const div = document.createElement('div');
				div.className = 'field';
				div.innerHTML = '<label>' + name + '</label><input type="text" class="detail-input" data-key="' + name + '" placeholder="Введите ' + name.toLowerCase() + '">';
				box.appendChild(div);
			});
		}

		function addCustomField() {
			const box = document.getElementById('dynamicFields');
			const div = document.createElement('div');
			div.className = 'field custom-field-row';
			div.style.display = 'grid';
			div.style.gridTemplateColumns = '1fr 2fr auto';
			div.style.gap = '8px';
			div.style.alignItems = 'end';
			div.innerHTML = '<div><label>Название</label><input type="text" class="detail-input-key" placeholder="Напр. Цвет"></div>' +
				'<div><label>Значение</label><input type="text" class="detail-input-val" placeholder="Напр. Красный"></div>' +
				'<button type="button" class="btn-outline btn-sm" onclick="this.parentElement.remove()" style="height:38px; margin-bottom:0;">&times;</button>';
			box.appendChild(div);
		}

		function setFilter(cat, btn) {
			currentFilter = cat;
			document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
			btn.classList.add('active');
			applyFilter();
		}

		function applyFilter() {
			document.querySelectorAll('.lot').forEach(el => {
				const lotCat = el.getAttribute('data-cat');
				el.style.display = (currentFilter === 'Все' || lotCat === currentFilter) ? 'block' : 'none';
			});
		}

		async function readFileAsBase64(file) {
			return new Promise((resolve, reject) => {
				const reader = new FileReader();
				reader.onload = () => resolve(reader.result);
				reader.onerror = reject;
				reader.readAsDataURL(file);
			});
		}

		async function createLot() {
			const category = document.getElementById('catSelect').value;
			const title = document.getElementById('title').value.trim();
			const description = document.getElementById('description').value.trim();
			const price = parseInt(document.getElementById('price').value);
			const sec = parseInt(document.getElementById('sec').value) || 120;
			const fileInput = document.getElementById('lotImage');
			
			let imageUrl = '';
			if (fileInput.files.length > 0) {
				try {
					imageUrl = await readFileAsBase64(fileInput.files[0]);
				} catch(e) {
					console.error("Ошибка чтения файла", e);
				}
			}

			const details = {};
			document.querySelectorAll('.detail-input').forEach(inp => {
				const val = inp.value.trim();
				if (val) details[inp.getAttribute('data-key')] = val;
			});
			
			const customKeys = document.querySelectorAll('.detail-input-key');
			const customVals = document.querySelectorAll('.detail-input-val');
			customKeys.forEach((inp, idx) => {
				const key = inp.value.trim();
				const val = customVals[idx] ? customVals[idx].value.trim() : '';
				if (key && val) {
					details[key] = val;
				}
			});
			
			const res = await fetch('/create', {
				method: 'POST',
				headers: { 'Content-Type': 'application/json' },
				body: JSON.stringify({ category, title, description, image_url: imageUrl, details, price, sec })
			});
			
			if (res.ok) {
				document.getElementById('title').value = '';
				document.getElementById('description').value = '';
				document.getElementById('price').value = '';
				document.getElementById('lotImage').value = '';
				document.querySelectorAll('.detail-input, .detail-input-key, .detail-input-val').forEach(inp => inp.value = '');
				document.querySelectorAll('.custom-field-row').forEach(el => el.remove());
				update();
			} else {
				alert(await res.text());
			}
		}

		function checkRoute() {
			const hash = window.location.hash;
			const mainView = document.getElementById('mainView');
			const detailView = document.getElementById('detailView');
			
			if (hash.startsWith('#lot-')) {
				currentDetailLotId = parseInt(hash.split('-')[1]);
				mainView.style.display = 'none';
				detailView.style.display = 'block';
				renderLotDetail(currentDetailLotId);
			} else {
				currentDetailLotId = null;
				mainView.style.display = 'block';
				detailView.style.display = 'none';
			}
		}

		function renderLotDetail(id) {
			update(); 
		}

		async function update() {
			const res = await fetch('/state');
			const data = await res.json();
			const lotsBox = document.getElementById('lots');
			
			for (let i = drawnLots; i < data.lots.length; i++) {
				const lot = data.lots[i];
				const div = document.createElement('div');
				div.id = 'lot-' + lot.id;
				div.className = 'lot';
				div.setAttribute('data-cat', lot.category);
				
				let imgHtml = '';
				if (lot.image_url && lot.image_url.trim() !== '') {
					imgHtml = '<img src="' + lot.image_url + '" class="lot-img" alt="Фото">';
				}
				
				let specsHtml = '';
				if (lot.details && typeof lot.details === 'object' && Object.keys(lot.details).length > 0) {
					specsHtml = '<div class="specs">' +
						Object.entries(lot.details).map(([k, v]) => 
							'<div><div class="spec-label">' + k + '</div><div class="spec-val">' + (v || '—') + '</div></div>'
						).join('') +
						'</div>';
				}
				
				let descHtml = lot.description ? '<p class="lot-desc">' + lot.description + '</p>' : '';
				
				div.innerHTML = 
					imgHtml +
					'<div class="lot-body">' +
						'<div class="lot-header">' +
							'<div>' +
								'<a href="#lot-' + lot.id + '" class="badge-cat">' + lot.category + '</a><br>' +
								'<a href="#lot-' + lot.id + '" class="lot-title">Извещение №' + lot.id + ' · ' + lot.title + '</a>' +
							'</div>' +
							'<span id="time-' + lot.id + '" class="badge-status">Приём заявок</span>' +
						'</div>' +
						descHtml +
						specsHtml +
						'<div class="price-bar">' +
							'<div>' +
								'<div class="spec-label">Текущая цена (Лидер: <span id="leader-' + lot.id + '">' + lot.leader + '</span>)</div>' +
								'<div class="price-num" id="price-' + lot.id + '">' + lot.price.toLocaleString('ru-RU') + ' ₽</div>' +
							'</div>' +
							'<div class="bid-controls">' +
								'<input type="text" id="user-' + lot.id + '" placeholder="Ваше имя" style="width: 140px;">' +
								'<input type="number" id="amount-' + lot.id + '" placeholder="> ' + lot.price + '" style="width: 120px;">' +
								'<button class="btn-red" id="btn-' + lot.id + '" onclick="sendBid(' + lot.id + ')">Подать ставку</button>' +
							'</div>' +
						'</div>' +
					'</div>';
				lotsBox.prepend(div);
				drawnLots++;
			}
			
			applyFilter();
			
			for (const lot of data.lots) {
				const secLeft = Math.max(0, Math.floor((new Date(lot.end_time) - new Date()) / 1000));
				const timeEl = document.getElementById('time-' + lot.id);
				if (timeEl) {
					timeEl.textContent = lot.is_finished ? 'Торги завершены' : 'Приём заявок: ' + secLeft + ' сек.';
					if (lot.is_finished) timeEl.classList.add('closed');
				}
				const priceEl = document.getElementById('price-' + lot.id);
				if (priceEl) priceEl.textContent = lot.price.toLocaleString('ru-RU') + ' ₽';
				const leaderEl = document.getElementById('leader-' + lot.id);
				if (leaderEl) leaderEl.textContent = lot.leader;
				const amountEl = document.getElementById('amount-' + lot.id);
				if (amountEl) amountEl.placeholder = '> ' + lot.price;
				
				if (lot.is_finished) {
					const lotEl = document.getElementById('lot-' + lot.id);
					if (lotEl) lotEl.classList.add('done');
					const userEl = document.getElementById('user-' + lot.id);
					if (userEl) userEl.disabled = true;
					if (amountEl) amountEl.disabled = true;
					const btnEl = document.getElementById('btn-' + lot.id);
					if (btnEl) btnEl.disabled = true;
				}

				if (currentDetailLotId === lot.id) {
					document.getElementById('detailCategory').textContent = lot.category;
					document.getElementById('detailTitle').textContent = lot.title;
					document.getElementById('detailDesc').textContent = lot.description || 'Описание отсутствует';
					document.getElementById('detailPrice').textContent = lot.price.toLocaleString('ru-RU') + ' ₽';
					document.getElementById('detailLeader').textContent = lot.leader;
					
					const detailTime = document.getElementById('detailTime');
					detailTime.textContent = lot.is_finished ? 'Торги завершены' : 'До окончания: ' + secLeft + ' сек.';
					if (lot.is_finished) detailTime.classList.add('closed');

					const imgContainer = document.getElementById('detailImageContainer');
					const imgEl = document.getElementById('detailImage');
					if (lot.image_url && lot.image_url.trim() !== '') {
						imgEl.src = lot.image_url;
						imgContainer.style.display = 'block';
					} else {
						imgContainer.style.display = 'none';
					}

					const specsContainer = document.getElementById('detailSpecs');
					if (lot.details && typeof lot.details === 'object' && Object.keys(lot.details).length > 0) {
						specsContainer.innerHTML = Object.entries(lot.details).map(([k, v]) => 
							'<div><div class="spec-label">' + k + '</div><div class="spec-val">' + (v || '—') + '</div></div>'
						).join('');
					} else {
						specsContainer.innerHTML = '<div style="color:var(--muted); grid-column: 1/-1; text-align:center;">Дополнительные характеристики не указаны</div>';
					}

					const detailAmount = document.getElementById('detailAmount');
					if (detailAmount) detailAmount.placeholder = '> ' + lot.price;
					
					if (lot.is_finished) {
						document.getElementById('detailUser').disabled = true;
						if (detailAmount) detailAmount.disabled = true;
						document.getElementById('detailBidBtn').disabled = true;
					}

					const lotBids = data.bids.filter(b => b.lot_id === lot.id).reverse();
					if (lotBids.length > 0) {
						document.getElementById('detailBids').innerHTML = lotBids.map(b => 
							'<div class="bid-item">' +
								'<div class="bid-top"><span>' + b.user + '</span><span class="bid-price">' + b.amount.toLocaleString('ru-RU') + ' ₽</span></div>' +
								'<div class="bid-meta">' + b.time + '</div>' +
							'</div>'
						).join('');
					} else {
						document.getElementById('detailBids').innerHTML = '<div style="color:var(--muted); text-align:center; padding:10px;">Ставок пока нет</div>';
					}
				}
			}
			
			if (data.bids.length > 0) {
				const reversed = [...data.bids].reverse();
				document.getElementById('bids').innerHTML = reversed.map(b => 
					'<div class="bid-item">' +
						'<div class="bid-top">' +
							'<span>' + b.user + '</span>' +
							'<span class="bid-price">' + b.amount.toLocaleString('ru-RU') + ' ₽</span>' +
						'</div>' +
						'<div class="bid-meta">' + b.time + ' · Извещение №' + b.lot_id + ' (' + b.lot_title + ')</div>' +
					'</div>'
				).join('');
			}
		}

		async function sendBid(id) {
			const user = encodeURIComponent(document.getElementById('user-' + id).value);
			const amount = document.getElementById('amount-' + id).value;
			const res = await fetch('/bid?id=' + id + '&user=' + user + '&amount=' + amount);
			if (res.ok) {
				document.getElementById('amount-' + id).value = '';
				update();
			} else {
				alert(await res.text());
			}
		}

		async function sendBidFromDetail() {
			if (!currentDetailLotId) return;
			const user = encodeURIComponent(document.getElementById('detailUser').value);
			const amount = document.getElementById('detailAmount').value;
			const res = await fetch('/bid?id=' + currentDetailLotId + '&user=' + user + '&amount=' + amount);
			if (res.ok) {
				document.getElementById('detailAmount').value = '';
				update();
			} else {
				alert(await res.text());
			}
		}

		window.addEventListener('hashchange', checkRoute);
		renderCategoryFields();
		setInterval(update, 1000);
		checkRoute();
		update();
	</script>
</body>
</html>`