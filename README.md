Практическое занятие №6



Тема: использование ORM GORM. Модели, миграции и связи между таблицами.

Выполнил: Нерсисян Арам Овикович.

Группа: ЭФМО-01-26.

Вуз: РТУ МИРЭА.

Дата выполнения: 01.12.2026.



Описание



REST API заметок на Go с PostgreSQL, GORM и chi.

GORM сопоставляет структуры Go с таблицами и формирует SQL-запросы.

AutoMigrate создаёт таблицы, индексы и внешние ключи.

Preload загружает автора и теги вместе с заметкой.



Проверенное окружение



Go 1.27.2, PostgreSQL 15.19, Windows PowerShell.

GORM v1.31.2, драйвер PostgreSQL v1.6.3, chi v5.5.0.



Структура проекта



cmd/server/main.go — запуск сервера и AutoMigrate.

internal/db/postgres.go — подключение и пул соединений.

internal/models/models.go — модели User, Note и Tag.

internal/httpapi/router.go — маршруты chi.

internal/httpapi/handlers.go — пользователи, чтение заметок и JSON-ответы.

internal/httpapi/notes.go — создание заметки с тегами.

go.mod и go.sum — зависимости проекта.



Подготовка PostgreSQL



Подключитесь через psql под пользователем postgres.

Если базы pz6\_gorm ещё нет, выполните:



CREATE DATABASE pz6\_gorm;



Таблицы создаются при запуске программы через AutoMigrate:

users, notes, tags и note\_tags.



Настройка подключения



Откройте PowerShell в корневой папке проекта.

Выполните:



$pgCredential = Get-Credential -UserName postgres -Message "Введите пароль PostgreSQL"



Введите пароль в появившемся окне.

Затем выполните следующую команду одной строкой:



$env:DB\_DSN = "postgres://postgres:$(\[Uri]::EscapeDataString($pgCredential.GetNetworkCredential().Password))@localhost:5432/pz6\_gorm?sslmode=disable"



После этого:



Remove-Variable pgCredential



DB\_DSN действует в текущем PowerShell.

Пароль не хранится в исходном коде.



Запуск



В том же PowerShell выполните:



go mod download

go run ./cmd/server



Сервер доступен на http://localhost:8080.

Для остановки нажмите Ctrl+C в окне сервера.



Проверка API



Запросы выполняются в другом окне PowerShell.

Пример рассчитан на новую базу и ID пользователя 1.

Если база уже содержит данные, используйте фактические ID из ответов.



Проверка сервера:



curl.exe -i http://localhost:8080/health



Создание пользователя:



'{"name":"Alice","email":"alice@example.com"}' | curl.exe -i -X POST http://localhost:8080/users -H "Content-Type: application/json" --data-binary "@-"



Создание заметки:



'{"title":"First note","content":"Learning GORM","userId":1,"tags":\["go","gorm"]}' | curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@-"



Получение заметки с автором и тегами:



curl.exe -i http://localhost:8080/notes/1



Для проверки общего тега создайте вторую заметку:



'{"title":"Second note","content":"Shared tag example","userId":1,"tags":\["go","postgres"]}' | curl.exe -i -X POST http://localhost:8080/notes -H "Content-Type: application/json" --data-binary "@-"



Связи



1:N — User.Notes и Note.UserID: один автор имеет много заметок.

M:N — Note.Tags и Tag.Notes: заметки и теги связаны через note\_tags.

Тег go повторно используется во второй заметке.

Preload("User") и Preload("Tags") загружают связанные записи.



Создание заметки и её тегов выполняется в одной транзакции.

Повторяющиеся имена тегов в запросе удаляются.

Существующие теги используются повторно.



Коды ответа



200 — успешное чтение или проверка сервера.

201 — пользователь или заметка созданы.

400 — неверный JSON, ID или обязательные поля.

404 — пользователь или заметка не найдены.

409 — email уже существует.

500 — внутренняя ошибка.



Email и имена тегов защищены уникальными индексами.

TranslateError позволяет распознать нарушение уникальности.

Ошибки API возвращаются в формате {"error":"сообщение"}.



Проверка схемы



В psql подключитесь к базе:



\\c pz6\_gorm



Посмотрите таблицы и внешние ключи:



\\dt

\\d notes

\\d note\_tags



Форматирование, проверка и сборка



go fmt ./...

go vet ./...

go build -o pz6-gorm.exe ./cmd/server



Настройки



Порт сервера: 8080.

Пул: до 20 открытых и 10 простаивающих соединений.

Срок жизни соединения: один час.

Проверка подключения: таймаут три секунды.



Решённые проблемы



Папка обработчиков названа internal/httpapi,

чтобы совпадать с путём импорта в main.go.

Ошибки создания тегов обрабатываются с откатом транзакции.

Конфликт email возвращает понятный ответ 409.

