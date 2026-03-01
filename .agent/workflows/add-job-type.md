---
description: How to add a new job type end-to-end (processor + queue + API + UI)
---

## Add New Job Type Workflow

Replace `{type}` with the new job type name (e.g. `trim`, `watermark`).

1. **Define options struct** in `internal/job/options.go`
   - Add `{Type}Options` struct with JSON tags
   - Add `Default{Type}Options()` function

2. **Add constants** in `internal/job/model.go`
   - Add `JobType{Type} JobType = "{type}"`
   - Update `ValidJobTypes` set if it exists
   - Update any exhaustive switch statements

3. **Create processor** at `internal/processor/{type}.go`
   - Implement the `Processor` interface
   - Use standard tmpDir + ffmpeg subprocess pattern from docs/API.md §2.5

4. **Add NATS subject** — update `internal/queue/publisher.go` if subjects are enumerated

5. **Wire in mudra** — add case to `cmd/mudra/main.go` processor selector switch

6. **Add docker-compose service** — `mudra-{type}` with `WORKER_TYPE={type}`

7. **Update API validation** in `internal/api/handlers.go` — accept new `job_type` value

8. **Update UI** — add option to `JobSubmitForm.tsx` dropdown

9. **Update docs** — add new type to `docs/API.md` §2 with ffmpeg command + options table

10. Verify:
```bash
go build ./... && golangci-lint run ./... && go test ./...
docker compose build mudra-{type}
```
