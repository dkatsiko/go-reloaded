# go-reloaded

A small command-line tool written in Go that reads a text file, fixes it according to a set of rules, and writes the result to a new file.

## Usage

```
go run . <input_file> <output_file>
```

Example:

```
go run . sample.txt result.txt
cat result.txt
```

The output file must not exist yet. If it does, the program stops with an error and leaves it unchanged.

## What it does

### Commands

A command applies to the word(s) before it and then disappears from the output.

| Command | What it does | Example |
|---|---|---|
| `(up)` | Uppercase | `go (up)` → `GO` |
| `(low)` | Lowercase | `SHOUTING (low)` → `shouting` |
| `(cap)` | Capitalize | `bridge (cap)` → `Bridge` |
| `(hex)` | Hexadecimal → decimal | `1E (hex)` → `30` |
| `(bin)` | Binary → decimal | `10 (bin)` → `2` |
| `(up, N)` `(low, N)` `(cap, N)` | Apply to the previous N words | `so exciting (up, 2)` → `SO EXCITING` |

### Formatting rules

| Rule | Example |
|---|---|
| Punctuation `. , ! ? : ;` is attached to the previous word, followed by one space | `there ,and` → `there, and` |
| Groups `...` and `!?` are kept together | `thinking ... You` → `thinking... You` |
| Quotes `'` are attached to the words between them | `' awesome '` → `'awesome'` |
| `a` becomes `an` before a vowel sound | `A amazing rock` → `An amazing rock` |

The `a`/`an` rule uses the vowels `a, e, i, o`. For words starting with `u` or `h`, a small dictionary of exceptions decides (`a user`, `an hour`).

### Full example

Input:

```
Simply add 42 (hex) and 10 (bin) and you will see the result is 68.
```

Output:

```
Simply add 66 and 2 and you will see the result is 68.
```

## Edge cases

| Input | Result |
|---|---|
| `(up) hello` (no word before the command) | `hello` |
| `(up, 5)` with only 2 words before it | the 2 existing words change |
| `(up, 2 weather` (no closing parenthesis) | stays as normal text |
| `(up, abc)` (not a number) | stays as normal text |
| `ZZ (hex)` (not a valid number) | `ZZ` (the command is removed) |
| `don't` | the apostrophe is not treated as a quote |
| `άλφα (cap)` | `Άλφα` (works with any alphabet) |

Each line of the file is processed separately, and line breaks are kept.

## Errors

All errors print a message and exit with code 1.

| Case | Message |
|---|---|
| Wrong number of arguments | `Error: expected 2 arguments` and the usage line |
| Input file does not exist | `Error: input file <name> does not exist` |
| Output file already exists | `Error: output file <name> already exists` |
| Output file cannot be created | `Error: cannot create output file <name>` |
| Input file is empty | `Error: input file <name> is empty` |

## How it works

The text goes through a pipeline, one stage at a time:

```
read file → split lines → tags → a/an → punctuation → quotes → connect lines → write file
```

| File | Responsibility |
|---|---|
| `main.go` | Arguments, files and error messages |
| `internal/tags.go` | `ProcessLines`, `ProcessTags`, `ApplyTag`, `capitalize` |
| `internal/articles.go` | `FixArticles` (a/an and the small dictionary) |
| `internal/punctuation.go` | `FixPunctuation` |
| `internal/quotes.go` | `FixQuotes` |
| `internal/testing_test.go` | Table-driven tests |
| `prd.md` | The product requirements and design decisions |

No regular expressions are used: only the `strings`, `strconv`, `unicode` and `os` packages from the standard library.

## Tests

```
go test ./...
```

There is one table-driven test for each stage and one for the whole program. The CLI errors are checked by hand with `echo $?`.

## Design decisions

See [`prd.md`](prd.md) for the full requirements, the architecture choice (pipeline) and the reasoning behind each decision.