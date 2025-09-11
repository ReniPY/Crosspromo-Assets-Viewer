Crosspromo Assets Viewer

Crosspromo Assets Viewer — это инструмент для просмотра и управления рекламными кросспромо-ресурсами для мобильных приложений. Система использует MongoDB для хранения данных и предоставляет gRPC и REST API для доступа к активам. Фронтенд встроен в Go-сервер и доступен через браузер.

🚀 Функционал

Импорт JSON-файлов с конфигурациями активов в MongoDB.
REST для фронтенда: GET /api/assets?storeCode=RUS&platform=Android&appId=<appId>
gRPC сервер для взаимодействия с внешними сервисами.
Отображение рекламных баннеров, интерстициалов и rewarded видео.
Статика фронтенда включена в контейнер.

📦 Технологии

Go 1.24
MongoDB 6
gRPC / Protobuf
Vue.js (фронтенд)
Docker / Docker Compose

⚡ Быстрый старт (Docker)

Клонируем репозиторий:
git clone https://github.com/ReniPY/Crosspromo-Assets-Viewer.git
cd Crosspromo-Assets-Viewer

Поднимаем контейнеры:
docker-compose build
docker-compose up

Проверяем работу:

REST: http://localhost:8080/api/assets?storeCode=RUS&platform=Android
Фронтенд: http://localhost:8080
gRPC сервер: localhost:50051


⚡ Старт через Go (без Docker)

Убедитесь, что MongoDB запущена локально на mongodb://localhost:27017
Установите переменную окружения для импорта JSON (опционально):
export IMPORT_JSON=true      # Linux/macOS
set IMPORT_JSON=true         # Windows PowerShell

Запустите сервер:
go run main.go
REST + фронт: http://localhost:8080
gRPC: localhost:50051


🗄 Структура проекта
├─ pkg/
│  ├─ db/               # Работа с MongoDB и модели данных
│  ├─ server/           # gRPC и REST серверы
│  └─ grpcservice/      # Protobuf сгенерированные файлы
├─ frontend/            # Vue.js фронтенд
├─ mock/                # Примеры JSON для импорта
├─ Dockerfile
└─ docker-compose.yml

⚙ Конфигурация

IMPORT_JSON=true — импорт mock JSON при запуске контейнера.
MongoDB: контейнер crosspromo-mongo с портом 27017.
REST + фронтенд: порт 8080.
gRPC: порт 50051.

📝 Примечания

Все данные MongoDB сохраняются в volume mongo_data.