# Device Registry API

Практична робота №4  
**Тема:** Побудова REST API з використанням маршрутизатора Chi

## Мета роботи

Розробити REST API для керування мережевими пристроями за допомогою мови Go та маршрутизатора Chi. Реалізувати основні CRUD-операції, багаторівневу архітектуру та потокобезпечне зберігання даних.

## Використані технології

- Go 1.22+
- Chi Router (`github.com/go-chi/chi/v5`)
- `net/http`
- `sync.RWMutex`
- JSON

## Структура проєкту

```text
pr4-go-chi-device-registry/
├── internal/
│   ├── domain/
│   │   └── device.go
│   ├── handler/
│   │   └── device_handler.go
│   └── repository/
│       └── device_repository.go
├── go.mod
├── go.sum
└── main.go
```

## Модель пристрою

Кожен пристрій містить такі поля:

- `id` — унікальний ідентифікатор;
- `name` — назва пристрою;
- `ip_address` — IP-адреса;
- `type` — тип пристрою;
- `status` — стан пристрою (`online` або `offline`);
- `updated_at` — час останнього оновлення.

## Реалізовані HTTP-маршрути

| Метод | Маршрут | Призначення |
|---|---|---|
| GET | `/api/v1/devices/` | Отримання всіх пристроїв |
| POST | `/api/v1/devices/` | Створення пристрою |
| GET | `/api/v1/devices/{id}/` | Отримання пристрою за ID |
| PUT | `/api/v1/devices/{id}/` | Оновлення пристрою |
| DELETE | `/api/v1/devices/{id}/` | Видалення пристрою |

## Архітектура

Проєкт має три основні рівні:

1. **Domain** — описує структуру мережевого пристрою.
2. **Repository** — відповідає за зберігання та отримання даних. Для потокобезпечності використовується `sync.RWMutex`.
3. **Handler** — обробляє HTTP-запити, перевіряє вхідні дані та формує JSON-відповіді.

Для маршрутизації використовується Chi Router. Middleware журналювання фіксує HTTP-метод, шлях, тривалість запиту та адресу клієнта.

## Запуск проєкту

Переконатися, що встановлено Go 1.22 або новішої версії.

Встановити залежності:

```powershell
go mod tidy
```

Запустити сервер:

```powershell
go run .
```

Сервер запускається на порту `8080`.

## Приклад створення пристрою

POST-запит:

```json
{
  "name": "Main Router",
  "ip_address": "192.168.1.1",
  "type": "router",
  "status": "online"
}
```

## Результати виконання 
Під час тестування API успішно виконано такі операції:

1. **Запуск HTTP-сервера** — сервер запущено на порту `8080`.

<img width="573" height="83" alt="зображення" src="https://github.com/user-attachments/assets/39c81cc1-063c-4bbe-b516-d3c83972b8e0" />


2. **Створення пристрою (POST)** — створено пристрій `Main Router` з автоматично згенерованим ID.

<img width="352" height="112" alt="зображення" src="https://github.com/user-attachments/assets/2f6b8e44-e77a-49d7-b6a3-e504f46aae65" />

3. **Отримання пристроїв (GET)** — отримано список пристроїв із репозиторію.
   
   <img width="771" height="168" alt="зображення" src="https://github.com/user-attachments/assets/5fdd34a7-7b05-4f53-ba0c-4bee594fa5ee" />


4. **Оновлення пристрою (PUT)** — змінено назву, IP-адресу та статус пристрою.
   <img width="768" height="218" alt="зображення" src="https://github.com/user-attachments/assets/8e28f391-ba94-46ca-ab07-1abaf40bc2fb" />


5. **Видалення пристрою (DELETE)** — пристрій успішно видалено, сервер повернув статус `204 No Content`.
   
  <img width="762" height="109" alt="зображення" src="https://github.com/user-attachments/assets/14eb7b9b-fb2c-43f7-a157-189a5100021b" />


6. **Перевірка відсутнього пристрою** — після видалення GET-запит повернув `404 Not Found`.

<img width="403" height="123" alt="зображення" src="https://github.com/user-attachments/assets/86ef01af-4f95-4e5e-a992-51b291e88172" />


7. **Журналювання запитів** — у консолі сервера зафіксовано HTTP-методи, шляхи, тривалість запитів та адреси клієнтів.

<img width="675" height="240" alt="зображення" src="https://github.com/user-attachments/assets/3959e1d2-3637-4529-a233-d8614c62c981" />


## Висновок

У ході практичної роботи розроблено REST API для керування мережевими пристроями з використанням мови Go та маршрутизатора Chi.
