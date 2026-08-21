# Advert Query Service (Сервис поиска объявлений)

Микросервис поиска объявлений (query-часть CQRS) для интернет-сервиса по размещению объявлений (финальный проект). Выполняет полнотекстовый поиск и выборку объявлений из OpenSearch. Написан на Go.

- **GitHub:** https://github.com/n-mark/advert-query-go
- **DockerHub:** [`mblkuta/advert-query`](https://hub.docker.com/r/mblkuta/advert-query)

## Возможности

- Полнотекстовый поиск объявлений (`/api/v1/search`)
- Чтение из OpenSearch (индекс `adverts`)
- Метрики Prometheus

## Технологии

- Go, OpenSearch
- Docker / docker-compose

## Структура проекта

```text
cmd/           # точка входа
server/        # HTTP-сервер
internal/      # бизнес-логика, обращения к OpenSearch
```

## Переменные окружения

| Переменная | Описание | Пример |
|---|---|---|
| `PORT` | Порт HTTP-сервера | `8080` |
| `OPENSEARCH_ADDRESS` | Адрес OpenSearch | `http://opensearch:9200` |
| `OPENSEARCH_INDEX` | Индекс OpenSearch | `adverts` |

## Запуск

### Docker Compose

```bash
docker compose up -d
```

### Локально

```bash
go run ./cmd/...
```

## Эндпоинты

- `GET /api/v1/search` — поиск объявлений
- `GET /metrics` — метрики Prometheus

## Связанные репозитории

Инфраструктура всего проекта (k8s, Helm, docker-compose всего стека): https://github.com/n-mark/final-project