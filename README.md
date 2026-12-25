# gocurr — Currency Exchange API

REST API для справочника валют и обменных курсов, с расчётом конвертации
произвольных сумм между валютами. Реализовано на стандартной библиотеке Go
(`net/http`), данные хранятся в SQLite. Взят готовый веб-интерфейс https://github.com/zhukovsd/currency-exchange-frontend
## Стек

- Go 1.24, только стандартная библиотека (`net/http`, `database/sql`)
- SQLite (`github.com/mattn/go-sqlite3`, требует cgo)
- `github.com/shopspring/decimal` для точной работы с денежными величинами

## Архитектура

Слоистая структура с односторонним потоком зависимостей:

```
HTTP-запрос
    │
handlers/     — разбор запроса, сериализация JSON, HTTP-статусы, обработка ошибок
    │
service/      — бизнес-логика: валидация, правила предметной области, расчёты
    │
repository/   — SQL-запросы (prepared statements), маппинг строк в модели
    │
SQLite
```

- `handlers/` — принимает HTTP, разбирает form/query, вызывает сервис и пишет
  JSON. Ошибки сервиса превращает в нужный HTTP-код (`handlers/errors.go`),
  успешные ответы — в `handlers/sendjson.go`.
- `service/` — валидация входных данных (`validators.go`), сценарии конвертации
  (`convert.go`), вспомогательная арифметика и парсинг кодов (`math.go`).
  Возвращает типизированные ошибки из `currerrors`, а не HTTP-коды.
- `repository/` — работа с БД: SQL, маппинг строк в структуры, перехват ошибок
  SQLite (нарушение уникальности, отсутствие строк) и их преобразование в
  `currerrors`.
- `currerrors/` — типизированные ошибки (`not found`, `not valid`,
  `already exists`, `internal`). Handler по типу ошибки выбирает HTTP-код.
- `database/` — открытие соединения и создание схемы при старте.

### Схема БД

- `Currencies(Id PK AUTOINCREMENT, Code UNIQUE, FullName, Sign)`
- `ExchangeRates(Id PK AUTOINCREMENT, BaseCurrencyId FK -> Currencies.Id,
  TargetCurrencyId FK -> Currencies.Id, Rate, UNIQUE(BaseCurrencyId, TargetCurrencyId))`

Уникальность кода валюты и валютной пары обеспечена индексами; нарушение
уникальности перехватывается на слое repository и транслируется в HTTP 409.

### Конвертация

Для пары валют `A -> B` курс ищется по одному из трёх сценариев:

1. существует прямой курс `AB` — берём его;
2. существует обратный курс `BA` — считаем `1 / rate`;
3. существуют `USD -> A` и `USD -> B` — считаем кросс-курс `USD->B / USD->A`.

Сконвертированная сумма округляется до двух знаков. Расчёты идут в
`decimal.Decimal`, поэтому нет ошибок плавающей точки.

## Структура проекта

```
.
├── main.go          запуск сервера, роутинг, graceful shutdown, логирование
├── handlers/        HTTP-слой
├── service/         бизнес-логика
├── repository/      доступ к данным (SQLite)
├── currerrors/      типизированные ошибки
├── database/        инициализация БД и схема
└── web/             статический тестовый фронтенд, отдаётся по "/"
```

## Запуск локально

Требования: Go >= 1.24 и gcc/cc (нужен для cgo-драйвера SQLite).

```sh
git clone https://github.com/AntonFeoktistov/gocurr.git
cd gocurr

# сборка и запуск
CGO_ENABLED=1 go build -o gocurr .
ADDR=:8080 DB_PATH=./database/currdb.sqlite ./gocurr
```

Либо без явной сборки:

```sh
CGO_ENABLED=1 go run .
```

Сервер поднимется на `http://localhost:8080`. Таблицы создаются автоматически
при старте (`CREATE TABLE IF NOT EXISTS`). Тестовый фронтенд из `web/`
доступен по корневому пути `/`.

### Переменные окружения

| Переменная | По умолчанию                 | Назначение            |
|------------|------------------------------|-----------------------|
| `ADDR`     | `:8080`                      | адрес и порт сервера  |
| `DB_PATH`  | `./database/currdb.sqlite`   | путь к файлу SQLite   |

### Начальные данные

Каталог изначально пуст. Наполнить можно через API:

```sh
BASE=http://localhost:8080

curl -X POST $BASE/currencies -d 'code=USD&name=United States dollar&sign=$'
curl -X POST $BASE/currencies -d 'code=EUR&name=Euro&sign=€'
curl -X POST $BASE/currencies -d 'code=RUB&name=Russian Ruble&sign=₽'

# два курса от USD — нужны, в том числе, для кросс-курса через USD
curl -X POST $BASE/exchangeRates -d 'baseCurrencyCode=USD&targetCurrencyCode=RUB&rate=80'
curl -X POST $BASE/exchangeRates -d 'baseCurrencyCode=USD&targetCurrencyCode=EUR&rate=0.99'
```

## API

| Метод | Путь                                      | Назначение                         |
|-------|-------------------------------------------|------------------------------------|
| GET   | `/currencies`                             | список валют                       |
| GET   | `/currency/{code}`                        | валюта по коду                     |
| POST  | `/currencies`                             | добавить валюту                    |
| GET   | `/exchangeRates`                          | список курсов                      |
| GET   | `/exchangeRate/{codes}`                   | курс по паре, напр. `USDRUB`       |
| POST  | `/exchangeRates`                          | добавить курс                      |
| PATCH | `/exchangeRate/{codes}`                   | обновить курс                      |
| GET   | `/exchange?from=USD&to=RUB&amount=10`     | конвертация суммы                  |

POST/PATCH принимают `application/x-www-form-urlencoded`.

- `POST /currencies` — поля `name`, `code`, `sign`
- `POST /exchangeRates` — поля `baseCurrencyCode`, `targetCurrencyCode`, `rate`
- `PATCH /exchangeRate/{codes}` — поле `rate`

Ошибки возвращаются в виде `{"message": "..."}` с релевантным HTTP-кодом
(400/404/409/500).

## Проверка

```sh
CGO_ENABLED=1 go build ./...
go vet ./...

curl http://localhost:8080/currencies
curl "http://localhost:8080/exchange?from=USD&to=EUR&amount=10"
```
