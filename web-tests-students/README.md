# UI-тесты Testboard

Практика по архитектуре UI-тестов для [Testboard](https://testboard.avito.com/).

Локаторы и действия лежат в Page Object. Проверки остаются в тесте. Вход для профиля готовит фикстура `authedPage`: хелпер получает сессию через API и записывает её в `localStorage`.

Команды запускайте из этой папки. Из корня `avito_sytina` Playwright-тесты не стартуют: там нет `package.json`.

## Структура

```text
pages/                    BasePage, MainPage, LoginPopupPage, ProfilePage
tests/practice/           сценарии практики
helpers/auth.js           вход через API и запись сессии
fixtures/auth.fixture.js  фикстура authedPage
configs/environment.js    baseURL и loadCredentials()
```

## Первый запуск

Нужен [Node.js](https://nodejs.org/).

```bash
npm ci // windows: npm.cmd ci
npx playwright install chromium  // windows: npx playwright install chromium - потом y чтобы подтвердить загрузку
```

Если локального `.env` ещё нет:

```bash
Copy-Item .env.example .env
```

В `.env` укажите email и пароль тестового аккаунта:

```text
BASE_URL=https://testboard.avito.com
E2E_USER_EMAIL=your_login
E2E_USER_PASSWORD=your_password
```

В git попадает только `.env.example`.

## Запуск

```bash
# оба обязательных сценария
npm test -- tests/practice

# только пустая форма
npm test -- tests/practice -g "пустая форма"

# только вход через API и проверка профиля
npm test -- tests/practice -g "Вход через API"

# весь набор три раза подряд
npm test -- tests/practice --repeat-each=3

# HTML-отчёт последнего прогона
npm run report
```

Гостевой тест «пустая форма» использует `page`. Тест «Вход через API» использует `authedPage` и сверяет email из `.env`.
