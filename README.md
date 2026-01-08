# E-commerce Backend API

A Go backend API for e-commerce with **Gin**, **PostgreSQL**, and **JWT authentication**. Supports user management, product CRUD, and cart operations.  

---

## Tech Stack
- Go, Gin  
- PostgreSQL  
- JWT for auth  
- bcrypt for password security  

---

## Features
- User signup/login  
- Admin-only product CRUD  
- Cart management with total amount calculation  
- Input validation & centralized error handling  

---

## API Endpoints

### Users
- `POST /signup` – Register  
- `POST /login` – Login  
- `PUT /users/:id/email` – Update email (auth)  
- `PUT /users/:id/password` – Update password (auth)  

### Products
- `POST /products` – Create (admin)  
- `GET /products` – List all  
- `GET /products/:id` – Get by ID  
- `PUT /products/:id` – Update (admin)  
- `DELETE /products/:id` – Delete (admin)  

### Cart
- `POST /cart` – Add item (auth)  
- `GET /cart` – View cart (auth)  

---

## License
Open-source and free to use.
