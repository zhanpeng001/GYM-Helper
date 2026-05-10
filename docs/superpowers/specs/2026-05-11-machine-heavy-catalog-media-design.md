# Machine-Heavy Catalog And Media Completion Design

**Date:** 2026-05-11  
**Status:** Approved for implementation planning after user review

## Goal

Complete Gym Helper as a mobile-first exercise reference app with a machine-heavy catalog and local instructional media. The first complete pass should feel useful in a real commercial gym: users can browse common machines, understand the target muscle, and follow concise setup and movement cues without depending on placeholder assets.

## Scope

The completed catalog will contain about 60 exercises across the existing 10 muscle groups:

- Chest
- Back
- Shoulders
- Biceps
- Triceps
- Abs
- Quads
- Hamstrings
- Calves
- Glutes

The exercise mix will prioritize common gym machines and cable stations, with enough dumbbell, barbell, and bodyweight exercises to make each muscle group practical. Target distribution is roughly 5-8 exercises per major group, with smaller groups receiving 4-6 high-value entries.

## Content Model

The current `Exercise` model remains the baseline:

- `name`
- `slug`
- `muscleGroupId`
- `muscleGroupName`
- `equipment`
- `type`
- `difficulty`
- `gifUrl`
- `instructions`
- `tips`

For this pass, `gifUrl` will continue to act as the primary media URL used by cards and detail pages. It will point to local generated image assets instead of remote placeholder URLs. This avoids schema and API churn while making the app visually complete.

Future animation support can add a separate `videoUrl` or `animationUrl` field. That is out of scope for this pass.

## Media Direction

All exercise media will use an instructional 3D-style direction:

- Clean gym or neutral studio environment
- Full-body or relevant-body framing
- Exercise equipment clearly visible when relevant
- Target muscle subtly highlighted in a consistent accent
- No text embedded inside images
- No watermarks or brand logos
- Consistent aspect ratio suitable for both list thumbnails and detail hero images

The first implementation should generate static images for each exercise and store them under the frontend public assets. Static images are required. Generated GIF/video assets are a follow-up project.

## Catalog Content

The machine-heavy pass should include entries such as:

- Chest: machine chest press, pec deck, cable crossover, smith machine bench press, incline dumbbell press, barbell bench press
- Back: lat pulldown, seated cable row, assisted pull-up, chest-supported row, barbell row, straight-arm pulldown
- Shoulders: machine shoulder press, dumbbell shoulder press, lateral raise, cable lateral raise, rear delt fly, face pull
- Biceps: machine preacher curl, cable curl, dumbbell curl, hammer curl, EZ-bar curl
- Triceps: cable pushdown, rope overhead extension, assisted dip, machine triceps extension, close-grip press
- Abs: cable crunch, ab crunch machine, hanging knee raise, plank, reverse crunch
- Quads: leg press, leg extension, hack squat, smith squat, barbell back squat, goblet squat
- Hamstrings: seated leg curl, lying leg curl, Romanian deadlift, back extension, single-leg Romanian deadlift
- Calves: standing calf raise machine, seated calf raise, leg press calf raise, single-leg calf raise
- Glutes: hip thrust machine or barbell hip thrust, cable glute kickback, glute bridge, smith machine lunge, abductor machine

Every exercise should have beginner-friendly instructions with 3-5 steps and one concise tip focused on setup, range of motion, or common form mistakes.

## Frontend Changes

The existing screens remain:

- Muscle group grid
- Catalog with search, equipment, and difficulty filters
- Exercise detail page

Required changes:

- Replace placeholder media URLs in mock data with local asset paths.
- Expand mock data to the completed exercise set.
- Keep cards scannable by preserving short names and compact metadata.
- Ensure image crops work in both `ExerciseCard` thumbnails and the detail hero.
- Add graceful fallback styling if an asset fails to load.

Deferred frontend ideas:

- Add a small media label or icon indicating a generated instructional image.
- Add machine-focused equipment filters beyond the existing equipment categories.

## Backend And Seed Data

The backend schema can remain unchanged. The seed SQL should mirror the expanded frontend mock data so the app behaves consistently with either mock data or the Go/MySQL API.

Required changes:

- Expand `backend/migrations/002_seed_data.sql` with the same exercise catalog.
- Use the same slugs, local media paths, equipment labels, difficulties, instructions, and tips as the frontend mock data.

## Asset Storage

Generated project assets should live in:

```text
frontend/public/images/exercises/
```

Recommended filename format:

```text
<exercise-slug>.webp
```

This keeps media URLs simple:

```text
/images/exercises/<exercise-slug>.webp
```

## Testing And Verification

Verification should cover:

- TypeScript build succeeds.
- Vue app renders the catalog with the expanded data.
- Search and filters still work with the larger catalog.
- Detail pages load each local media path.
- Backend Go tests or build succeeds.
- Seed SQL remains syntactically valid enough for MySQL import review.

If image generation is slow or rate-limited, implementation may create the catalog and wire asset paths first, then generate images in batches. Placeholder image paths should not be considered final.

## Out Of Scope

- User accounts
- Workout logging
- Personalized plans
- Admin content editor
- Full photorealistic exercise videos
- Medical or rehabilitation guidance
- Multi-muscle primary/secondary tagging
