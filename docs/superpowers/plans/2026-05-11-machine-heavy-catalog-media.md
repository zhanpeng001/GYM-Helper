# Machine-Heavy Catalog Media Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Expand Gym Helper into a machine-heavy exercise guide with local instructional media paths and matching frontend/backend seed content.

**Architecture:** Keep the existing Vue/Go/MySQL shape and avoid schema churn. Move expanded exercise data into a focused frontend data module, have mock data import it, mirror the same catalog in SQL seed data, and store generated instructional images under `frontend/public/images/exercises/`.

**Tech Stack:** Vue 3, TypeScript, Vite, Go 1.22, MySQL seed SQL, static WebP assets.

---

### Task 1: Create Expanded Catalog Source

**Files:**
- Create: `frontend/src/data/exerciseCatalog.ts`
- Modify: `frontend/src/data/mockData.ts`

- [ ] **Step 1: Create the catalog module with 60 exercises**

Create `frontend/src/data/exerciseCatalog.ts` with this structure:

```ts
import type { Exercise } from '../types/shared'

const imagePath = (slug: string) => `/images/exercises/${slug}.webp`

export const exerciseCatalog: Exercise[] = [
  {
    id: 1,
    name: 'Machine Chest Press',
    slug: 'machine-chest-press',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-chest-press'),
    instructions: [
      'Adjust the seat so the handles line up with mid-chest.',
      'Place your feet flat and keep your shoulder blades against the pad.',
      'Press the handles forward until your arms are nearly straight.',
      'Return slowly until your elbows are just behind your torso.',
    ],
    tips: 'Keep wrists stacked over elbows and avoid shrugging as you press.',
  },
  {
    id: 2,
    name: 'Pec Deck Fly',
    slug: 'pec-deck-fly',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('pec-deck-fly'),
    instructions: [
      'Set the seat so your upper arms are level with your chest.',
      'Place forearms or hands on the pads with your chest tall.',
      'Bring the handles together in front of your chest.',
      'Open slowly until you feel a controlled chest stretch.',
    ],
    tips: 'Use a range that stretches the chest without pulling the shoulders forward.',
  },
  {
    id: 3,
    name: 'Cable Crossover',
    slug: 'cable-crossover',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-crossover'),
    instructions: [
      'Set both pulleys slightly above shoulder height.',
      'Stand between the stacks with one foot forward and elbows softly bent.',
      'Sweep the handles down and inward until your hands meet in front of your chest.',
      'Return slowly while keeping tension on the chest.',
    ],
    tips: 'Keep the movement wide and smooth instead of turning it into a press.',
  },
  {
    id: 4,
    name: 'Smith Machine Bench Press',
    slug: 'smith-machine-bench-press',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('smith-machine-bench-press'),
    instructions: [
      'Set a flat bench so the bar lowers to your mid-chest.',
      'Grip the bar slightly wider than shoulder-width.',
      'Unlock the hooks and lower the bar under control.',
      'Press up until your arms are nearly straight, then re-rack safely.',
    ],
    tips: 'Set the safety stops before starting and keep your shoulder blades pinned back.',
  },
  {
    id: 5,
    name: 'Incline Dumbbell Press',
    slug: 'incline-dumbbell-press',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'dumbbell',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('incline-dumbbell-press'),
    instructions: [
      'Set the bench to a 30 to 45 degree incline.',
      'Start with dumbbells beside your upper chest.',
      'Press the dumbbells up and slightly together.',
      'Lower with control until elbows are just below shoulder level.',
    ],
    tips: 'Avoid setting the bench too steep or the shoulders will take over.',
  },
  {
    id: 6,
    name: 'Barbell Bench Press',
    slug: 'barbell-bench-press',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('barbell-bench-press'),
    instructions: [
      'Lie on the bench with feet planted and eyes under the bar.',
      'Grip slightly wider than shoulder-width and pull shoulder blades together.',
      'Lower the bar to mid-chest with elbows under control.',
      'Press the bar up until arms are straight without bouncing.',
    ],
    tips: 'Use a spotter or safety arms when training near failure.',
  },
  {
    id: 7,
    name: 'Lat Pulldown',
    slug: 'lat-pulldown',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('lat-pulldown'),
    instructions: [
      'Adjust the thigh pad so your legs stay anchored.',
      'Grip the bar wider than shoulder-width with arms straight overhead.',
      'Pull the bar toward your upper chest while driving elbows down.',
      'Return slowly until your arms are long again.',
    ],
    tips: 'Keep your chest tall and avoid leaning far back to move the weight.',
  },
  {
    id: 8,
    name: 'Seated Cable Row',
    slug: 'seated-cable-row',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'cable',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('seated-cable-row'),
    instructions: [
      'Sit tall with feet braced and knees slightly bent.',
      'Start with arms extended and shoulders reaching forward slightly.',
      'Pull the handle to your lower ribs while squeezing shoulder blades.',
      'Return with control without rounding your lower back.',
    ],
    tips: 'Let the shoulder blades move, but keep your torso from rocking.',
  },
  {
    id: 9,
    name: 'Assisted Pull-Up',
    slug: 'assisted-pull-up',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('assisted-pull-up'),
    instructions: [
      'Set the assistance weight and grip the handles overhead.',
      'Step or kneel onto the assist platform with control.',
      'Pull your chest toward the handles until your chin nears the bar.',
      'Lower slowly to a full arm stretch.',
    ],
    tips: 'More assistance makes the exercise easier; reduce it gradually over time.',
  },
  {
    id: 10,
    name: 'Chest-Supported Row',
    slug: 'chest-supported-row',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('chest-supported-row'),
    instructions: [
      'Adjust the pad so your chest is supported and arms reach the handles.',
      'Brace against the pad with feet planted.',
      'Pull the handles toward your ribs while keeping shoulders down.',
      'Lower until arms are straight without losing chest contact.',
    ],
    tips: 'Pause briefly with shoulder blades squeezed instead of yanking the handles.',
  },
  {
    id: 11,
    name: 'Barbell Row',
    slug: 'barbell-row',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('barbell-row'),
    instructions: [
      'Hold the bar with hands just outside your legs.',
      'Hinge at the hips until your torso is angled forward.',
      'Pull the bar toward your lower ribs.',
      'Lower to straight arms while keeping your back neutral.',
    ],
    tips: 'Keep the same torso angle for every rep.',
  },
  {
    id: 12,
    name: 'Straight-Arm Pulldown',
    slug: 'straight-arm-pulldown',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('straight-arm-pulldown'),
    instructions: [
      'Attach a straight bar to a high pulley.',
      'Stand back with arms nearly straight and torso slightly leaned forward.',
      'Pull the bar down toward your thighs using your lats.',
      'Raise the bar slowly until you feel a stretch under your arms.',
    ],
    tips: 'Keep elbows only slightly bent and avoid turning it into a triceps pushdown.',
  },
  {
    id: 13,
    name: 'Machine Shoulder Press',
    slug: 'machine-shoulder-press',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-shoulder-press'),
    instructions: [
      'Adjust the seat so handles start near shoulder height.',
      'Sit tall with your back against the pad.',
      'Press the handles overhead until arms are nearly straight.',
      'Lower slowly until elbows return near shoulder level.',
    ],
    tips: 'Keep ribs down and avoid arching your lower back.',
  },
  {
    id: 14,
    name: 'Dumbbell Shoulder Press',
    slug: 'dumbbell-shoulder-press',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'dumbbell',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('dumbbell-shoulder-press'),
    instructions: [
      'Sit with back support and dumbbells at shoulder height.',
      'Brace your core and press both dumbbells overhead.',
      'Bring the dumbbells slightly together at the top.',
      'Lower under control to shoulder height.',
    ],
    tips: 'Stop the set if you need to lean back hard to finish reps.',
  },
  {
    id: 15,
    name: 'Dumbbell Lateral Raise',
    slug: 'dumbbell-lateral-raise',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'dumbbell',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('dumbbell-lateral-raise'),
    instructions: [
      'Stand tall with dumbbells at your sides.',
      'Keep elbows softly bent and raise arms out to the sides.',
      'Stop around shoulder height.',
      'Lower slowly without letting the weights swing.',
    ],
    tips: 'Use lighter weight and lead with elbows rather than hands.',
  },
  {
    id: 16,
    name: 'Cable Lateral Raise',
    slug: 'cable-lateral-raise',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-lateral-raise'),
    instructions: [
      'Set a cable pulley low and stand side-on to the stack.',
      'Hold the handle with the outside hand and start across your body.',
      'Raise your arm out to the side until near shoulder height.',
      'Lower slowly back across the body.',
    ],
    tips: 'Stand far enough away to keep cable tension at the bottom.',
  },
  {
    id: 17,
    name: 'Rear Delt Fly',
    slug: 'rear-delt-fly',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('rear-delt-fly'),
    instructions: [
      'Set the reverse fly machine handles at shoulder height.',
      'Sit facing the pad with chest supported.',
      'Open your arms out and back while keeping elbows slightly bent.',
      'Return slowly until hands come forward again.',
    ],
    tips: 'Think about moving from the shoulders, not squeezing with your hands.',
  },
  {
    id: 18,
    name: 'Face Pull',
    slug: 'face-pull',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('face-pull'),
    instructions: [
      'Attach a rope to a high pulley.',
      'Hold the rope with thumbs pointing back and step away from the stack.',
      'Pull the rope toward your face while spreading the ends apart.',
      'Return slowly with arms extended.',
    ],
    tips: 'Keep elbows high and avoid turning the movement into a row.',
  },
  {
    id: 19,
    name: 'Machine Preacher Curl',
    slug: 'machine-preacher-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-preacher-curl'),
    instructions: [
      'Adjust the seat so your upper arms rest firmly on the pad.',
      'Grip the handles with elbows slightly bent at the bottom.',
      'Curl the handles upward while keeping arms on the pad.',
      'Lower slowly until elbows are almost straight.',
    ],
    tips: 'Do not let your shoulders lift off the pad to finish the curl.',
  },
  {
    id: 20,
    name: 'Cable Curl',
    slug: 'cable-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-curl'),
    instructions: [
      'Attach a straight bar or rope to a low pulley.',
      'Stand tall with elbows pinned near your sides.',
      'Curl the handle toward your chest.',
      'Lower slowly until arms are long without leaning back.',
    ],
    tips: 'Keep elbows fixed so the biceps do the work.',
  },
  {
    id: 21,
    name: 'Dumbbell Curl',
    slug: 'dumbbell-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'dumbbell',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('dumbbell-curl'),
    instructions: [
      'Stand with dumbbells at your sides and palms forward.',
      'Curl the weights toward your shoulders.',
      'Squeeze briefly at the top.',
      'Lower slowly until elbows are nearly straight.',
    ],
    tips: 'Avoid swinging your torso to start the rep.',
  },
  {
    id: 22,
    name: 'Hammer Curl',
    slug: 'hammer-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'dumbbell',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('hammer-curl'),
    instructions: [
      'Hold dumbbells with palms facing each other.',
      'Keep elbows close to your sides.',
      'Curl the dumbbells upward without rotating your wrists.',
      'Lower under control to the start.',
    ],
    tips: 'Keep your wrists neutral as if holding two hammers.',
  },
  {
    id: 23,
    name: 'EZ-Bar Curl',
    slug: 'ez-bar-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'barbell',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('ez-bar-curl'),
    instructions: [
      'Hold the EZ-bar with an underhand grip on the angled handles.',
      'Stand tall with elbows close to your torso.',
      'Curl the bar up toward your chest.',
      'Lower slowly until arms are almost straight.',
    ],
    tips: 'Use a controlled tempo instead of leaning back to move the bar.',
  },
  {
    id: 24,
    name: 'Rope Hammer Curl',
    slug: 'rope-hammer-curl',
    muscleGroupId: 4,
    muscleGroupName: 'Biceps',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('rope-hammer-curl'),
    instructions: [
      'Attach a rope to a low pulley.',
      'Hold the rope ends with palms facing each other.',
      'Curl upward while keeping elbows by your sides.',
      'Lower slowly until your arms are extended.',
    ],
    tips: 'Separate the rope ends slightly near the top for a stronger squeeze.',
  },
  {
    id: 25,
    name: 'Triceps Pushdown',
    slug: 'triceps-pushdown',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('triceps-pushdown'),
    instructions: [
      'Attach a straight bar to a high pulley.',
      'Stand close to the stack with elbows tucked at your sides.',
      'Push the bar down until arms are straight.',
      'Return slowly until forearms rise without elbows drifting forward.',
    ],
    tips: 'Only your forearms should move during the rep.',
  },
  {
    id: 26,
    name: 'Rope Overhead Extension',
    slug: 'rope-overhead-extension',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('rope-overhead-extension'),
    instructions: [
      'Attach a rope to a high pulley and face away from the stack.',
      'Hold the rope behind your head with elbows bent.',
      'Extend your elbows until arms reach forward or overhead.',
      'Bend slowly to return to the stretch.',
    ],
    tips: 'Keep elbows aimed forward instead of flaring wide.',
  },
  {
    id: 27,
    name: 'Assisted Dip',
    slug: 'assisted-dip',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('assisted-dip'),
    instructions: [
      'Set the assistance weight and grip the dip handles.',
      'Step onto the platform and start with arms straight.',
      'Lower until elbows bend to about 90 degrees.',
      'Press down through the handles to return to the top.',
    ],
    tips: 'Stay more upright to bias triceps; leaning forward shifts more work to chest.',
  },
  {
    id: 28,
    name: 'Machine Triceps Extension',
    slug: 'machine-triceps-extension',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-triceps-extension'),
    instructions: [
      'Adjust the seat so your upper arms rest on the pad.',
      'Grip the handles with elbows bent.',
      'Extend your elbows to press the handles forward or down.',
      'Return slowly until you feel a triceps stretch.',
    ],
    tips: 'Keep upper arms in contact with the pad throughout the movement.',
  },
  {
    id: 29,
    name: 'Close-Grip Bench Press',
    slug: 'close-grip-bench-press',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('close-grip-bench-press'),
    instructions: [
      'Lie on a bench and grip the bar around shoulder-width.',
      'Unrack with shoulder blades pulled back.',
      'Lower the bar to lower chest with elbows tucked.',
      'Press back up until arms are straight.',
    ],
    tips: 'Do not grip too narrow; shoulder-width is enough to load the triceps.',
  },
  {
    id: 30,
    name: 'Bench Dip',
    slug: 'bench-dip',
    muscleGroupId: 5,
    muscleGroupName: 'Triceps',
    equipment: 'bodyweight',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('bench-dip'),
    instructions: [
      'Sit on a bench and place hands beside your hips.',
      'Walk feet forward so hips move off the bench.',
      'Bend elbows to lower your body.',
      'Press through your hands to return to the top.',
    ],
    tips: 'Keep shoulders down and use a small range if the front of the shoulder feels strained.',
  },
  {
    id: 31,
    name: 'Cable Crunch',
    slug: 'cable-crunch',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-crunch'),
    instructions: [
      'Attach a rope to a high pulley and kneel facing the stack.',
      'Hold the rope beside your head.',
      'Crunch ribs toward hips while rounding your upper back.',
      'Return slowly until your abs stretch.',
    ],
    tips: 'Move through your spine instead of pulling the rope with your arms.',
  },
  {
    id: 32,
    name: 'Ab Crunch Machine',
    slug: 'ab-crunch-machine',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('ab-crunch-machine'),
    instructions: [
      'Adjust the seat and select a light starting weight.',
      'Grip the handles and brace your feet.',
      'Crunch your ribs toward your pelvis.',
      'Return slowly without letting the stack slam.',
    ],
    tips: 'Keep the movement controlled and avoid using your arms to yank the handles.',
  },
  {
    id: 33,
    name: 'Hanging Knee Raise',
    slug: 'hanging-knee-raise',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'bodyweight',
    type: 'isolation',
    difficulty: 'intermediate',
    gifUrl: imagePath('hanging-knee-raise'),
    instructions: [
      'Hang from a pull-up bar or captain chair with shoulders active.',
      'Start with legs straight or slightly bent.',
      'Raise knees toward your chest by curling your pelvis upward.',
      'Lower slowly without swinging.',
    ],
    tips: 'Pause between reps if momentum starts taking over.',
  },
  {
    id: 34,
    name: 'Plank',
    slug: 'plank',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'bodyweight',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('plank'),
    instructions: [
      'Place forearms on the floor with elbows under shoulders.',
      'Step feet back and make a straight line from head to heels.',
      'Brace your abs and glutes.',
      'Hold without letting hips sag or rise.',
    ],
    tips: 'Start with shorter perfect holds instead of long sloppy holds.',
  },
  {
    id: 35,
    name: 'Reverse Crunch',
    slug: 'reverse-crunch',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'bodyweight',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('reverse-crunch'),
    instructions: [
      'Lie on your back with knees bent and feet off the floor.',
      'Press lower back lightly into the floor.',
      'Curl your hips up toward your ribs.',
      'Lower slowly until hips return to the floor.',
    ],
    tips: 'Think about lifting the pelvis, not just swinging the legs.',
  },
  {
    id: 36,
    name: 'Leg Press',
    slug: 'leg-press',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('leg-press'),
    instructions: [
      'Sit in the leg press with feet about shoulder-width on the platform.',
      'Unlock the safeties and lower until knees bend deeply under control.',
      'Press the platform away without locking knees hard.',
      'Re-engage safeties before exiting.',
    ],
    tips: 'Keep your lower back against the pad at the bottom.',
  },
  {
    id: 37,
    name: 'Leg Extension',
    slug: 'leg-extension',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('leg-extension'),
    instructions: [
      'Adjust the back pad so knees line up with the machine pivot.',
      'Place the ankle pad just above your shoes.',
      'Extend knees until legs are nearly straight.',
      'Lower slowly to the starting position.',
    ],
    tips: 'Pause briefly at the top and keep hips down in the seat.',
  },
  {
    id: 38,
    name: 'Hack Squat',
    slug: 'hack-squat',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('hack-squat'),
    instructions: [
      'Place shoulders under the pads and feet on the platform.',
      'Unlock the handles and brace your torso.',
      'Lower until knees bend deeply while heels stay planted.',
      'Drive through the platform to stand back up.',
    ],
    tips: 'Keep knees tracking in the same direction as your toes.',
  },
  {
    id: 39,
    name: 'Smith Machine Squat',
    slug: 'smith-machine-squat',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('smith-machine-squat'),
    instructions: [
      'Set the bar across your upper back and place feet slightly forward.',
      'Unlock the hooks and brace your core.',
      'Squat down under control.',
      'Press through mid-foot to stand and re-rack safely.',
    ],
    tips: 'Use the safety stops and avoid placing feet so far forward that knees barely bend.',
  },
  {
    id: 40,
    name: 'Barbell Back Squat',
    slug: 'barbell-back-squat',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('barbell-back-squat'),
    instructions: [
      'Set the bar across your upper back and grip it firmly.',
      'Stand with feet about shoulder-width and toes slightly out.',
      'Brace and squat until thighs reach at least parallel if comfortable.',
      'Drive up while keeping chest and hips rising together.',
    ],
    tips: 'Use rack safeties and keep knees tracking over toes.',
  },
  {
    id: 41,
    name: 'Goblet Squat',
    slug: 'goblet-squat',
    muscleGroupId: 7,
    muscleGroupName: 'Quads',
    equipment: 'dumbbell',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('goblet-squat'),
    instructions: [
      'Hold one dumbbell vertically against your chest.',
      'Stand with feet slightly wider than hips.',
      'Squat down while keeping the dumbbell close.',
      'Drive through your feet to stand tall.',
    ],
    tips: 'Let elbows travel between knees and keep your chest proud.',
  },
  {
    id: 42,
    name: 'Seated Leg Curl',
    slug: 'seated-leg-curl',
    muscleGroupId: 8,
    muscleGroupName: 'Hamstrings',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('seated-leg-curl'),
    instructions: [
      'Adjust the seat so knees line up with the machine pivot.',
      'Set the ankle pad just above the backs of your shoes.',
      'Curl the pad down and back as far as comfortable.',
      'Return slowly until legs are nearly straight.',
    ],
    tips: 'Keep hips down and avoid lifting off the seat during hard reps.',
  },
  {
    id: 43,
    name: 'Lying Leg Curl',
    slug: 'lying-leg-curl',
    muscleGroupId: 8,
    muscleGroupName: 'Hamstrings',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('lying-leg-curl'),
    instructions: [
      'Lie face down with knees aligned to the machine pivot.',
      'Place the roller just above your heels.',
      'Curl heels toward glutes.',
      'Lower slowly until legs are nearly straight.',
    ],
    tips: 'Keep hips pressed into the pad and control the lowering phase.',
  },
  {
    id: 44,
    name: 'Romanian Deadlift',
    slug: 'romanian-deadlift',
    muscleGroupId: 8,
    muscleGroupName: 'Hamstrings',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('romanian-deadlift'),
    instructions: [
      'Hold the bar at hip height with knees softly bent.',
      'Push hips back while keeping the bar close to your legs.',
      'Lower until you feel a hamstring stretch.',
      'Drive hips forward to stand tall.',
    ],
    tips: 'Stop the descent before your lower back starts rounding.',
  },
  {
    id: 45,
    name: 'Back Extension',
    slug: 'back-extension',
    muscleGroupId: 8,
    muscleGroupName: 'Hamstrings',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('back-extension'),
    instructions: [
      'Set the pad just below your hips on the back extension station.',
      'Cross arms over chest and keep spine neutral.',
      'Lower your torso by hinging at the hips.',
      'Squeeze glutes and hamstrings to return to a straight line.',
    ],
    tips: 'Avoid hyperextending at the top; stop when your body is straight.',
  },
  {
    id: 46,
    name: 'Single-Leg Romanian Deadlift',
    slug: 'single-leg-romanian-deadlift',
    muscleGroupId: 8,
    muscleGroupName: 'Hamstrings',
    equipment: 'dumbbell',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('single-leg-romanian-deadlift'),
    instructions: [
      'Hold one or two dumbbells in front of your thighs.',
      'Shift weight onto one leg with a soft knee.',
      'Hinge forward as the other leg reaches back.',
      'Return to standing by driving the hip forward.',
    ],
    tips: 'Keep hips square to the floor and use a light weight until balance is stable.',
  },
  {
    id: 47,
    name: 'Standing Calf Raise Machine',
    slug: 'standing-calf-raise-machine',
    muscleGroupId: 9,
    muscleGroupName: 'Calves',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('standing-calf-raise-machine'),
    instructions: [
      'Place shoulders under the pads and balls of feet on the platform.',
      'Lower heels for a controlled calf stretch.',
      'Rise onto your toes as high as possible.',
      'Pause briefly, then lower slowly.',
    ],
    tips: 'Use the full stretch and full squeeze instead of bouncing.',
  },
  {
    id: 48,
    name: 'Seated Calf Raise',
    slug: 'seated-calf-raise',
    muscleGroupId: 9,
    muscleGroupName: 'Calves',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('seated-calf-raise'),
    instructions: [
      'Sit with knees under the pad and balls of feet on the platform.',
      'Unlock the safety lever.',
      'Lower heels until calves stretch.',
      'Raise heels high and squeeze before lowering again.',
    ],
    tips: 'Control the bottom stretch; do not let the weight drop.',
  },
  {
    id: 49,
    name: 'Leg Press Calf Raise',
    slug: 'leg-press-calf-raise',
    muscleGroupId: 9,
    muscleGroupName: 'Calves',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('leg-press-calf-raise'),
    instructions: [
      'Sit in the leg press and place balls of feet low on the platform.',
      'Keep knees almost straight but not locked.',
      'Let heels drop to stretch calves.',
      'Press through toes to raise the platform slightly.',
    ],
    tips: 'Use a controlled weight and keep the safety handles ready.',
  },
  {
    id: 50,
    name: 'Single-Leg Calf Raise',
    slug: 'single-leg-calf-raise',
    muscleGroupId: 9,
    muscleGroupName: 'Calves',
    equipment: 'bodyweight',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('single-leg-calf-raise'),
    instructions: [
      'Stand on one foot near a stable support.',
      'Lower your heel toward the floor if standing on a step.',
      'Rise onto your toes as high as possible.',
      'Lower slowly and repeat before switching sides.',
    ],
    tips: 'Hold support lightly for balance, not to pull yourself up.',
  },
  {
    id: 51,
    name: 'Hip Thrust Machine',
    slug: 'hip-thrust-machine',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('hip-thrust-machine'),
    instructions: [
      'Set your upper back against the pad and strap or pad across your hips.',
      'Plant feet about hip-width apart.',
      'Drive hips upward until torso and thighs form a straight line.',
      'Lower under control until hips bend again.',
    ],
    tips: 'Keep chin tucked and finish by squeezing glutes, not arching your back.',
  },
  {
    id: 52,
    name: 'Barbell Hip Thrust',
    slug: 'barbell-hip-thrust',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'barbell',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('barbell-hip-thrust'),
    instructions: [
      'Sit with upper back against a bench and barbell over your hips.',
      'Plant feet flat and brace your core.',
      'Drive hips up until body forms a straight line from shoulders to knees.',
      'Lower slowly back toward the floor.',
    ],
    tips: 'Use a bar pad and keep shins nearly vertical at the top.',
  },
  {
    id: 53,
    name: 'Cable Glute Kickback',
    slug: 'cable-glute-kickback',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'cable',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-glute-kickback'),
    instructions: [
      'Attach an ankle strap to a low pulley.',
      'Hold the machine for balance and lean forward slightly.',
      'Drive the working leg back by squeezing the glute.',
      'Return slowly without letting the stack slam.',
    ],
    tips: 'Keep hips square and avoid swinging your lower back.',
  },
  {
    id: 54,
    name: 'Glute Bridge',
    slug: 'glute-bridge',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'bodyweight',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('glute-bridge'),
    instructions: [
      'Lie on your back with knees bent and feet flat.',
      'Brace your core and press through your heels.',
      'Lift hips until body forms a straight line from shoulders to knees.',
      'Lower slowly to the floor.',
    ],
    tips: 'Pause at the top and squeeze glutes without over-arching your back.',
  },
  {
    id: 55,
    name: 'Smith Machine Lunge',
    slug: 'smith-machine-lunge',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'intermediate',
    gifUrl: imagePath('smith-machine-lunge'),
    instructions: [
      'Set the smith bar across your upper back.',
      'Step one foot forward and the other back into a split stance.',
      'Lower until both knees bend under control.',
      'Drive through the front foot to return to the top.',
    ],
    tips: 'A slightly longer stride shifts more work to the glutes.',
  },
  {
    id: 56,
    name: 'Hip Abductor Machine',
    slug: 'hip-abductor-machine',
    muscleGroupId: 10,
    muscleGroupName: 'Glutes',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('hip-abductor-machine'),
    instructions: [
      'Sit in the abductor machine with knees against the pads.',
      'Hold the handles and keep torso stable.',
      'Press knees outward against the pads.',
      'Return slowly until the weight nearly rests.',
    ],
    tips: 'Use a controlled range and avoid bouncing the pads open.',
  },
  {
    id: 57,
    name: 'Cable Wood Chop',
    slug: 'cable-wood-chop',
    muscleGroupId: 6,
    muscleGroupName: 'Abs',
    equipment: 'cable',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('cable-wood-chop'),
    instructions: [
      'Set a cable pulley high and stand side-on to the stack.',
      'Hold the handle with both hands near the high shoulder.',
      'Rotate and pull the handle diagonally across your body.',
      'Return slowly to the start and repeat before switching sides.',
    ],
    tips: 'Turn through your torso and hips instead of pulling only with your arms.',
  },
  {
    id: 58,
    name: 'Machine Row',
    slug: 'machine-row',
    muscleGroupId: 2,
    muscleGroupName: 'Back',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-row'),
    instructions: [
      'Adjust the seat so handles line up around lower chest.',
      'Brace your chest against the pad if the machine has one.',
      'Pull handles toward your ribs while keeping shoulders down.',
      'Return slowly until arms are long.',
    ],
    tips: 'Avoid shrugging at the top of the pull.',
  },
  {
    id: 59,
    name: 'Machine Incline Chest Press',
    slug: 'machine-incline-chest-press',
    muscleGroupId: 1,
    muscleGroupName: 'Chest',
    equipment: 'machine',
    type: 'compound',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-incline-chest-press'),
    instructions: [
      'Adjust the seat so handles start beside your upper chest.',
      'Keep shoulder blades against the pad and feet flat.',
      'Press handles upward and forward.',
      'Lower slowly until you feel a mild upper-chest stretch.',
    ],
    tips: 'Keep elbows slightly below shoulder height to avoid shoulder irritation.',
  },
  {
    id: 60,
    name: 'Machine Lateral Raise',
    slug: 'machine-lateral-raise',
    muscleGroupId: 3,
    muscleGroupName: 'Shoulders',
    equipment: 'machine',
    type: 'isolation',
    difficulty: 'beginner',
    gifUrl: imagePath('machine-lateral-raise'),
    instructions: [
      'Adjust the seat so shoulder joints line up with the machine axis.',
      'Place arms against the pads with elbows bent.',
      'Raise the pads outward until arms approach shoulder height.',
      'Lower slowly to the starting position.',
    ],
    tips: 'Keep traps relaxed and let the side delts lift the pads.',
  },
]
```

- [ ] **Step 2: Replace inline mock exercises with the catalog import**

Modify `frontend/src/data/mockData.ts` so it imports and re-exports the catalog:

```ts
import type { MuscleGroup } from '../types/shared'
import { exerciseCatalog } from './exerciseCatalog'

export const mockMuscleGroups: MuscleGroup[] = [
  { id: 1, name: 'Chest', slug: 'chest', bodyMapZone: 'chest' },
  { id: 2, name: 'Back', slug: 'back', bodyMapZone: 'back' },
  { id: 3, name: 'Shoulders', slug: 'shoulders', bodyMapZone: 'shoulders' },
  { id: 4, name: 'Biceps', slug: 'biceps', bodyMapZone: 'biceps' },
  { id: 5, name: 'Triceps', slug: 'triceps', bodyMapZone: 'triceps' },
  { id: 6, name: 'Abs', slug: 'abs', bodyMapZone: 'abs' },
  { id: 7, name: 'Quads', slug: 'quads', bodyMapZone: 'quads' },
  { id: 8, name: 'Hamstrings', slug: 'hamstrings', bodyMapZone: 'hamstrings' },
  { id: 9, name: 'Calves', slug: 'calves', bodyMapZone: 'calves' },
  { id: 10, name: 'Glutes', slug: 'glutes', bodyMapZone: 'glutes' },
]

export const mockExercises = exerciseCatalog
```

- [ ] **Step 3: Run frontend type/build verification**

Run:

```bash
cd frontend
npm run build
```

Expected: `vue-tsc -b && vite build` completes without TypeScript errors.

- [ ] **Step 4: Commit catalog data**

```bash
git add frontend/src/data/exerciseCatalog.ts frontend/src/data/mockData.ts
git commit -m "Expand exercise catalog data"
```

### Task 2: Add Local Media Fallback Handling

**Files:**
- Modify: `frontend/src/components/ExerciseCard.vue`
- Modify: `frontend/src/views/ExerciseDetail.vue`

- [ ] **Step 1: Add image fallback behavior to exercise cards**

In `frontend/src/components/ExerciseCard.vue`, import `ref` and add a fallback source. Replace the current `<script setup>` with:

```ts
import { ref } from 'vue'
import type { ExerciseSummary } from '../types/shared'

defineProps<{
  exercise: ExerciseSummary
}>()

const fallbackImage = '/images/exercises/fallback.webp'
const imageFailed = ref(false)
```

Update the card `<img>` to:

```vue
<img
  :src="imageFailed ? fallbackImage : exercise.gifUrl"
  :alt="exercise.name"
  class="w-full h-full object-cover group-hover:scale-105 transition-transform duration-300"
  loading="lazy"
  @error="imageFailed = true"
/>
```

- [ ] **Step 2: Add image fallback behavior to detail hero**

In `frontend/src/views/ExerciseDetail.vue`, import `computed` in the existing Vue import and add image fallback state:

```ts
import { computed, ref, onMounted, watch } from 'vue'
```

Add below `const exercise = ref<Exercise | null>(null)`:

```ts
const imageFailed = ref(false)
const fallbackImage = '/images/exercises/fallback.webp'
const heroImage = computed(() => {
  if (!exercise.value || imageFailed.value) return fallbackImage
  return exercise.value.gifUrl
})
```

In `loadExercise()`, reset image error state before fetching:

```ts
imageFailed.value = false
```

Update the hero `<img>` to:

```vue
<img
  :src="heroImage"
  :alt="exercise.name"
  class="w-full h-56 object-cover"
  @error="imageFailed = true"
/>
```

- [ ] **Step 3: Run frontend build verification**

Run:

```bash
cd frontend
npm run build
```

Expected: build completes with no Vue or TypeScript errors.

- [ ] **Step 4: Commit fallback UI**

```bash
git add frontend/src/components/ExerciseCard.vue frontend/src/views/ExerciseDetail.vue
git commit -m "Add exercise media fallback handling"
```

### Task 3: Generate And Store Exercise Images

**Files:**
- Create: `frontend/public/images/exercises/*.webp`

- [ ] **Step 1: Generate the fallback image**

Use the built-in image generation tool with this prompt:

```text
Use case: scientific-educational
Asset type: fallback image for a mobile fitness exercise catalog
Primary request: Create a clean instructional 3D-style gym scene with neutral exercise equipment silhouettes, no person, no text.
Scene/backdrop: modern gym studio with dark neutral background and soft teal/violet accent lighting.
Subject: generic gym equipment arrangement, visually simple and not tied to one exercise.
Style: polished 3D render, educational fitness app asset, high contrast, no logos, no watermark.
Composition: 4:3 landscape, centered subject, generous safe area, works as a small thumbnail and a hero image.
Avoid: embedded text, brand logos, medical diagrams, clutter, photorealistic faces.
```

Save the selected output as:

```text
frontend/public/images/exercises/fallback.webp
```

- [ ] **Step 2: Generate one image per exercise slug**

For each exercise in `frontend/src/data/exerciseCatalog.ts`, use this prompt template:

```text
Use case: scientific-educational
Asset type: exercise demonstration image for a mobile fitness app
Primary request: Create a clean instructional 3D-style render of [EXERCISE NAME].
Scene/backdrop: modern neutral gym or studio setting, with only the equipment needed for the movement.
Subject: athletic adult figure demonstrating the correct setup or strongest mid-rep position for [EXERCISE NAME].
Muscle highlight: subtly highlight the primary target muscle group, [MUSCLE GROUP], using a violet/teal educational overlay integrated into the render.
Style: polished 3D fitness instruction render, realistic proportions, clear form, no embedded text, no logos, no watermark.
Composition: 4:3 landscape, full body or relevant body region visible, equipment visible, centered subject, enough padding for mobile thumbnail cropping.
Safety/form emphasis: show neutral spine and controlled posture appropriate to the movement.
Avoid: exaggerated bodybuilding proportions, sexualized posing, unsafe form, cluttered gym background, readable text, brand marks.
```

Save each selected output as:

```text
frontend/public/images/exercises/<exercise-slug>.webp
```

- [ ] **Step 3: Verify every catalog image exists**

Run:

```bash
cd frontend
node -e "import('./src/data/exerciseCatalog.ts').catch(() => process.exit(0))"
```

If direct TypeScript import is not supported by Node, run this shell check instead:

```bash
cd frontend
for slug in $(grep \"slug:\" src/data/exerciseCatalog.ts | sed \"s/.*slug: '\\([^']*\\)'.*/\\1/\"); do test -f \"public/images/exercises/$slug.webp\" || echo \"missing $slug\"; done
test -f public/images/exercises/fallback.webp || echo \"missing fallback\"
```

Expected: no `missing ...` lines.

- [ ] **Step 4: Run frontend build verification**

Run:

```bash
cd frontend
npm run build
```

Expected: build completes and copies static assets into `dist/images/exercises/`.

- [ ] **Step 5: Commit generated images**

```bash
git add frontend/public/images/exercises
git commit -m "Add generated exercise media assets"
```

### Task 4: Mirror Catalog In Backend Seed SQL

**Files:**
- Modify: `backend/migrations/002_seed_data.sql`

- [ ] **Step 1: Replace exercise seed values**

Rewrite `backend/migrations/002_seed_data.sql` so it keeps the existing `muscle_groups` insert and replaces the `exercises` insert with all 60 exercises from `frontend/src/data/exerciseCatalog.ts`.

For each exercise, use:

```sql
('Machine Chest Press', 'machine-chest-press', 1, 'machine', 'compound', 'beginner',
 '/images/exercises/machine-chest-press.webp',
 '["Adjust the seat so the handles line up with mid-chest.","Place your feet flat and keep your shoulder blades against the pad.","Press the handles forward until your arms are nearly straight.","Return slowly until your elbows are just behind your torso."]',
 'Keep wrists stacked over elbows and avoid shrugging as you press.')
```

Repeat for every catalog entry, preserving:

- name
- slug
- muscle group id
- equipment
- type
- difficulty
- local `gif_url`
- JSON array of instruction strings
- tip string

- [ ] **Step 2: Validate seed data has 60 exercise rows**

Run:

```bash
rg -c "^    \\(" backend/migrations/002_seed_data.sql
```

Expected: `70` if counting 10 muscle groups plus 60 exercises, or verify manually that the exercise insert contains 60 rows. If formatting differs, use:

```bash
rg "'/images/exercises/.*\\.webp'" backend/migrations/002_seed_data.sql | wc -l
```

Expected: `60`.

- [ ] **Step 3: Run backend build verification**

Run:

```bash
cd backend
go test ./...
```

Expected: all packages report pass or no test files, with no compile errors.

- [ ] **Step 4: Commit seed data**

```bash
git add backend/migrations/002_seed_data.sql
git commit -m "Expand backend exercise seed data"
```

### Task 5: Final Verification And Local App Smoke Test

**Files:**
- No planned source modifications unless verification finds a defect.

- [ ] **Step 1: Verify frontend build**

Run:

```bash
cd frontend
npm run build
```

Expected: build succeeds.

- [ ] **Step 2: Verify backend build**

Run:

```bash
cd backend
go test ./...
```

Expected: build succeeds.

- [ ] **Step 3: Verify catalog counts by muscle group**

Run:

```bash
cd frontend
for muscle in Chest Back Shoulders Biceps Triceps Abs Quads Hamstrings Calves Glutes; do printf "%-12s " "$muscle"; rg "muscleGroupName: '$muscle'" src/data/exerciseCatalog.ts | wc -l; done
```

Expected output should total 60 and every muscle group should have at least 4 exercises.

- [ ] **Step 4: Start the frontend dev server**

Run:

```bash
cd frontend
npm run dev
```

Expected: Vite prints a local URL, typically `http://localhost:5173/`.

- [ ] **Step 5: Manual smoke test**

In the browser:

- Open the muscle group screen and confirm counts are nonzero.
- Open Catalog and confirm about 60 cards render.
- Filter by `Machine` and confirm machine entries appear.
- Search `leg` and confirm leg press, leg extension, and leg curl entries appear.
- Open `Machine Chest Press`, `Lat Pulldown`, `Leg Press`, and `Hip Thrust Machine` detail pages.
- Confirm each detail page shows a local image and instruction list.

- [ ] **Step 6: Commit any smoke-test fixes**

If fixes were needed:

```bash
git add <changed-files>
git commit -m "Fix catalog media smoke test issues"
```

If no fixes were needed, do not create a commit.

---

## Self-Review Notes

Spec coverage:

- Machine-heavy 60-exercise catalog: Task 1.
- Local generated instructional image paths: Tasks 1 and 3.
- Preserve existing model and `gifUrl`: Task 1.
- Frontend cards/detail media behavior: Task 2.
- Backend seed parity: Task 4.
- Verification: Task 5.

Placeholder scan:

- No `TBD` or `TODO` placeholders.
- The image prompt template intentionally uses `[EXERCISE NAME]` and `[MUSCLE GROUP]` as per-asset substitutions during generation.

Type consistency:

- Uses existing `Exercise` and `ExerciseSummary` types.
- Uses existing `gifUrl` property and existing equipment/difficulty string values.
