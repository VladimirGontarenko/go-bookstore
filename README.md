# 📚 Go Bookstore REST API

RESTful API для управления каталогом книг, построенная на Go с использованием Gorilla Mux и GORM. 
Проект демонстрирует типовую структуру бэкенд-приложения с поддержкой CRUD-операций и подключением к базе данных MySQL.

## 🚀 Стек технологий

- **Язык:** Go 1.26.1
- **Роутер:** [gorilla/mux](https://github.com/gorilla/mux)
- **ORM:** [jinzhu/gorm](https://github.com/jinzhu/gorm) (с драйвером MySQL)
- **База данных:** MySQL 5.7+
- **Архитектура:** REST

📡 API Эндпоинты
Метод	URL	Описание
POST	/api/v1/book/	Создать новую книгу
GET	/api/v1/book	Получить список всех книг
GET	/api/v1/book/{bookId}	Получить книгу по ID
PUT	/api/v1/book/{bookId}	Обновить книгу по ID
DELETE	/api/v1/book/{bookId}	Удалить книгу по ID

📋 Примеры запросов и ответов
<img width="1920" height="1080" alt="2026-03-18_14-30-27" src="https://github.com/user-attachments/assets/f41a7176-eaa3-4d68-be48-705c5fd89337" />

<img width="1920" height="1080" alt="2026-03-18_14-32-23" src="https://github.com/user-attachments/assets/7f38bdab-cc0b-4423-8173-fa28d178723f" />

<img width="1920" height="1080" alt="2026-03-18_14-31-51" src="https://github.com/user-attachments/assets/eda98143-401b-4616-98b0-409ca7a34f1d" />

<img width="1920" height="1080" alt="2026-03-18_14-36-44" src="https://github.com/user-attachments/assets/d10722f9-3547-4e3c-ad7e-0799d0f27a9b" />

<img width="1920" height="1080" alt="2026-03-18_14-38-28" src="https://github.com/user-attachments/assets/892652bd-da85-4cc0-b678-67f4e06abc06" />




