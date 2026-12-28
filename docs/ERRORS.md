# Mistakes and fixes

Read this before starting work. Add an entry whenever something goes wrong, so it happens once.
This is for people and agents building slyde. The app's own error log is separate (`CONTRACT.md`, section 9).

Newest first. Copy this form:

```
## YYYY-MM-DD: short title
- **Who:** lead, core, system, typing or screens
- **What happened:**
- **Cause:**
- **Fix:**
- **Next time:**
```

If the same mistake happens again, do not add a second entry. Improve the "Next time" line of the first one.

---

## 2026-12-28: curl is blocked in this environment
- **Who:** lead
- **What happened:** `curl` commands to look up library versions returned a "blocked" message.
- **Cause:** the context-mode plugin on this machine stops `curl` and `wget` in the shell.
- **Fix:** fetched through the plugin's `ctx_execute` tool with a small script.
- **Next time:** go straight to `ctx_execute`. Go module downloads (`go get`) work as normal.
