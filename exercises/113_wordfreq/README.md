# 113 wordfreq

A tiny Unix filter that prints the most frequent words of its input.

```
$ wordfreq -n 3 < book.txt
1042 words, 311 unique
  61 the
  40 and
  40 of
```

## Spec

- Input is read from **stdin** until EOF.
- A **word** is a maximal run of letters, digits and apostrophes (`unicode.IsLetter`,
  `unicode.IsDigit`, `'`). Everything else separates words.
- Leading and trailing apostrophes are trimmed: `'Twas` -> `twas`, `dogs'` -> `dogs`.
  `didn't` and `cat's` keep theirs. A run made only of apostrophes is not a word.
- Words are counted **case-insensitively** and reported in lowercase.
- The first line is `<total> words, <unique> unique`.
- Then one line per word, formatted `%4d %s`, most frequent first.
- **Ties** are broken alphabetically (plain byte-wise string order, so `42` < `a`).
- `-n N` limits the report to N words (default 10). `N <= 0` means "all words".

## What to implement

| file       | function | job                                         |
|------------|----------|---------------------------------------------|
| `count.go` | `Count`  | split the input into words and count them   |
| `rank.go`  | `Top`    | turn the map into a sorted, truncated slice |

## Things that bite

- Map iteration order is random. Collect into a slice and sort it with
  `slices.SortFunc` and `cmp.Compare` before printing.
- `strings.Fields` only splits on whitespace, so `hat.` would stay one word.
  `strings.FieldsFunc` lets you choose what separates words.
- `bufio.Scanner` hides read errors until you call `sc.Err()`.
