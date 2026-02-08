# CommentTree

REST API для древовидных комментариев на Go (Gin) с PostgreSQL.

## Особенности

- **Closure Table** для хранения иерархии комментариев
- Полнотекстовый поиск (русский/английский)
- Пагинация и сортировка
- Docker-ready

## Запуск

```bash
docker compose -f docker/docker-compose.yml up --build
```

API доступен на `http://localhost:8089`

## API

| Метод | Endpoint | Описание |
|-------|----------|----------|
| POST | `/comments` | Создать комментарий |
| GET | `/comments?parent=ID&page=1&limit=10&sort=asc` | Получить дерево комментариев |
| DELETE | `/comments/:id?user_id=ID` | Удалить комментарий с потомками |
| GET | `/comments/search?query=текст` | Поиск по содержимому |

### Примеры

**Создание комментария:**
```json
POST /comments
{
  "user_id": 1,
  "parent_id": null,
  "content": "Привет!"
}
```

**Ответ на комментарий:**
```json
POST /comments
{
  "user_id": 2,
  "parent_id": 1,
  "content": "Привет в ответ!"
}
```

## Структура БД

- `users` — пользователи
- `comments` — комментарии
- `comment_paths` — Closure Table (ancestor_id, descendant_id, depth)
