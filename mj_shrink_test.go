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

func TestMJShrinkCandidatesKiriKouSchemeSeparation(t *testing.T) {
	kiriScheme4 := MJShrinkCandidates("切", MJShrinkSchemeMOJNotice582, -1)
	kiriScheme8 := MJShrinkCandidates("切", MJShrinkSchemeMOJFamilyRegisterActRelatedNotice, -1)
	kouScheme8 := MJShrinkCandidates("功", MJShrinkSchemeMOJFamilyRegisterActRelatedNotice, -1)
	assert.Contains(t, kiriScheme4, "功")
	assert.NotContains(t, kiriScheme8, "功")
	assert.Contains(t, kiriScheme8, "切")
	assert.Contains(t, kouScheme8, "切")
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
