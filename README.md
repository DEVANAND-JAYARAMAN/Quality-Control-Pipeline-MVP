# Quality Control Pipeline MVP

A minimal but realistic prototype that simulates a quality control processing pipeline.

## Tech Stack

- Backend: Go 1.24+, Echo, in-memory storage
- Frontend: React + Vite, functional components, hooks, plain CSS

## Folder Structure

```text
quality-control-pipeline-mvp/
├── backend/
│   ├── go.mod
│   ├── main.go
│   ├── models/
│   │   └── task.go
│   ├── routes/
│   │   └── routes.go
│   └── services/
│       └── pipeline.go
├── frontend/
│   ├── components/
│   │   ├── StatsCards.jsx
│   │   └── TaskTable.jsx
│   ├── src/
│   │   ├── App.jsx
│   │   ├── main.jsx
│   │   └── styles.css
│   ├── index.html
│   ├── package.json
│   └── vite.config.js
└── README.md
```

## Backend Behavior

- `POST /generate`
  - Generates tasks (defaults to 100 if no valid count is passed).
- `POST /start`
  - Starts 3 operators and 2 reviewers (goroutines).
- `GET /tasks`
  - Returns all tasks.
- `POST /review-percentage`
  - Updates review percentage. Allowed values: 5, 10, 20, 30.
- `GET /stats`
  - Returns dashboard counts and current review percentage.

### Worker Simulation

- Operators continuously pick the next `PENDING` task.
- Operators mark task as `PROCESSING`, sleep 1-5 seconds, then complete it.
- Sampling happens at completion time:
  - If selected by random check, task becomes `IN_REVIEW`.
  - Otherwise task becomes `REVIEWED` directly.
- Reviewers continuously pick `IN_REVIEW` tasks, sleep 2-6 seconds, then mark `REVIEWED`.

## Frontend Behavior

- Buttons for generating tasks and starting workers.
- Number input for review percentage updates (5, 10, 20, 30).
- Dashboard cards for totals and statuses.
- Task table with: Task ID, Status, Operator, Reviewer.
- Auto-refresh every 2 seconds for tasks and stats.

## Design Decisions

- Sampling occurs at task completion so dynamic percentage changes affect only future completions.
- Randomized review selection uses `math/rand` for simple simulation behavior.
- Review percentage is dynamic and can change while work is running.
- Existing `IN_REVIEW` tasks are preserved when percentage changes.

## Tradeoffs

- In-memory storage keeps the implementation simple and easy to demo.
- Data resets when backend restarts.
- Suitable for demonstration only.
- Production systems could use queue/stream components like Kafka, Redis Streams, RabbitMQ, AWS SQS, or Pub/Sub.

## Run Commands

### Backend

```bash
cd backend
go mod tidy
go run main.go
```

Backend runs at `http://localhost:8080`.

### Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs at the Vite URL (usually `http://localhost:5173`).

## Quick Usage Flow

1. Open frontend.
2. Click **Generate 100 Tasks**.
3. Click **Start Workers**.
4. Change review percentage while tasks are processing.
5. Watch dashboard and table update automatically.
