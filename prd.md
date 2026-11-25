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

## 3. Core Features

### Commands

A command applies to the word(s) before it, then disappears from the output.

| Command | What it does | Example |
|---|---|---|
| `(up)` | Converts the previous word to uppercase | `go (up)` → `GO` |
| `(low)` | Converts the previous word to lowercase | `SHOUTING (low)` → `shouting` |
| `(cap)` | Capitalizes the previous word | `bridge (cap)` → `Bridge` |
| `(hex)` | Converts the previous word from hexadecimal to decimal | `1E (hex)` → `30` |
| `(bin)` | Converts the previous word from binary to decimal | `10 (bin)` → `2` |
| `(up, N)` `(low, N)` `(cap, N)` | Applies the conversion to the previous N words | `so exciting (up, 2)` → `SO EXCITING` |

### Formatting rules

| Rule | What it does | Example |
|---|---|---|
| Punctuation `. , ! ? : ;` | Attached to the previous word, followed by one space | `there ,and` → `there, and` |
| Punctuation groups `...` `!?` | Kept together, attached to the previous word | `thinking ... You` → `thinking... You` |
| Quotes `'` | Placed right next to the words between them, without spaces | `' awesome '` → `'awesome'` |
| `a` → `an` | Replaces `a` with `an` if the next word starts with a vowel or `h` | `A amazing rock` → `An amazing rock` |
