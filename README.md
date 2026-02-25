# ХозТовары — интернет-магазин хозяйственных товаров

Полный стек: **Vue 3** + **Go (NBIO)** + интеграция **СБИС (Saby)**.

---

## Быстрый старт (Docker)

```bash
# 1. Скопируйте файл переменных окружения и заполните данные СБИС
cp .env.example .env
nano .env

# 2. Запустите оба сервиса
docker-compose up --build
```

Откройте http://localhost — магазин будет доступен.

---

## Переменные окружения

| Переменная             | По умолчанию                   | Описание                              |
|------------------------|--------------------------------|---------------------------------------|
| `SABY_LOGIN`           | —                              | Логин в СБИС                          |
| `SABY_PASSWORD`        | —                              | Пароль в СБИС                         |
| `SABY_API_URL`         | `https://online.sbis.ru`       | Базовый URL СБИС API                  |
| `SERVER_PORT`          | `8080`                         | Порт Go-сервера                       |
| `CACHE_TTL_PRODUCTS`   | `300`                          | TTL кэша товаров (секунды)            |
| `CACHE_TTL_STOCK`      | `60`                           | TTL кэша остатков (секунды)           |
| `CORS_ORIGIN`          | `http://localhost:5173`        | Разрешённый CORS-источник             |

---

## Локальная разработка

### Backend

```bash
cd backend
cp .env.example .env   # заполните SABY_LOGIN и SABY_PASSWORD
go mod download
go run ./cmd/server/main.go
```

Сервер запустится на `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Vite-сервер запустится на `http://localhost:5173`.
Все запросы `/api/*` проксируются на Go-бэкенд (`localhost:8080`).

---

## API-эндпоинты (Go backend)

| Метод  | Путь                   | Описание                                      |
|--------|------------------------|-----------------------------------------------|
| GET    | `/api/products`        | Список товаров с пагинацией и фильтрами       |
| GET    | `/api/products/:id`    | Карточка товара                               |
| GET    | `/api/categories`      | Дерево категорий                              |
| POST   | `/api/orders`          | Создание заказа                               |
| POST   | `/api/webhook/saby`    | Вебхук от СБИС (инвалидирует кэш остатков)   |
| GET    | `/api/health`          | Healthcheck                                   |

### Параметры GET /api/products

| Параметр    | Тип     | Описание                         |
|-------------|---------|----------------------------------|
| `page`      | int     | Страница (по умолчанию 1)        |
| `per_page`  | int     | Размер страницы (1–100)          |
| `search`    | string  | Поиск по названию                |
| `category`  | string  | Фильтр по ID категории           |
| `in_stock`  | bool    | Только товары в наличии          |
| `min_price` | float   | Минимальная цена                 |
| `max_price` | float   | Максимальная цена                |

---

## Структура проекта

```
podval/
├── backend/
│   ├── cmd/server/main.go          # точка входа, NBIO engine
│   ├── config/config.go            # загрузка конфигурации
│   ├── internal/
│   │   ├── handlers/               # HTTP-обработчики
│   │   ├── services/
│   │   │   ├── saby_client.go      # клиент СБИС API
│   │   │   └── cache.go            # in-memory кэш (sync.Map + TTL)
│   │   ├── models/                 # структуры данных
│   │   └── middleware/             # CORS, Logger
│   └── Dockerfile
├── frontend/
│   ├── src/
│   │   ├── api/products.js         # axios-запросы
│   │   ├── stores/                 # Pinia (cart, products)
│   │   ├── components/             # Header, ProductCard, CartDrawer…
│   │   ├── pages/                  # роуты SPA
│   │   └── assets/main.css        # CSS-переменные, глобальные стили
│   ├── nginx.conf                  # nginx: SPA + proxy /api → backend
│   └── Dockerfile
├── docker-compose.yml
└── .env.example
```

---

## Интеграция с СБИС

Клиент (`saby_client.go`) реализует:

1. **Аутентификация** — `СБИС.Аутентификация` → сохранение `sid`
2. **Список номенклатуры** — `СБИС.СписокНоменклатуры` (фильтр активных, пагинация)
3. **Остатки** — `СБИС.ОстаткиНоменклатуры`
4. **Создание заказа** — `СБИС.ЗаписатьДокумент` (тип `РеализацияТоваровУслуг`)

При недоступности СБИС API бэкенд отдаёт устаревший кэш, фронтенд отображает предупреждение.

---

## Технологии

| Слой      | Технология                                   |
|-----------|----------------------------------------------|
| Frontend  | Vue 3 · Pinia · Vue Router · Vite · Axios    |
| Backend   | Go 1.21 · NBIO (`lesismal/nbio`) · godotenv  |
| Деплой    | Docker · docker-compose · nginx              |
