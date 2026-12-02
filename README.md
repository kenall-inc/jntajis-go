# jntajis-go

## What's this?

A Go port of [jntajis-python](https://github.com/opencollector/jntajis-python), a transliteration library for Japanese text that deals with JIS X 0208, JIS X 0213 and Unicode. It is built on:

- **NTA shrink conversion map** (*国税庁JIS縮退マップ*): developed by the Japan National Tax Agency to canonicalize user inputs.
- **MJ character table** (*MJ文字情報一覧表*): a vast set of kanji characters, developed by the Information-technology Promotion Agency.
- **MJ shrink conversion map** (*MJ縮退マップ*): maps complex, less-frequently-used character variants to commonly-used ones.

## Installation

```sh
go get github.com/kenall-inc/jntajis-go
```

## MJ shrink

`MJShrinkCandidates` lists the possible transliterated forms of a string according to the MJ shrink conversion map. Each character is replaced with each of its candidates in turn, so the result holds every combination.

```go
package main

import (
	"fmt"

	jntajis "github.com/kenall-inc/jntajis-go"
)

func main() {
	// a negative limit returns every candidate
	fmt.Println(jntajis.MJShrinkCandidates("邉", jntajis.MJShrinkSchemeMOJFamilyRegisterActRelatedNotice, -1))
	// Output: [辺 邊 邉]

	// returns up to 10 candidates; the result contains "高"
	fmt.Println(jntajis.MJShrinkCandidates("髙", jntajis.MJShrinkSchemeAll, 10))
}
```

Characters with no shrink mapping are returned as they are.

### Shrink schemes

The second argument selects the rules to apply. Combine them with `|`:

| Constant | Rule |
| --- | --- |
| `MJShrinkSchemeJISIncorporationUCSUnificationRule` | JIS包摂規準・UCS統合規則 |
| `MJShrinkSchemeInferenceByReadingAndGlyph` | 読み・字形による類推 |
| `MJShrinkSchemeMOJNotice582` | 法務省告示582号別表第四 |
| `MJShrinkSchemeMOJFamilyRegisterActRelatedNotice` | 法務省戸籍法関連通達・通知 |
| `MJShrinkSchemeAll` | all of the above |

```go
combo := jntajis.MJShrinkSchemeJISIncorporationUCSUnificationRule |
	jntajis.MJShrinkSchemeMOJFamilyRegisterActRelatedNotice
candidates := jntajis.MJShrinkCandidates("邉", combo, -1)
```

### Ideographic variation sequences

A character followed by a variation selector (IVS or SVS) is looked up as that exact glyph. Some glyphs shrink to the plain character; others have no shrink mapping and come back unchanged:

```go
jis := jntajis.MJShrinkSchemeJISIncorporationUCSUnificationRule
jntajis.MJShrinkCandidates("邉\U000E010F", jis, -1) // [邉]
jntajis.MJShrinkCandidates("邉\U000E0102", jis, -1) // [邉󠄂] (unchanged, selector kept)
```

### Variant glyphs

Several MJ glyphs can share a code point, but a character without a variation selector stands for one of them: the glyph whose 実装したUCS is that character. By default, only that glyph's shrink mappings are used. Some shrink mappings belong to the other variants alone; to take them into account as well, add `MJShrinkIncludeVariants`:

```go
family := jntajis.MJShrinkSchemeMOJFamilyRegisterActRelatedNotice
jntajis.MJShrinkCandidates("寿", family, -1)                                 // [寿]
jntajis.MJShrinkCandidates("寿", family|jntajis.MJShrinkIncludeVariants, -1) // [壽 寿]
```

Data that went through a plain code point, such as names in a database, may have lost which glyph was meant. To match it against 戸籍 data, you probably want `MJShrinkIncludeVariants`.

### Iterating lazily

The number of combinations grows with each character that has several candidates. To produce them one at a time, use the iterator:

```go
it := jntajis.NewMJShrinkCandidateIterator("髙橋", jntajis.MJShrinkSchemeAll)
for s, ok := it.Next(); ok; s, ok = it.Next() {
	fmt.Println(s)
}
```

`All` returns the remaining candidates as a function with the signature of `iter.Seq[string]`, so on Go 1.23 or later you can range over it:

```go
for s := range jntajis.NewMJShrinkCandidateIterator("髙橋", jntajis.MJShrinkSchemeAll).All() {
	fmt.Println(s)
}
```

## Decoding

`JNTAJISDecoder` decodes JIS byte sequences into UTF-8. Each character is a pair of bytes in the range `0x21`–`0x7e`, giving the row (区) and column (点) of its JIS code. Create a decoder for the conversion mode the bytes were encoded with:

```go
dec := jntajis.NewJNTAJISDecoder(jntajis.ConversionModeSISO, jntajis.InvalidRune)
b, err := dec.Decode(nil, []byte("66\x0f!!\x0e66"))
if err == nil {
	err = dec.Flush()
}
fmt.Println(string(b), err) // 橋𠂉橋 <nil>
```

`Decode` appends the decoded text to its first argument. It can be called repeatedly with consecutive chunks of input; a byte pair split across two chunks is completed by the next call. Call `Flush` at the end of the input: it returns an error if the input ended in the middle of a byte pair, and resets the decoder so that it can be reused.

```go
dec := jntajis.NewJNTAJISDecoder(jntajis.ConversionModeSISO, jntajis.InvalidRune)
b, _ := dec.Decode(nil, []byte("6"))
b, _ = dec.Decode(b, []byte("66"))
fmt.Println(string(b), dec.Flush()) // 橋 incomplete multibyte character \x36 at end of input
```

Errors report the byte offset within the chunk passed to that `Decode` call.

### Conversion modes

| Constant | Accepted input |
| --- | --- |
| `ConversionModeSISO` | JIS X 0213, both planes. `\x0f` selects the extended plane (men 2) and `\x0e` the primary plane (men 1); decoding starts in the primary plane. This is the reverse of the ISO 2022 convention for SI and SO. |
| `ConversionModeMen1` | The primary plane of JIS X 0213 only. The plane selection bytes are rejected. |
| `ConversionModeJISX0208` | As `ConversionModeMen1`, but characters that are not part of JIS X 0208 are rejected too. |
| `ConversionModeTranslit` | As `ConversionModeMen1`, but JIS X 0213 characters are decoded into their transliterated forms. |

```go
in := []byte("\x22\x56") // 1-2-54
jntajis.NewJNTAJISDecoder(jntajis.ConversionModeMen1, jntajis.InvalidRune).Decode(nil, in)     // ｟
jntajis.NewJNTAJISDecoder(jntajis.ConversionModeTranslit, jntajis.InvalidRune).Decode(nil, in) // （
jntajis.NewJNTAJISDecoder(jntajis.ConversionModeJISX0208, jntajis.InvalidRune).Decode(nil, in)
// error: JIS character 1-2-54 is not part of JIS X 0208 at offset 0
```

### Reserved codes

Some JIS codes have no corresponding Unicode character. They are decoded into the replacement rune given to `NewJNTAJISDecoder`, or reported as errors if it is `InvalidRune`. The replacement is never used for malformed input or for characters rejected by the conversion mode.

```go
in := []byte("!!\x22\x31") // 1-1-1, then the reserved code 1-2-17
jntajis.NewJNTAJISDecoder(jntajis.ConversionModeSISO, '〓').Decode(nil, in)               // "　〓"
jntajis.NewJNTAJISDecoder(jntajis.ConversionModeSISO, jntajis.InvalidRune).Decode(nil, in)
// error: inconvertible character found at offset 2
```

The zero value of `JNTAJISDecoder` is a decoder for `ConversionModeSISO` whose replacement is U+0000, so prefer `NewJNTAJISDecoder`, or set `Replacement` explicitly.

## Regenerating the tables

`table.go` and `mj_table.go` are generated from the source data, which `make` downloads:

```sh
make              # both tables
make mj_table.go  # MJ tables only: mji.00602.xlsx and MJShrinkMap.1.2.0.json
```
