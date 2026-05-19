# Parking Booking Service

## Основные роли

- admin / admin123
- operator / operator123
- driver / driver123

## Команды для запуска и отладки есть в makefile'е

Адрес приложения http://localhost:8080

## API endpoints

- POST /api/login
- GET /api/me
- GET, POST /api/users
- PUT, DELETE /api/users/{id}
- GET, POST /api/lots
- PUT, DELETE /api/lots/{id}
- GET, POST /api/spots
- PUT, DELETE /api/spots/{id}
- GET, POST /api/bookings
- DELETE /api/bookings/{id}
- GET /healthz
- GET /ws/updates
