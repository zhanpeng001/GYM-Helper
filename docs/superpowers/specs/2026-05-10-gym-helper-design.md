# Gym Helper — Design Spec

**Date:** 2026-05-10  
**Status:** Draft

## Overview

A mobile-first web app that helps new gym-goers figure out what to train and how to perform exercises. Two core features: an interactive body map for discovering exercises by muscle group, and a searchable exercise/machine catalog with GIF-based instructions.

## Tech Stack

| Layer | Technology |
|---|---|
| Frontend | Vue 3 (Composition API) + Vite + TypeScript |
| Styling | Tailwind CSS |
| Backend | Go (net/http stdlib router) |
| Database | MySQL |
| Auth | None — anonymous reference app |

## Features

### 1. Body Map (Home Screen)
- Interactive SVG body diagram highlighting major muscle groups
- Tap a muscle zone → navigates to filtered exercise list for that group
- Quick-access muscle group chips below the body map
- Search bar at top for direct exercise lookup

### 2. Exercise Catalog
- Full list of all exercises, searchable and filterable
- Filters: muscle group, equipment type, difficulty
- Each exercise shown as a card with thumbnail GIF preview

### 3. Exercise Detail
- Looping GIF demonstration
- Muscle group, equipment, type, difficulty tags
- Step-by-step written instructions
- Form tips (optional)

### 4. Navigation
- Bottom tab bar: **Body Map** | **Catalog**
- Detail screens pushed on top, with back navigation

## Routes

| Path | Component | Description |
|---|---|---|
| `/` | `BodyMapView` | Interactive body map + search |
| `/catalog` | `CatalogView` | Searchable, filterable exercise list |
| `/exercise/:slug` | `ExerciseDetail` | GIF + instructions for one exercise |

## Component Tree

```
App.vue
├── BottomNav.vue          (Body Map | Catalog tabs)
└── <router-view>
    ├── BodyMapView.vue     → /
    │   ├── SearchBar.vue
    │   ├── BodyMap.vue     (SVG interactive body)
    │   └── MuscleChips.vue (quick-select tags)
    ├── CatalogView.vue     → /catalog
    │   ├── SearchBar.vue
    │   ├── FilterBar.vue   (muscle, equipment chips)
    │   └── ExerciseCard.vue (× N)
    └── ExerciseDetail.vue  → /exercise/:slug
        ├── ExerciseGif.vue
        ├── TagChips.vue
        └── StepInstructions.vue
```

### Shared Modules
- `api/exerciseApi.ts` — HTTP client wrappers
- `types/Exercise.ts`, `types/MuscleGroup.ts` — TypeScript interfaces
- `composables/useExercises.ts`, `composables/useMuscleGroups.ts` — reactive data hooks

## Database Schema

### `muscle_groups`
| Column | Type | Notes |
|---|---|---|
| id | INT PK AUTO_INCREMENT | |
| name | VARCHAR(50) | e.g. "Chest", "Back" |
| slug | VARCHAR(50) UNIQUE | URL-safe identifier |
| body_map_zone | VARCHAR(50) | SVG zone mapping |

### `exercises`
| Column | Type | Notes |
|---|---|---|
| id | INT PK AUTO_INCREMENT | |
| name | VARCHAR(100) | e.g. "Barbell Bench Press" |
| slug | VARCHAR(100) UNIQUE | URL-safe identifier |
| muscle_group_id | INT FK → muscle_groups.id | |
| equipment | VARCHAR(50) | barbell, dumbbell, machine, cable, bodyweight |
| type | VARCHAR(20) | compound, isolation |
| difficulty | VARCHAR(20) | beginner, intermediate, advanced |
| gif_url | VARCHAR(500) | URL to looping GIF |
| instructions | TEXT | Step-by-step instructions |
| tips | TEXT NULLABLE | Optional form cues |

## API Endpoints

All endpoints return JSON.

| Method | Path | Query Params | Description |
|---|---|---|---|
| GET | `/api/muscle-groups` | — | List all muscle groups |
| GET | `/api/exercises` | `muscle`, `equipment`, `search`, `difficulty` | Filterable exercise list |
| GET | `/api/exercises/:slug` | — | Single exercise with full detail |

## Backend Structure

```
backend/
├── cmd/server/main.go         Entry point
├── internal/
│   ├── handler/
│   │   ├── exercises.go
│   │   └── muscle_groups.go
│   ├── model/
│   │   ├── exercise.go
│   │   └── muscle_group.go
│   ├── repository/
│   │   └── exercise_repo.go
│   └── router/
│       └── router.go
├── migrations/
│   └── 001_create_tables.sql
├── go.mod
└── go.sum
```

## Visual Design

**Palette: Violet Night**

| Role | Color | Tailwind |
|---|---|---|
| Background | `#0c0a1a` | Custom |
| Card surface | `#1e1b2e` | Custom |
| Subtle border | `#2d2a3e` | Custom |
| Primary accent | `#a855f7` | `purple-500` |
| Secondary accent | `#f472b6` | `pink-400` |
| Text primary | `#e2e8f0` | `slate-200` |
| Text muted | `#94a3b8` | `slate-400` |

- Dark theme exclusively
- Mobile viewport: 375–414px target width
- Responsive up to tablet but optimized for phone
- Rounded cards (8–12px), subtle shadows, smooth transitions

## Out of Scope (MVP)
- User accounts / authentication
- Workout tracking / history
- Workout plan builder
- Admin panel (content seeded directly via SQL)
- Offline support
- Push notifications

## Content Strategy
Exercise data and GIFs will be sourced from publicly available fitness APIs and resources. Content seeding is deferred — initial development will use placeholder/mock data. A seed script will be created later when content is collected.
