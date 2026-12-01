# API-тесты для проекта https://testboard.avito.com/

## Полезные ссылки

1. [Swagger-спецификация](https://testboard.avito.com/swagger/index.html)
2. [Техническое задание](https://docs.google.com/document/d/1IZ9SxEcePoQT6lyEmukycp1qNok4HZtok73UQnPwKSA/edit?usp=sharing)
3. [Библиотека для написания API-тестов](https://github.com/steinfletcher/apitest)
4. [Мощная библиотека анализа JSON для Go](https://github.com/tidwall/gjson)

## Запуск тестов

1. Установите любое IDE для разработки: [Jetbrains GoLand](https://www.jetbrains.com/ru-ru/go/) (Платное или по студенческой лицензии), [VS Code](https://code.visualstudio.com/) (бесплатное).
2. Установите [Git](https://git-scm.com/install/) на компьютер
3. [Установите](https://go.dev/doc/install) Go версии 1.25.1
4. [Настройте](https://docs.github.com/ru/authentication/connecting-to-github-with-ssh) доступ к своему Github-аккаунту
   по SSH-ключу.
5. Склонируйте себе репозиторий: `git clone <путь к вашему репозиторию>`
6. Подтяните необходимые зависимости через команду в корне проекта:

```bash
   go mod tidy
```

7. В файле `.env.override` (создайте его в корне, если нет) выставьте правильные значения для переменных окружения:

```
TEST_LOGIN=your_login
TEST_PASSWORD=your_password
```

8. Для запуска всех тестов достаточно выполнить команду в корне проекта:

```bash
  go test -v ./...
```

9. Отдельный пакет с тестами можно запустить командой:

```bash
  go test -v ./tests/scenarios/myAdvertisement/
```

## Логирование

Для включения логирования request/response в консоль: выставьте переменную окружения `DEBUG=true` в
`.env.override`

## Запуск линтера

1. Установить приложение [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/)
2. Запуск линтера (из корня репозитория):

```bash
  golangci-lint run
```

## Структура тестов

- `tests/scenarios/myAdvertisement/` — получение своих объявлений
- `tests/scenarios/advertisementSearch/` — поиск объявлений по названию
- `tests/scenarios/advertisementCreate/` — создание объявления (позитив + негатив)
- `tests/scenarios/favorites/` — работа с избранным (позитив + негатив)

Для каждого теста перед запуском и после есть ожидание перед следующей проверкой, чтобы сервер не отдал 503 ошибку и не отбросил запрос

## Запуск конкретных наборов тестов

```bash
# Все тесты
go test -v ./...

# Только создание объявлений
go test -v ./tests/scenarios/advertisementCreate/

# Только избранное
go test -v ./tests/scenarios/favorites/

# Только поиск
go test -v ./tests/scenarios/advertisementSearch/
```


### Тестовые данные

Для создания объявлений нужна картинка:

```text
  testdata/photo1.jpg
```

для прогона тестов без кэширования можно прогонять следующим образом:

```text
  go test -v {path} -count=1
```

## UI-тесты
UI-тесты лежат в web-tests-students и запускаются отдельно от Go. Нужен Node.js. Все команды ниже выполняйте из этой папки, не из корня репозитория.

### Первый запуск:
``` bash
cd web-tests-students
npm ci
npx playwright install chromium
```

Если локального .env ещё нет, скопируйте образец и впишите email и пароль учебного аккаунта:

``` bash
Copy-Item .env.example .env
```
``` text
BASE_URL=https://testboard.avito.com
E2E_USER_EMAIL=your_login
E2E_USER_PASSWORD=your_password
```
Файл .env в git не попадает. В репозитории остаётся только .env.example.
Запуск:
### оба обязательных сценария
``` bash
npm test -- tests/practice
```

### только пустая форма
``` bash
npm test -- tests/practice -g "пустая форма"
```

### только вход через API и проверка профиля
``` bash
npm test -- tests/practice -g "Вход через API"
```

### весь набор три раза подряд
``` bash
npm test -- tests/practice --repeat-each=3
```

### HTML-отчёт последнего прогона
``` bash
npm run report
```