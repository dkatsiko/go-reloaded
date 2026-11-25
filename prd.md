# PRD

## 1. Problem Statment

The input text contains hidden commands (`(up)`, `(low)`, `(hex)`) and grammar
mistakes (`a orange` instead of `an orange`, `there ,and`), so it cannot be used as it is.

The program reads the text, finds the grammar mistakes and the hidden commands,
corrects the mistakes and executes the commands. Then it creates a new file.
The user sees only the corrected text, without the commands (`1E (hex)` → `30`).

## 2. CLI Contract

`go run . <input_file> <output_file>`

Example: `go run . sample.txt result.txt`

- `input_file`: text containing grammar errors and hidden commands.
- `output_file`: the corrected text, with commands applied and removed.

| Case | Behavior |
|---|---|
| All correct | Creates the output file with the corrected text. Prints nothing |
| Wrong number of arguments | Prints `Error: expected 2 arguments` and the usage line, exits with code 1 |
| Input file does not exist | Prints `Error: input file "<name>" does not exist`, exits with code 1 |
| Output file already exists | Prints `Error: output file "<name>" already exists`, exits with code 1, the file is not changed |
| Output file cannot be created | Prints `Error: cannot create output file "<name>"`, exits with code 1 |
| Input file is empty | Prints `Error: input file "<name>" is empty`, exits with code 1 |
