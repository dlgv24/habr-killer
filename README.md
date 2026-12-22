# habr-killer

[Как работают авторизация и определение автора · блок-схемы](docs/auth.md)

## Локальный запуск

Для новой базы с настройками из примеров выполните из корня проекта команды ниже.
Если у вас уже есть `.env`, сохраните его и добавьте недостающие переменные из `.env.example`.
Для существующей базы примените только недостающие миграции по порядку.

```sh
if [ ! -e .env ]; then
  sed "s/^AUTH_JWT_SECRET=.*/AUTH_JWT_SECRET=$(openssl rand -hex 32)/" .env.example > .env
fi
docker compose --env-file .env.docker.example up -d --wait postgres
for file in migrations/auth/*.up.sql migrations/article/*.up.sql; do
  docker compose --env-file .env.docker.example exec -T postgres \
    psql -v ON_ERROR_STOP=1 -U user -d user < "$file" || break
done
make run-auth
```

Во втором терминале запустите `make run-article`. По умолчанию auth слушает порт 8080,
article — 8081. Если auth уже настроен, добавьте в `.env` переменные `ARTICLE_PORT`,
`ARTICLE_DATABASE_URL`, `AUTH_SERVICE_URL` из [.env.example](.env.example) и примените
только [миграцию статей](migrations/article/000001_create_articles.up.sql) к базе статей.
`AUTH_SERVICE_URL` указывает на корневой адрес auth без `/auth/verify`.

## Сервис авторизации

Задайте `AUTH_DATABASE_URL` и случайный
`AUTH_JWT_SECRET` (минимум 32 байта). Ключ нужен только сервису auth.
Для внешнего доступа используйте HTTPS и ограничьте частоту запросов на вход и регистрацию.

### HTTP API

Все запросы используют POST. Тело запроса передавайте в JSON.

| Путь | Вход | Успех |
| --- | --- | --- |
| `/auth/register` | `email`, `password` | 201, `{"user_id":1}` |
| `/auth/login` | `email`, `password` | 200, пара токенов |
| `/auth/verify` | Заголовок `Authorization: Bearer <access_token>`, без тела | 200, `{"user_id":1}` |
| `/auth/refresh` | `refresh_token` | 200, новая пара токенов |
| `/auth/logout` | Текущий `refresh_token` | 204, без тела |

Email приводится к нижнему регистру. Пароль должен содержать минимум 8 символов и занимать до 1024 байт.
Сервис возвращает 400 при неверном формате, 409 при повторной регистрации и 401 при неверных учётных данных или недействительном токене.

Пример ответа на вход и обновление токенов

```json
{"access_token":"...","refresh_token":"...","token_type":"Bearer","expires_in":900}
```

Другие сервисы пересылают заголовок Authorization в `/auth/verify` и используют
`user_id` только при ответе 200. Auth проверяет подпись JWT, издателя, аудиторию,
время действия и наличие активной сессии в PostgreSQL. При недоступности auth
защищённый запрос нельзя выполнять.

JWT действует до 15 минут, сессия — 30 дней с момента входа. Refresh-токен одноразовый.
При обновлении сохраните оба новых токена. Предыдущий JWT действует до истечения срока
или завершения сессии. Выход завершает только сессию текущего refresh-токена.
Повторный выход возвращает 204. Пароли хранятся в виде хешей Argon2id,
refresh-токены — в виде хешей SHA-256. Просроченные сессии можно периодически удалять
запросом `DELETE FROM auth_sessions WHERE expires_at <= now()`.

### Пример запросов

Для извлечения токенов используется jq.

```sh
base=http://localhost:8080/auth
credentials='{"email":"demo@example.org","password":"example password"}'
curl -sS --json "$credentials" "$base/register"
pair=$(curl -fsS --json "$credentials" "$base/login")
curl -sS -X POST -H "Authorization: Bearer $(echo "$pair" | jq -r .access_token)" "$base/verify"
pair=$(curl -fsS --json "$(echo "$pair" | jq '{refresh_token}')" "$base/refresh")
curl -i --json "$(echo "$pair" | jq '{refresh_token}')" "$base/logout"
```

## Сервис статей

| Метод и путь | Доступ | Результат |
| --- | --- | --- |
| `POST /articles` | Bearer | 201, опубликованная статья и заголовок Location |
| `GET /articles?limit=20&before=101` | Публичный | 200, массив статей без поля content |
| `GET /articles/{id}` | Публичный | 200, статья целиком |
| `PUT /articles/{id}` | Только автор | 200, статья с новым заголовком и текстом |
| `DELETE /articles/{id}` | Только автор | 204, статья удалена |

POST и PUT принимают только `title` и `content`. Оба поля обязательны и должны содержать
текст. Заголовок ограничен 255 символами, всё тело JSON — 1 МиБ. Сервис публикует статью
сразу и берёт `author_id` из ответа auth. Пример для пользователя из предыдущего раздела

```sh
api=http://localhost:8081/articles
token=$(curl -fsS --json "$credentials" "$base/login" | jq -r .access_token)
article=$(curl -fsS -H "Authorization: Bearer $token" \
  --json '{"title":"Моя первая статья","content":"Привет, мир!"}' "$api")
id=$(echo "$article" | jq -r .id)
curl -fsS "$api/$id"
curl -fsS "$api?limit=10"
curl -fsS -X PUT -H "Authorization: Bearer $token" \
  --json '{"title":"Моя первая статья","content":"Обновлённый текст"}' "$api/$id"
```

Список отсортирован по убыванию ID. По умолчанию возвращается до 20 статей,
`limit` принимает значения от 1 до 100. Для следующей страницы передайте в `before`
ID последней статьи текущей страницы.

Ошибки API

- `400` — некорректные данные, включая переданный в JSON `author_id`.
- `401` — отсутствует или отклонён токен.
- `404` — статья отсутствует или пользователь пытается изменить либо удалить чужую статью.
- `413` — превышен размер тела запроса.
- `503` — сервис не смог получить подтверждение от auth. Публичное чтение доступно.

## Проверка

`make test` запускает тесты с детектором гонок. Для интеграционного теста задайте
`AUTH_TEST_DATABASE_URL` с адресом отдельной тестовой базы после миграций.
Тест создаёт пользователя и проверяет в том числе два конкурентных обновления одной сессии.

Для проверки обоих сервисов вместе задайте также `ARTICLE_TEST_DATABASE_URL`
с адресом тестовой БД статей после миграции. Тест `TestArticlesWithAuth` поднимает
HTTP-сервер auth, создаёт двух пользователей и проверяет операции со статьями,
отзыв сессии и недоступность auth.
