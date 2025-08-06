# Full stack project

## Backend
- Tolu
- Emmanuel
- Jonathan
- Emi

**Backend and Frontend**: Henry

## Frontend
- Andrew
- Shantoya
- Zaynah
- Praveena

# 🗂️ Task Management App

A full-stack **task management** application inspired by tools like Trello, built using **React**, **Go**, **MySQL**, and **JWT**. It supports **user authentication**, **task boards**, **task assignment**, and **status tracking**, and follows modern DevOps practices.

This project follows a Scrum methodology. Development tasks and sprint planning are tracked via a GitHub Project Board.

---

## 📋 Table of Contents

- [Features](#features)
- [Tech Stack](#tech-stack)
- [Setup & Installation](#setup--installation)
- [API Overview](#api-overview)
- [Authentication](#authentication)
- [Project Structure](#project-structure)
- [Development Workflow](#development-workflow)

---

## ✅ Features

| Feature                   | Description                           |
|--------------------------|---------------------------------------|
| User Registration/Login  | JWT-based auth with secure token flow |
| Task Boards              | Users can create and manage boards    |
| Task Columns             | Supports "To Do", "In Progress", "Done" |
| Task Assignment          | Assign tasks to users with autocomplete |
| Token Refresh/Logout     | Secure token lifecycle management     |

---

## 🛠 Tech Stack

### Frontend
- **React** with React Router
- **Tailwind CSS** (or Material UI) for styling

### Backend
- **Go** (Golang) using `chi` router
- **JWT** authentication (Access + Refresh tokens)
- **MySQL** for persistent data storage

### DevOps
- **Docker** & **Docker Compose** for containerization
- **GitHub** for version control & project tracking

---

## ⚙️ Setup & Installation

### Prerequisites
- Docker & Docker Compose
- Git

### Clone the Repository

```bash
git clone https://github.com/your-org/trello-clone.git
cd trello-clone
```

### Run the Application 
```bash
docker-compose up --build
```
This will start the following services:

- **React frontend**: http://localhost:5173

- **Go backend**: http://localhost:8080

- **MySQL database**: accessible on port 3306

# 🔌 API Overview
All protected routes require a valid access token in the request header.
### 🔐 Auth Endpoints
- ` POST /api/auth/register ` – Register a new user

- ` POST /api/auth/login ` – Login 

- ` POST /api/auth/refresh ` – Refresh access token

- ` POST /api/auth/logout ` – Revoke refresh token

- ` GET /api/auth/users/{id} ` – Revoke refresh token

- ` DELETE /api/auth/profile/delete ` – Revoke refresh token

### 📋 Board Endpoints
- ` GET /api/boards ` – Get all boards for the logged-in user

- `POST /api/users/{id}/boards ` – Create a new board

- `DELETE /api/boards/{id} ` – Delete a board

### ✅ Task Endpoints
- ` POST /api/boards/{id}/lists/cards ` – Create a new task

- ` PATCH /api/boards/lists/cards/{id} ` – Edit a task

- ` DELETE /api/boards/lists/cards/{id} ` – Update task status, details, or assignment



### 🔐 Authentication
This project uses JWT-based authentication with secure token storage:

- Access Token – Short-lived, sent via headers for API access

- Refresh Token – Long-lived, stored in an HttpOnly cookie



### 🧱 Project Structure
```
trello-clone/
├── client/       # React frontend
├── server/       # Go backend (REST API)
├── db/           # MySQL schema & migrations
├── docker-compose.yml
└── README.md
```




Logout functionality to invalidate tokens


Unit Testing & Logging

Backend and frontend include unit tests

Includes structured runtime logging

DevOps
Docker & Docker Compose for containerization

GitHub for version control and project management

Setup and Installation
Prerequisites
Docker & Docker Compose installed

Git installed



Branching Strategy
main: Production-ready code

dev: Active development branch

Feature branches: feature/<feature-name>

All changes must go through pull requests with code review and tests.
