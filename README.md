# 🏛️ Verdict

[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://go.dev/)
[![Next.js](https://img.shields.io/badge/Next.js-15+-000000?style=for-the-badge&logo=next.js&logoColor=white)](https://nextjs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-4169E1?style=for-the-badge&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Tailwind CSS](https://img.shields.io/badge/Tailwind_CSS-4.0-38B2AC?style=for-the-badge&logo=tailwind-css&logoColor=white)](https://tailwindcss.com/)
[![License](https://img.shields.io/badge/License-MIT-green.svg?style=for-the-badge)](LICENSE)

**Verdict** is a high-performance, industrial-grade competitive programming roadmap platform. Built with **Go** and **Next.js**, it provides a curated, visual path for mastering algorithms and data structures, specifically tailored for the **Codeforces** ecosystem.

---

## 🏗️ System Architecture

Verdict follows a modern decoupled architecture, ensuring scalability and maintainability.

```mermaid
graph TD
    subgraph Client ["Frontend (Next.js 15)"]
        UI["User Interface (React 19)"]
        RF["React Flow (Roadmap Engine)"]
    end

    subgraph Server ["Backend (Go/Gin)"]
        API["REST API"]
        GORM["GORM (ORM Layer)"]
        Worker["Sync Worker"]
    end

    subgraph Data ["Persistence & External"]
        DB[(PostgreSQL)]
        CF_API["Codeforces API"]
    end

    UI <--> API
    API <--> GORM
    GORM <--> DB
    Worker <--> CF_API
    Worker <--> GORM
```

### 🛰️ Data Workflow
1. **Handle Discovery**: Users register their Codeforces handle.
2. **Asynchronous Sync**: The backend worker fetches submission history and profile metadata from the Codeforces API.
3. **Normalization**: Data is processed and stored in a structured PostgreSQL schema.
4. **Visual Mapping**: The frontend transforms topic hierarchies into an interactive directed graph using React Flow.
5. **Real-time Progress**: User progress is calculated on-the-fly, providing instant feedback on roadmap completion.

---

## 🚀 Features

- **📍 Visual Roadmaps**: Interactive, node-based learning paths for various CP topics.
- **📊 Real-time Dashboard**: Comprehensive overview of solved problems, rating changes, and activity heatmaps.
- **🔄 Auto-Sync**: One-click synchronization with Codeforces submission history.
- **🎯 Curated Problem Sets**: Hand-picked problems categorized by difficulty and topic (CP-31 style).
- **🎨 Modern UI/UX**: Built with Tailwind CSS 4.0 and Shadcn/UI for a premium, dark-mode first experience.

---

## 🛠️ Tech Stack

### Backend
- **Language**: Go 1.26+
- **Framework**: Gin Gonic
- **ORM**: GORM
- **Database**: PostgreSQL 15
- **Tooling**: Docker Compose, GoDotEnv

### Frontend
- **Framework**: Next.js 15 (App Router)
- **Library**: React 19
- **Diagramming**: React Flow + Dagre
- **Styling**: Tailwind CSS 4.0
- **Package Manager**: Bun / NPM

---

## 💻 Local Development

Follow these steps to get a local development environment running.

### Prerequisites
- [Go](https://go.dev/doc/install) (v1.26 or higher)
- [Node.js](https://nodejs.org/) or [Bun](https://bun.sh/)
- [Docker & Docker Compose](https://www.docker.com/products/docker-desktop/)

### 1. Clone the repository
```bash
git clone https://github.com/ashmitrana24/Verdict.git
cd Verdict
```

### 2. Backend Setup
```bash
cd backend

# Spin up PostgreSQL via Docker
docker-compose up -d

# Install dependencies
go mod download

# Run the server
go run cmd/server/main.go
```
*The backend will be available at `http://localhost:8080`.*

### 3. Frontend Setup
```bash
cd ../frontend

# Install dependencies
bun install # or npm install

# Run the development server
bun dev # or npm run dev
```
*The frontend will be available at `http://localhost:3000`.*

---

## 📂 Project Structure

```text
Verdict/
├── backend/                # Go Backend
│   ├── cmd/                # Entry points
│   ├── internal/           # Private application code
│   │   ├── config/         # Environment configuration
│   │   ├── database/       # DB connection & migrations
│   │   ├── handlers/       # HTTP request handlers
│   │   ├── middleware/     # Gin middlewares (CORS, Auth)
│   │   ├── models/         # GORM models & API types
│   │   ├── router/         # Route definitions
│   │   └── services/       # Business logic (CF API integration)
│   └── docker-compose.yml  # Infrastructure as code
└── frontend/               # Next.js Frontend
    ├── app/                # Next.js App Router (Pages)
    ├── components/         # Reusable UI components
    ├── lib/                # Utility functions & API clients
    └── public/             # Static assets
```

---

## 🤝 Contributing

Contributions are welcome! Please follow these steps:
1. Fork the Project.
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`).
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`).
4. Push to the Branch (`git push origin feature/AmazingFeature`).
5. Open a Pull Request.

---

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.

---
<p align="center">Built with ❤️ for the CP Community</p>
