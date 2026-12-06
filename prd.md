# PRD

## 1. Problem Statement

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
| Input file does not exist | Prints `Error: input file <name> does not exist`, exits with code 1 |
| Output file already exists | Prints `Error: output file <name> already exists`, exits with code 1, the file is not changed |
| Output file cannot be created | Prints `Error: cannot create output file <name>`, exits with code 1 |
| Input file is empty | Prints `Error: input file <name> is empty`, exits with code 1 |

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
| `a` → `an` | Replaces `a` with `an` if the next word starts with `a`, `e`, `i` or `o`. For words starting with `u` or `h`, a small dictionary of exceptions decides | `A amazing rock` → `An amazing rock` |

## 4. Goals / Non-Goals

### Goals
* Apply all commands and formatting rules from Core Features as the subject defines them.
* Produce an output file that contains no commands.
* Handle wrong usage and file problems with clear error messages (see CLI Contract).
* Handle `a`/`an` for words starting with `u` and `h` using a small dictionary of exceptions (e.g. `a user`, `an hour`).

### Non-Goals
* Validating the number before `(hex)` / `(bin)`: the subject guarantees the word is always a valid number. If it is not, the word stays unchanged (see Decisions).
* Very large files (e.g. multiple gigabytes): the whole file is read into memory, so the tool assumes small text files (under about 10 MB).
* Words that are not in the small dictionary follow the letter rule, so some of them
  will be wrong (for example `a unicorn` becomes `an unicorn`). We accept this because the subject defines a simple letter rule, and a complete dictionary of English word sounds would add a lot of complexity for little benefit.

### Decisions

| Case | Decision | Why |
|---|---|---|
| `a Apple` | becomes `an Apple` | The vowel check ignores upper/lower case |
| `A amazing` | becomes `An amazing` | The capital letter of `A` is kept |
| Output file already exists | Error, file is not changed | Protects the user from losing an existing file by mistake |
| Input file is empty | Error | There is nothing to correct, and it is most likely a mistake by the user |
| Input with several lines | Each line is processed separately, and line breaks are kept | Tags and punctuation never reach across lines, and the output keeps the same structure as the input |
| `(up) hello` (command with no word before it) | The command is ignored and removed: `hello` | There is no word to change. The output must contain no commands |
| `(up, 5)` with only 2 words before it | Changes the 2 words that exist | Same rule as above: change only the words that exist |
| `(up, 2 weather` (no closing parenthesis) | The command is ignored and the text stays as it is | Without `)` it is not a command, so it is treated as normal text |
| `άλφα (cap)` (a letter outside the English alphabet) | The first letter becomes uppercase and the rest lowercase, for any alphabet | A letter can have more than 1 byte (e.g. `ά` = 2 bytes), so the word is converted to runes first and then back to a string |
| `(up, abc)` (the value is not a number) | The command is ignored and the text stays as it is | A command with a value that is not a number is not valid, so it is treated as normal text |
| `ZZ (hex)` or `102 (bin)` (the word is not a valid number) | The word stays unchanged and the command is removed | The command itself is valid, so it is executed and removed; the word cannot be converted, so it is left as it is |
| `don't` (apostrophe inside a word) | It is not treated as a quote and stays unchanged | An apostrophe has a letter on both sides, while a quote does not |

## 5. Acceptance Criteria

### Rule examples

| Rule | Input | Expected output |
|---|---|---|
| `(hex)` | `1E (hex) files were added` | `30 files were added` |
| `(bin)` | `It has been 10 (bin) years` | `It has been 2 years` |
| `(up)` | `Ready, set, go (up) !` | `Ready, set, GO!` |
| `(low)` | `I should stop SHOUTING (low)` | `I should stop shouting` |
| `(cap)` | `Welcome to the Brooklyn bridge (cap)` | `Welcome to the Brooklyn Bridge` |
| `(up, N)` | `This is so exciting (up, 2)` | `This is SO EXCITING` |
| Punctuation | `I was sitting over there ,and then BAMM !!` | `I was sitting over there, and then BAMM!!` |
| Punctuation groups | `I was thinking ... You were right` | `I was thinking... You were right` |
| Quotes | `I am exactly how they describe me: ' awesome '` | `I am exactly how they describe me: 'awesome'` |
| `a` → `an` | `There it was. A amazing rock!` | `There it was. An amazing rock!` |

A test passes if the output file matches the expected output exactly, character by character.

### End-to-end examples (from the subject)

| # | Input | Expected output |
|---|---|---|
| 1 | `Simply add 42 (hex) and 10 (bin) and you will see the result is 68.` | `Simply add 66 and 2 and you will see the result is 68.` |
| 2 | `There is no greater agony than bearing a untold story inside you.` | `There is no greater agony than bearing an untold story inside you.` |
| 3 | `Punctuation tests are ... kinda boring ,what do you think ?` | `Punctuation tests are... kinda boring, what do you think?` |
| 4 | `it (cap) was the best of times, it was the worst of times (up) , it was the age of wisdom, it was the age of foolishness (cap, 6) , it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, IT WAS THE (low, 3) winter of despair.` | `It was the best of times, it was the worst of TIMES, it was the age of wisdom, It Was The Age Of Foolishness, it was the epoch of belief, it was the epoch of incredulity, it was the season of Light, it was the season of darkness, it was the spring of hope, it was the winter of despair.` |

## 6. Architecture

I choose: Pipeline

### Because:
- The text goes through the rules one stage at a time, so I can build and test one rule at a time.
- After each stage I can look at the intermediate text and see where a bug appears.

### Tradeoffs we accept:
- The text is processed several times (once per stage), so it does more work than a single-pass FSM. I accept this because the input files are small (see Non-Goals).
- A pipeline has no built-in memory of where it is. For quotes, that stage keeps a small variable that remembers whether we are inside or outside quotes.
- Numbers and casing share one tags stage, because both change the previous word and use the same loop.

### Sketch

```
input file → [os.Args] → [check files] → [read input file] → [split lines] → [tokenize] → [tags: numbers + casing] → [a/an] → [punctuation] → [quotes] → [connect lines] → [export] → output file
```
- `os.Args`: wrong number of arguments is an error.
- `check files`: the input file exists, the output file does not exist yet.
- `read input file`: reads the text; an empty file is an error.
- `split lines`: the text is split into lines and each line is processed separately, so a command only affects words in its own line and the line breaks are kept.
- `tags`: applies `(hex)`, `(bin)`, `(up)`, `(low)`, `(cap)` and the `(..., N)` versions to the words before them, then removes the commands.
- `a/an`: replaces `a` with `an` before vowels, using a small dictionary for words starting with `u` or `h`.
- `quotes`: remembers if we are inside quotes (`inQuote` is true) or outside (false), so it can attach each quote to the words next to it.
- `connect lines`: joins the lines back together with `strings.Join` and `"\n"`.
- `export`: writes the output file; if it cannot be created, it is an error.

## 7. Milestones (Definition of Done)

Each milestone adds one piece to the pipeline. A milestone is done when its test passes and all previous tests still pass.

- [x] Milestone 1: [os.Args] → [check files] → [read input file] → [export]
  Done when: `sample.txt` contains `go (up) !`, after `go run . sample.txt result.txt` the file `result.txt` exists with the same text, and `diff sample.txt result.txt` prints nothing.

- [x] Milestone 2: add [tokenize] → [tags] → [punctuation] (`(up)` and `!`)
  Done when: `sample.txt` contains `go (up) !`, after `go run . sample.txt result.txt` the file `result.txt` contains `GO!`.

- [x] Milestone 3: add [numbers] to the tags stage (`(hex)` and `(bin)`)
  Done when: `sample.txt` contains `Simply add 42 (hex) and 10 (bin) and you will see the result is 68.`, after `go run . sample.txt result.txt` the file `result.txt` contains `Simply add 66 and 2 and you will see the result is 68.`

- [x] Milestone 4: complete the casing commands in [tags] (`(low)`, `(cap)` and the `(up, N)` versions)
  Done when: `This is so exciting (up, 2)` becomes `This is SO EXCITING`, and `Welcome to the Brooklyn bridge (cap)` becomes `Welcome to the Brooklyn Bridge`.

- [x] Milestone 5: complete [punctuation] (all marks and the groups `...` and `!?`)
  Done when: `I was thinking ... You were right` becomes `I was thinking... You were right`, and `I was sitting over there ,and then BAMM !!` becomes `I was sitting over there, and then BAMM!!`.

- [x] Milestone 6: add [a/an]
  Done when: `There it was. A amazing rock!` becomes `There it was. An amazing rock!`

- [x] Milestone 7: add [quotes]
  Done when: `I am exactly how they describe me: ' awesome '` becomes `I am exactly how they describe me: 'awesome'`.

- [x] Milestone 8: error handling
  Done when: every case in the CLI Contract table prints its message and exits with code 1 (checked with `echo $?`).

- [x] Milestone 9: acceptance
  Done when: all examples from Acceptance Criteria pass, including the four end-to-end examples, and a table-driven `go test` contains every row.

## 8. Risks / Open Questions

### Risks
* Quotes may go wrong because the quotes stage needs a variable to remember whether we are inside or outside quotes. If this variable is not updated correctly, the quotes are attached to the wrong words.

### Open Questions

None at the moment.

## 9. Testing

- There is one table-driven test for each stage (`ApplyTag`, `FixPunctuation`, `FixArticles`, `FixQuotes`) and one for the whole program (`ProcessLines`).
- The `ProcessLines` test contains every example from section 5, including the four end-to-end examples from the subject.
- Edge cases covered:
  - a command with no word before it: `(up) hello`
  - a command without a closing parenthesis: `(up, 2 weather`
  - a command with more words requested than exist: `(up, 5)` after 2 words
  - a command with a value that is not a number: `(up, abc)`
  - letters outside the English alphabet: `άλφα (cap)`
  - empty text and text with only spaces
  - blank lines and a command at the start of a line
  - See section 4 (Decisions) for the reason behind each of these.
- Not covered by `go test`: the CLI errors in section 2 (e.g. empty input file). They are checked by hand with `echo $?`, because they live in `main.go` and depend on real files.
