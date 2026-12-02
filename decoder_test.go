package jntajis

import (
	"fmt"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
)

func TestDecodeSingle(t *testing.T) {
	for i, m := range txMappings {
		if m.class == Reserved {
			continue
		}
		func(m shrinkingTransliterationMapping) {
			s := make([]byte, 8)
			if m.rs[1] == InvalidRune {
				n := utf8.EncodeRune(s, m.rs[0])
				s = s[:n]
			} else {
				n := utf8.EncodeRune(s[:], m.rs[0])
				n += utf8.EncodeRune(s[n:], m.rs[1])
				s = s[:n]
			}
			var b []byte = nil
			if m.jis >= 94*94 {
				b = append(b, 0x0f)
			}
			b = append(b, byte(0x21+(m.jis/94)%94))
			b = append(b, byte(0x21+m.jis%94))
			if m.jis >= 94*94 {
				b = append(b, 0x0e)
			}
			t.Run(fmt.Sprintf("%d: %s (%U %U)", i, string(s), m.rs[0], m.rs[1]), func(t *testing.T) {
				dec := NewJNTAJISDecoder(ConversionModeSISO, InvalidRune)
				result, err := dec.Decode(nil, b)
				if assert.NoError(t, err) {
					assert.Equal(t, s, result)
				}
			})
		}(m)
	}
}

func TestDecodeIncompleteHalf(t *testing.T) {
	dec := &JNTAJISDecoder{Replacement: InvalidRune}
	b, err := dec.Decode(nil, []byte{0x21})
	assert.Equal(t, []byte(nil), b)
	assert.NoError(t, err)
	b, err = dec.Decode(nil, []byte{0x22})
	assert.Equal(t, []byte{0xe3, 0x80, 0x81}, b)
}

func TestDecodeZeroValueIsSISO(t *testing.T) {
	dec := &JNTAJISDecoder{Replacement: InvalidRune}
	result, err := dec.Decode(nil, []byte("66\x0f!!\x0e66"))
	if assert.NoError(t, err) {
		assert.Equal(t, "橋\U00020089橋", string(result))
	}
}

func TestDecodeMode(t *testing.T) {
	cases := []struct {
		mode     ConversionMode
		input    string
		expected string
	}{
		{ConversionModeSISO, "66\x0f!!\x0e66", "橋\U00020089橋"},
		{ConversionModeMen1, "66", "橋"},
		{ConversionModeMen1, "\x22\x2f", "＇"},
		{ConversionModeJISX0208, "66", "橋"},
		{ConversionModeTranslit, "66", "橋"},
		// JIS X 0213 characters decode to their transliterated forms
		{ConversionModeTranslit, "\x22\x56", "（"},
		{ConversionModeMen1, "\x22\x56", "｟"},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s %q", c.mode, c.input), func(t *testing.T) {
			result, err := NewJNTAJISDecoder(c.mode, InvalidRune).Decode(nil, []byte(c.input))
			if assert.NoError(t, err) {
				assert.Equal(t, c.expected, string(result))
			}
		})
	}
}

func TestDecodeError(t *testing.T) {
	cases := []struct {
		mode  ConversionMode
		input string
		err   string
	}{
		{ConversionModeSISO, "\x7f", "unexpected byte \\x7f at offset 0"},
		{ConversionModeSISO, "66\x7f", "unexpected byte \\x7f at offset 2"},
		{ConversionModeSISO, "6\x7f", "unexpected byte \\x7f after \\x36 at offset 0"},
		{ConversionModeSISO, "!!\x22\x31", "inconvertible character found at offset 2"},
		// plane selection bytes are only valid in SISO mode
		{ConversionModeMen1, "66\x0e66", "unexpected byte \\x0e at offset 2"},
		{ConversionModeJISX0208, "\x0f!!", "unexpected byte \\x0f at offset 0"},
		{ConversionModeTranslit, "\x0e66", "unexpected byte \\x0e at offset 0"},
		{ConversionModeJISX0208, "66\x22\x2f", "JIS character 1-2-15 is not part of JIS X 0208 at offset 2"},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%s %q", c.mode, c.input), func(t *testing.T) {
			_, err := NewJNTAJISDecoder(c.mode, InvalidRune).Decode(nil, []byte(c.input))
			assert.EqualError(t, err, c.err)
		})
	}
}

func TestDecodeErrorAfterCarriedByte(t *testing.T) {
	dec := NewJNTAJISDecoder(ConversionModeSISO, InvalidRune)
	_, err := dec.Decode(nil, []byte{0x36})
	assert.NoError(t, err)
	_, err = dec.Decode(nil, []byte{0x7f})
	assert.EqualError(t, err, "unexpected byte \\x7f after \\x36 at offset 0")

	dec = NewJNTAJISDecoder(ConversionModeSISO, InvalidRune)
	_, err = dec.Decode(nil, []byte{0x22})
	assert.NoError(t, err)
	_, err = dec.Decode(nil, []byte{0x31})
	assert.EqualError(t, err, "inconvertible character found at offset 0")
}

func TestDecodeReservedReplacement(t *testing.T) {
	result, err := NewJNTAJISDecoder(ConversionModeJISX0208, '?').Decode(nil, []byte("!!\x22\x31"))
	if assert.NoError(t, err) {
		assert.Equal(t, "　?", string(result))
	}
	// the replacement doesn't cover characters rejected by the mode
	_, err = NewJNTAJISDecoder(ConversionModeJISX0208, '?').Decode(nil, []byte("\x22\x2f"))
	assert.Error(t, err)
}

func TestNewJNTAJISDecoderUnknownMode(t *testing.T) {
	assert.Panics(t, func() { NewJNTAJISDecoder(ConversionMode(4), InvalidRune) })
}

func TestDecodeFlush(t *testing.T) {
	dec := NewJNTAJISDecoder(ConversionModeSISO, InvalidRune)
	b, err := dec.Decode(nil, []byte("66\x0f!!6"))
	if assert.NoError(t, err) {
		assert.Equal(t, "橋\U00020089", string(b))
	}
	assert.EqualError(t, dec.Flush(), "incomplete multibyte character \\x36 at end of input")

	// the decoder is reset, including the plane selection
	b, err = dec.Decode(nil, []byte("66"))
	if assert.NoError(t, err) {
		assert.Equal(t, "橋", string(b))
	}
	assert.NoError(t, dec.Flush())
}
