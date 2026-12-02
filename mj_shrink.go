package jntajis

import "strings"

// MJShrinkSchemeCombo is a bitwise combination of the MJ shrink schemes defined in the MJ縮退マップ,
// optionally combined with MJShrinkIncludeVariants.
type MJShrinkSchemeCombo int

const (
	// JIS包摂規準・UCS統合規則
	MJShrinkSchemeJISIncorporationUCSUnificationRule = MJShrinkSchemeCombo(1 << iota)
	// 読み・字形による類推
	MJShrinkSchemeInferenceByReadingAndGlyph
	// 法務省告示582号別表第四
	MJShrinkSchemeMOJNotice582
	// 法務省戸籍法関連通達・通知
	MJShrinkSchemeMOJFamilyRegisterActRelatedNotice

	// MJShrinkIncludeVariants is not a scheme but a flag. A character without a variation selector
	// normally stands for its canonical MJ glyph alone (the one whose 実装したUCS is that character).
	// With this flag, the shrink mappings of all the MJ glyphs that correspond to the character are
	// taken into account as well.
	MJShrinkIncludeVariants

	MJShrinkSchemeAll = MJShrinkSchemeJISIncorporationUCSUnificationRule |
		MJShrinkSchemeInferenceByReadingAndGlyph |
		MJShrinkSchemeMOJNotice582 |
		MJShrinkSchemeMOJFamilyRegisterActRelatedNotice
)

func isVariationSelector(r rune) bool {
	// VS1 to VS16, VS17 to VS256
	return (r >= 0xfe00 && r < 0xfe10) || (r >= 0xe0100 && r < 0xe01f0)
}

func lookupMJMappingTable(r rune) []uint32 {
	s, e := 0, len(runeRangeToMJMappingsTable)
	for s < e && e <= len(runeRangeToMJMappingsTable) {
		m := (s + e) / 2
		mm := &runeRangeToMJMappingsTable[m]
		if r < mm.start {
			e = m
			continue
		} else if r > mm.end {
			s = m + 1
			continue
		}
		o := mm.off + uint32(r-mm.start)
		return mjRevPool[mjRevOffsets[o]:mjRevOffsets[o+1]]
	}
	return nil
}

// mjVariants returns the variants of the j-th entry of mjMappings.
func mjVariants(j uint32) []mjUIVSPair {
	return mjUIVSPool[mjMappings[j].v:mjMappings[j+1].v]
}

func appendUniqueCandidate(cands []mjUIVSPair, u rune) []mjUIVSPair {
	for _, c := range cands {
		if c.u == u && c.s == 0 {
			return cands
		}
	}
	return append(cands, mjUIVSPair{u: u})
}

func buildMJShrinkCandidates(in string, combo MJShrinkSchemeCombo) [][]mjUIVSPair {
	rs := []rune(in)
	candidates := make([][]mjUIVSPair, 0, len(rs))
	var collected []uint32
	for i := 0; i < len(rs); {
		u := rs[i]
		i += 1
		iv := rune(0)
		if i < len(rs) && isVariationSelector(rs[i]) {
			iv = rs[i]
			i += 1
		}

		collected = collected[:0]
	outer:
		for _, j := range lookupMJMappingTable(u) {
			for _, p := range mjVariants(j) {
				if p.u == u && p.s == iv {
					collected = append(collected, j)
					continue outer
				}
			}
		}
		if iv == 0 && combo&MJShrinkIncludeVariants == 0 {
			// narrow down to the canonical glyph, if any
			for _, j := range collected {
				if mjMappings[j].iu == u {
					collected = append(collected[:0], j)
					break
				}
			}
		}

		var local []mjUIVSPair
		for _, j := range collected {
			m := &mjMappings[j]
			for k := 0; k < 4; k++ {
				if combo&(1<<k) == 0 {
					continue
				}
				for _, uu := range mjShrinkPool[m.sh[k]:m.sh[k+1]] {
					if uu == u && iv == 0 {
						continue
					}
					local = appendUniqueCandidate(local, uu)
				}
			}
		}
		for _, j := range collected {
			for _, p := range mjVariants(j) {
				if p.s == 0 {
					local = appendUniqueCandidate(local, p.u)
				}
			}
		}
		if len(local) == 0 {
			local = append(local, mjUIVSPair{u: u, s: iv})
		}
		candidates = append(candidates, local)
	}
	return candidates
}

// MJShrinkCandidateIterator enumerates the combinations of the candidates for each character.
type MJShrinkCandidateIterator struct {
	candidates [][]mjUIVSPair
	indices    []int
	eoi        bool
}

// NewMJShrinkCandidateIterator returns an iterator that yields the possible transliterated forms of in
// according to the MJ shrink schemes specified by combo.
func NewMJShrinkCandidateIterator(in string, combo MJShrinkSchemeCombo) *MJShrinkCandidateIterator {
	candidates := buildMJShrinkCandidates(in, combo)
	return &MJShrinkCandidateIterator{
		candidates: candidates,
		indices:    make([]int, len(candidates)),
	}
}

// Next returns the next candidate. The second return value is false when no more candidates are available.
func (it *MJShrinkCandidateIterator) Next() (string, bool) {
	if it.eoi {
		return "", false
	}
	var b strings.Builder
	for i, cands := range it.candidates {
		c := cands[it.indices[i]]
		b.WriteRune(c.u)
		if c.s != 0 {
			b.WriteRune(c.s)
		}
	}
	carry := true
	for i := range it.indices {
		if it.indices[i] < len(it.candidates[i])-1 {
			it.indices[i] += 1
			carry = false
			break
		}
		it.indices[i] = 0
	}
	it.eoi = carry
	return b.String(), true
}

// All returns a function that pushes the remaining candidates to yield until either the candidates
// are exhausted or yield returns false. Its signature is that of iter.Seq[string], so it can be used
// with range-over-func on Go 1.23 or later:
//
//	for s := range it.All() {
//		...
//	}
//
// The candidates are consumed from the iterator, so calling Next or All afterward continues where it
// left off.
func (it *MJShrinkCandidateIterator) All() func(yield func(string) bool) {
	return func(yield func(string) bool) {
		for {
			s, ok := it.Next()
			if !ok || !yield(s) {
				return
			}
		}
	}
}

// MJShrinkCandidates returns up to limit possible transliterated forms of in according to the MJ shrink
// schemes specified by combo. A negative limit means no limit.
func MJShrinkCandidates(in string, combo MJShrinkSchemeCombo, limit int) []string {
	var retval []string
	it := NewMJShrinkCandidateIterator(in, combo)
	for limit < 0 || len(retval) < limit {
		s, ok := it.Next()
		if !ok {
			break
		}
		retval = append(retval, s)
	}
	return retval
}
