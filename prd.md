# PRD
## 1. Problem Statment


The input text contains hidden commands (`(up)`, `(low)`, `(hex)`) and grammar
mistakes (`a orange` instead of `an orange`, `there ,and`), so it cannot be used as it is.

The program reads the text, finds the grammar mistakes and the hidden commands,
corrects the mistakes and executes the commands. Then it creates a new file.
The user sees only the corrected text, without the commands (`1E (hex)` → `30`).

## 2. CLI Contract 
