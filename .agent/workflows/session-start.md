---
description: Start a new development session — orient to current state, next steps
---

## Session Start Workflow

// turbo
1. Read the current implementation state:
```bash
cat PROGRESS.md
```

2. Confirm understanding to the user:
   - "Last completed: [X]"
   - "Currently in progress: [Y]"
   - "Next exact step: [Z]"
   - "Shall I continue or do you have a different task?"

3. Only proceed after the user confirms.

4. After completing work, update PROGRESS.md:
   - Move completed items to ✅ Completed section
   - Update 🔄 In Progress
   - Write exact next steps (function names, not vague descriptions)
   - Add session log entry (Date | AI | Work Done | Files Modified)
