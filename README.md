# Bookstore REST API

REST API для управления книгами, авторами и категориями с использованием in-memory storage.

## Запуск

```bash
go run main.go
```

Сервер запустится на `http://localhost:8080`

## API Endpoints

### Books

#### GET /books
Получить список всех книг (с пагинацией и фильтрацией)

**Query параметры:**
- `page` - номер страницы (default: 1)
- `limit` - количество элементов на странице (default: 10)
- `category` - фильтр по ID категории

**Примеры:**
```bash
curl http://localhost:8080/books
curl http://localhost:8080/books?page=2&limit=5
curl http://localhost:8080/books?category=1
```

#### POST /books
Создать новую книгу

**Body:**
```json
{
  "title": "Go Programming",
  "author_id": 1,
  "category_id": 1,
  "price": 29.99
}
```

**Пример:**
```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title":"Go Programming","author_id":1,"category_id":1,"price":29.99}'
```

#### GET /books/:id
Получить книгу по ID

**Пример:**
```bash
curl http://localhost:8080/books/1
```

#### PUT /books/:id
Обновить книгу

**Body:**
```json
{
  "title": "Advanced Go Programming",
  "author_id": 1,
  "category_id": 1,
  "price": 39.99
}
```

**Пример:**
```bash
curl -X PUT http://localhost:8080/books/1 \
  -H "Content-Type: application/json" \
  -d '{"title":"Advanced Go Programming","author_id":1,"category_id":1,"price":39.99}'
```

#### DELETE /books/:id
Удалить книгу

**Пример:**
```bash
curl -X DELETE http://localhost:8080/books/1
```

---

### Authors

#### GET /authors
Получить список всех авторов

**Пример:**
```bash
curl http://localhost:8080/authors
```

#### POST /authors
Создать нового автора

**Body:**
```json
{
  "name": "John Doe"
}
```

**Пример:**
```bash
curl -X POST http://localhost:8080/authors \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe"}'
```

---

### Categories

#### GET /categories
Получить список всех категорий

**Пример:**
```bash
curl http://localhost:8080/categories
```

#### POST /categories
Создать новую категорию

**Body:**
```json
{
  "name": "Fiction"
}
```

**Пример:**
```bash
curl -X POST http://localhost:8080/categories \
  -H "Content-Type: application/json" \
  -d '{"name":"Fiction"}'
```

---

## Валидация

### Books
- `title` - обязательное поле
- `price` - должна быть неотрицательной

### Authors
- `name` - обязательное поле

### Categories
- `name` - обязательное поле

---

## Структура проекта

```
bookstore/
├── main.go
├── go.mod
├── README.md
├── models/
│   ├── book.go
│   ├── author.go
│   └── category.go
└── handlers/
    ├── book_handler.go
    ├── author_handler.go
    └── category_handler.go
```

---

## Примеры использования

### 1. Создать автора
```bash
curl -X POST http://localhost:8080/authors \
  -H "Content-Type: application/json" \
  -d '{"name":"Robert Martin"}'
```

### 2. Создать категорию
```bash
curl -X POST http://localhost:8080/categories \
  -H "Content-Type: application/json" \
  -d '{"name":"Programming"}'
```

### 3. Создать книгу
```bash
curl -X POST http://localhost:8080/books \
  -H "Content-Type: application/json" \
  -d '{"title":"Clean Code","author_id":1,"category_id":1,"price":45.00}'
```

### 4. Получить все книги
```bash
curl http://localhost:8080/books
```

### 5. Получить книги по категории с пагинацией
```bash
curl "http://localhost:8080/books?category=1&page=1&limit=5"
```

---

## Функции

✅ CRUD операции для книг  
✅ CRUD операции для авторов (GET, POST)  
✅ CRUD операции для категорий (GET, POST)  
✅ Пагинация  
✅ Фильтрация по категории  
✅ Валидация данных  
✅ In-memory storage с использованием slices  
✅ Thread-safe операции с использованием mutex  

---

## Технологии

- Go 1.21
- Standard library (net/http, encoding/json)
- In-memory storage (slices + maps)
- Mutex для thread-safety
