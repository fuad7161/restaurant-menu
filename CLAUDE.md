# Bosho

QR table ordering app (Go + htmx). See `README.md` for setup and layout.

## Presentation stays in step with the code

`docs/presentation/FEATURES.md` (feature list), `~/Bosho/files/pitch/DECK.md` (slide outline) and `docs/feature-guide.md` (features by role and workflows) must always describe the code as it is.
Everything that isn't code (posters, videos, the Facebook page kit, outreach, the pitch deck `DECK.md`, `qr-table-ordering-plan.md` and `global-qr-ordering-research.md`) lives in `~/Bosho/files/`, outside this repo, and is copied to Google Drive with `~/Bosho/upload.sh`: keep it up to date, and put new non-code material there too. Passwords and keys go in `~/.config/bosho/`, never there or in this repo. GitHub holds the code.
After any change that adds, removes or changes what a guest, staff member or owner can do, or changes the stack or deploy, run the `presentation-sync` skill before finishing the task.
