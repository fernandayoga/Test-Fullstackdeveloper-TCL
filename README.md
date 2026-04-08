# Task Manager API

A simple Task Manager REST API built with Go and Fiber.

## How to Run

1. Make sure Go is installed on your machine
2. Clone this repository
3. Navigate to the project directory
4. Run the application:

```bash
go run main.go
```

The server will start at `http://localhost:3000`

## Endpoints

| Method | URL | Description |
|--------|-----|-------------|
| GET | /tasks | Get all tasks |
| GET | /tasks/:id | Get task by ID |
| POST | /tasks | Create new task |
| PATCH | /tasks/:id | Update task |
| DELETE | /tasks/:id | Delete task |

## Issues Found & Fixes

### Bug 1 — GetTask: Wrong status code when task not found
- **Problem:** Returned `200 OK` when task was not found
- **Fix:** Changed to `404 Not Found`

### Bug 2 — GetTask: Error parsing ID was ignored
- **Problem:** `strconv.Atoi` error was ignored using `_`, invalid ID like `/tasks/abc` would silently become `0`
- **Fix:** Added error handling, returns `400 Bad Request` with message `"invalid id"`

### Bug 3 — CreateTask: No input validation
- **Problem:** Task could be created with empty title
- **Fix:** Added validation, returns `400 Bad Request` with message `"title is required"`

### Bug 4 — CreateTask: Wrong status code
- **Problem:** Returned `200 OK` after creating a task
- **Fix:** Changed to `201 Created`

### Bug 5 — DeleteTask: No validation and no existence check
- **Problem:** ID parsing error was ignored, and delete always returned `"deleted"` even if task didn't exist
- **Fix:** Added ID parsing error handling and existence check before deleting, returns `404` if task not found

### Bug 6 — GetTaskByID: Returned pointer to loop variable
- **Problem:** `return &t` returns a pointer to a loop-local copy, not the actual element
- **Fix:** Changed to `return &Tasks[i]` to return pointer to the actual element in the slice

## Improvement Added

### New Endpoint: PATCH /tasks/:id — Update Task
Added a new endpoint to update an existing task's title and/or done status.

**Request Body:**
```json
{
  "title": "Updated Title",
  "done": true
}
```

**Behavior:**
- If `title` is provided, it will be updated
- If `title` is empty, the existing title is kept
- `done` status will always be updated
- Returns `404` if task not found
- Returns `400` if ID is invalid
