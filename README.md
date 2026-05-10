# GYM Helper

A mobile-first web app that helps gym-goers discover exercises by muscle group. Browse an interactive catalog of exercises with step-by-step instructions and visual demonstrations.

## Features

- **Muscle Group Browser** — Visually browse exercises by muscle group with illustrated cards
- **Exercise Catalog** — Searchable, filterable list of exercises by equipment, difficulty, and muscle
- **Exercise Detail** — Step-by-step instructions, form tips, and visual demonstrations for each exercise

## Tech Stack

| Layer | Technology |
|-------|------------|
| Frontend | Vue 3 (Composition API), Vite, TypeScript |
| Styling | Tailwind CSS (Violet Night dark theme) |
| Backend | Go (net/http stdlib) |
| Database | MySQL |

## Getting Started

### Prerequisites

- Node.js 18+
- Go 1.22+ (for backend)
- MySQL 8+ (for backend)

### Frontend

```bash
cd frontend
npm install
npm run dev
```

The dev server runs at `http://localhost:5173`. Mock data is included — no backend required for frontend development.

### Backend

```bash
cd backend
cp .env.example .env  # configure your DATABASE_DSN
mysql -u root -p < migrations/001_create_tables.sql
mysql -u root -p < migrations/002_seed_data.sql
go run cmd/server/main.go
```

The API runs at `http://localhost:8080`.

### API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/api/muscle-groups` | List all muscle groups |
| GET | `/api/exercises` | Filterable exercise list |
| GET | `/api/exercises/:slug` | Single exercise detail |

Query parameters for `/api/exercises`: `muscle`, `equipment`, `search`, `difficulty`

## Project Structure

```
GYM-helper/
├── frontend/                # Vue 3 + Vite app
│   ├── src/
│   │   ├── components/      # Reusable UI components
│   │   ├── views/           # Page-level components
│   │   ├── composables/     # Reactive state hooks
│   │   ├── api/             # HTTP client layer
│   │   ├── types/           # TypeScript interfaces
│   │   └── data/            # Mock data for development
│   └── public/images/       # Muscle group illustrations
├── backend/                 # Go API server
│   ├── cmd/server/          # Entry point
│   ├── internal/
│   │   ├── handler/         # HTTP handlers
│   │   ├── model/           # Data models
│   │   └── repository/      # Database queries
│   └── migrations/          # SQL migrations + seed data
└── images/                  # Source images for muscle groups
```

## License

MIT
