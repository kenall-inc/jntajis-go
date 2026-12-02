package jntajis

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMJShrinkCandidates(t *testing.T) {
	const (
		jis       = MJShrinkSchemeJISIncorporationUCSUnificationRule
		inference = MJShrinkSchemeInferenceByReadingAndGlyph
		family    = MJShrinkSchemeMOJFamilyRegisterActRelatedNotice
		variants  = MJShrinkIncludeVariants
	)
	cases := []struct {
		input    string
		combo    MJShrinkSchemeCombo
		expected []string
	}{
		// 斎
		{"斎", jis, []string{"斎"}},
		{"斎\U000e0102", jis, []string{"斎"}},
		{"斎", inference, []string{"斎"}},
		{"斎\U000e0102", inference, []string{"斎"}},
		// 邉
		{"邉", jis, []string{"邉"}},
		{"邉\U000e0102", jis, []string{"邉\U000e0102"}},
		{"邉\U000e010f", jis, []string{"邉"}},
		{"邉\U000e0109", jis, []string{"邉\U000e0109"}},
		{"邉", inference, []string{"邉"}},
		{"邉\U000e0102", inference, []string{"邉\U000e0102"}},
		{"邉\U000e0109", inference, []string{"邉\U000e0109"}},
		{"邉\U000e010f", inference, []string{"邉"}},
		{"邉", family, []string{"辺", "邊", "邉"}},
		{"邉", jis | family, []string{"辺", "邊", "邉"}},
		// 邊
		{"邊", jis, []string{"邊"}},
		{"邊\U000e0102", jis, []string{"邊\U000e0102"}},
		{"邊\U000e0108", jis, []string{"邊"}},
		{"邊\U000e0109", jis, []string{"邊"}},
		{"邊", inference, []string{"邊"}},
		{"邊\U000e0102", inference, []string{"邊\U000e0102"}},
		{"邊\U000e0108", inference, []string{"邊"}},
		{"邊\U000e0109", inference, []string{"邊"}},
		{"邊", family, []string{"辺", "邊"}},
		{"邊", jis | family, []string{"辺", "邊"}},
		// 㑐
		{"㑐", jis, []string{"㑐"}},
		{"㑐", inference, []string{"㑐"}},
		// あさぼらけ
		{"\U0002ac2a", jis, []string{"\U0002ac2a"}},
		{"\U0002ac2a", inference, []string{"\U0002ac2a"}},
		// only the variant glyphs (not the canonical one) have shrink mappings
		{"隹", family, []string{"隹"}},
		{"隹", family | variants, []string{"佳", "隹"}},
		{"藁", family, []string{"藁"}},
		{"藁", family | variants, []string{"稿", "藁"}},
		{"炁", family, []string{"炁"}},
		{"炁", family | variants, []string{"気", "氣", "炁"}},
		{"薼", family, []string{"薼"}},
		{"薼", family | variants, []string{"蔯", "薼"}},
		{"藡", family, []string{"藡"}},
		{"藡", family | variants, []string{"荻", "藡"}},
		{"蘐", family, []string{"蘐"}},
		{"蘐", family | variants, []string{"萱", "蘐"}},
		{"蘗", family, []string{"蘗"}},
		{"蘗", family | variants, []string{"檗", "蘗"}},
		{"韈", family, []string{"韈"}},
		{"韈", family | variants, []string{"襪", "韈"}},
		{"寿", family, []string{"寿"}},
		{"寿", family | variants, []string{"壽", "寿"}},
		// the canonical glyph has a shrink mapping of its own
		{"蓱", family, []string{"萍", "蓱"}},
		{"蓱", family | variants, []string{"萍", "蓱"}},
		// the shrink targets following the character itself are not dropped
		{"夅", family, []string{"降", "夅"}},
	}
	for _, c := range cases {
		t.Run(fmt.Sprintf("%+q/%d", c.input, c.combo), func(t *testing.T) {
			assert.Equal(t, c.expected, MJShrinkCandidates(c.input, c.combo, -1))
		})
	}
}

func TestMJShrinkCandidatesBasic(t *testing.T) {
	assert.Contains(t, MJShrinkCandidates("髙", MJShrinkSchemeAll, -1), "高")
}

func TestMJShrinkCandidatesMultipleChars(t *testing.T) {
	assert.Len(t, MJShrinkCandidates("髙橋", MJShrinkSchemeAll, -1), 2)
}

func TestMJShrinkCandidatesKiriKou(t *testing.T) {
	// 切 (MJ007457) never maps to 功, while its variant MJ007459 does
	for _, combo := range []MJShrinkSchemeCombo{
		MJShrinkSchemeMOJNotice582,
		MJShrinkSchemeMOJFamilyRegisterActRelatedNotice,
	} {
		assert.Equal(t, []string{"切"}, MJShrinkCandidates("切", combo, -1))
		assert.Equal(t, []string{"功", "切"}, MJShrinkCandidates("切", combo|MJShrinkIncludeVariants, -1))
	}
	// the variant glyph itself (切 + IVS E0102)
	assert.Equal(t, []string{"切", "功"}, MJShrinkCandidates("切\U000E0102", MJShrinkSchemeMOJFamilyRegisterActRelatedNotice, -1))
	// 功 (MJ007627) maps to 切 by itself
	assert.Equal(t, []string{"切", "功"}, MJShrinkCandidates("功", MJShrinkSchemeMOJFamilyRegisterActRelatedNotice, -1))
}

func TestMJShrinkCandidatesIndividualSchemes(t *testing.T) {
	for _, combo := range []MJShrinkSchemeCombo{
		MJShrinkSchemeJISIncorporationUCSUnificationRule,
		MJShrinkSchemeInferenceByReadingAndGlyph,
		MJShrinkSchemeMOJNotice582,
		MJShrinkSchemeMOJFamilyRegisterActRelatedNotice,
	} {
		assert.NotEmpty(t, MJShrinkCandidates("髙", combo, 10))
	}
}

func TestMJShrinkCandidatesLimit(t *testing.T) {
	all := MJShrinkCandidates("邉邊", MJShrinkSchemeAll, -1)
	assert.Greater(t, len(all), 1)
	assert.Equal(t, all[:1], MJShrinkCandidates("邉邊", MJShrinkSchemeAll, 1))
	assert.Empty(t, MJShrinkCandidates("邉邊", MJShrinkSchemeAll, 0))

	var fromIter []string
	it := NewMJShrinkCandidateIterator("邉邊", MJShrinkSchemeAll)
	for s, ok := it.Next(); ok; s, ok = it.Next() {
		fromIter = append(fromIter, s)
	}
	assert.Equal(t, all, fromIter)
}

func TestMJShrinkCandidateIteratorAll(t *testing.T) {
	all := MJShrinkCandidates("邉邊", MJShrinkSchemeAll, -1)
	assert.Greater(t, len(all), 2)

	var fromSeq []string
	NewMJShrinkCandidateIterator("邉邊", MJShrinkSchemeAll).All()(func(s string) bool {
		fromSeq = append(fromSeq, s)
		return true
	})
	assert.Equal(t, all, fromSeq)

	// stops as soon as yield returns false, and the rest stays available
	it := NewMJShrinkCandidateIterator("邉邊", MJShrinkSchemeAll)
	var head []string
	it.All()(func(s string) bool {
		head = append(head, s)
		return len(head) < 2
	})
	assert.Equal(t, all[:2], head)
	s, ok := it.Next()
	assert.True(t, ok)
	assert.Equal(t, all[2], s)
}

func TestMJShrinkCandidatesEmptyAndUnknown(t *testing.T) {
	assert.Equal(t, []string{""}, MJShrinkCandidates("", MJShrinkSchemeAll, -1))
	assert.Equal(t, []string{"abc"}, MJShrinkCandidates("abc", MJShrinkSchemeAll, -1))
}
