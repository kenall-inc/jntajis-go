package jntajis

import (
	"fmt"
	"unicode/utf8"
)

type JNTAJISDecoder struct {
	Replacement rune
	// the zero value is ConversionModeSISO
	mode        ConversionMode
	shiftOffset int
	upper       int
}

// NewJNTAJISDecoder creates a decoder for byte sequences encoded with the given
// conversion mode. Reserved codes are decoded into replacement, or reported as
// errors if replacement is InvalidRune.
func NewJNTAJISDecoder(mode ConversionMode, replacement rune) *JNTAJISDecoder {
	switch mode {
	case ConversionModeSISO, ConversionModeMen1, ConversionModeJISX0208, ConversionModeTranslit:
	default:
		panic(fmt.Sprintf("unknown mode: %s", mode))
	}
	return &JNTAJISDecoder{Replacement: replacement, mode: mode}
}

func grow(b []byte, req int) []byte {
	v := cap(b)
	if v >= req {
		return b
	}
	v = v | (v >> 1)
	v = v | (v >> 2)
	v = v | (v >> 4)
	v = v | (v >> 4)
	v = v | (v >> 8)
	v = v | (v >> 16)
	v = v | (v >> 32)
	v += 1
	for v < req {
		v = (v << 1) - (v >> 1)
		if v < cap(b) {
			panic("should never be happen")
		}
	}
	nb := make([]byte, len(b), v+1)
	copy(nb, b)
	return nb
}

func (d *JNTAJISDecoder) appendReplacement(b []byte, o int) ([]byte, error) {
	if d.Replacement == InvalidRune {
		return b, fmt.Errorf("inconvertible character found at offset %d", o)
	} else {
		b = grow(b, len(b)+4)
		n := utf8.EncodeRune(b[len(b):len(b)+4], d.Replacement)
		b = b[:len(b)+n]
		return b, nil
	}
}

func (d *JNTAJISDecoder) Decode(b []byte, in_ []byte) ([]byte, error) {
	var err error
	i := 0
	for i < len(in_) {
		var c0 int
		// offset of c0; a byte carried over from the previous call is reported at 0
		start := i
		if d.upper > 0 {
			c0 = d.upper
			d.upper = 0
		} else {
			c0 = int(in_[i])
			i += 1
		}
		if c0 >= 0x21 && c0 <= 0x7e {
			if i >= len(in_) {
				d.upper = c0
				return b, nil
			}
			c1 := int(in_[i])
			i += 1
			if c1 >= 0x21 && c1 <= 0x7e {
				jis := d.shiftOffset + (c0-0x21)*94 + (c1 - 0x21)
				m := &txMappings[jis]
				if m.class == Reserved {
					b, err = d.appendReplacement(b, start)
					if err != nil {
						return b, err
					}
				} else if d.mode == ConversionModeJISX0208 &&
					m.class != KanjiLevel1 && m.class != KanjiLevel2 && m.class != JISX0208NonKanji {
					return nil, fmt.Errorf(
						"JIS character %d-%d-%d is not part of JIS X 0208 at offset %d",
						d.shiftOffset/94/94+1, c0-0x20, c1-0x20, start,
					)
				} else if d.mode == ConversionModeTranslit &&
					(m.class == KanjiLevel3 || m.class == KanjiLevel4 || m.class == JISX0213NonKanji) &&
					m.txLen > 0 {
					for _, r := range m.txRunes[:m.txLen] {
						b = utf8.AppendRune(b, r)
					}
				} else {
					if m.rs[1] == InvalidRune {
						b = grow(b, len(b)+4)
						n := utf8.EncodeRune(b[len(b):len(b)+4], m.rs[0])
						b = b[:len(b)+n]
					} else {
						b = grow(b, len(b)+8)
						n := utf8.EncodeRune(b[len(b):len(b)+4], m.rs[0])
						n += utf8.EncodeRune(b[len(b)+n:len(b)+n+4], m.rs[1])
						b = b[:len(b)+n]
					}
				}
			} else {
				return nil, fmt.Errorf("unexpected byte \\x%02x after \\x%02x at offset %d", c1, c0, start)
			}
		} else {
			// plane selection bytes are only valid in ConversionModeSISO
			if c0 == 0x0e && d.mode == ConversionModeSISO {
				d.shiftOffset = 0
			} else if c0 == 0x0f && d.mode == ConversionModeSISO {
				d.shiftOffset = 94 * 94
			} else {
				return nil, fmt.Errorf("unexpected byte \\x%02x at offset %d", c0, start)
			}
		}
	}
	return b, nil
}

// Flush reports an error if the input ended in the middle of a byte pair, and
// resets the decoder so that it can be reused.
func (d *JNTAJISDecoder) Flush() error {
	upper := d.upper
	d.upper = 0
	d.shiftOffset = 0
	if upper > 0 {
		return fmt.Errorf("incomplete multibyte character \\x%02x at end of input", upper)
	}
	return nil
}
