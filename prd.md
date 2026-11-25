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

## 4. Goals / Non-Goals

### Goals
* Apply all commands and formatting rules from Core Feautures as the subject defines them.
* Produce an output file that contains no commands.
* Handle wrong usage and file problems with clear error messages (see CLI Contract).

### Non-Goals
* Sound-based `a`/`an` (e.g. `a user`): it would require a mini dictionary of exceptions, which adds complexity for little benefit. The subject defines a letter-based rule, and we follow it.
* Validating the number before `(hex)` / `(bin)`: the subject guarantees the word is always a valid number.

### Decisions

| Case | Decision | Why |
|---|---|---|
| `a Apple` | becomes `an Apple` | The vowel check ignores upper/lower case |
| `A amazing` | becomes `An amazing` | The capital letter of `A` is kept |
| Output file already exists | Error, file is not changed | Protects the user from losing an existing file by mistake |
| Input file is empty | Error | There is nothing to correct, and it is most likely a mistake by the user |




## 8. Risks / Open Questions

* Should `a`/`an` follow the subject's letter-based rule (`an user`) or the real pronunciation rule (`a user`)? Asked the instructor, waiting for an answer.