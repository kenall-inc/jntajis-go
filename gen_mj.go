//go:generate go run gen_mj.go mji.00602.xlsx MJShrinkMap.1.2.0.json mj_table.go
//go:build ignore
// +build ignore

package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

var mjFields = []string{
	"図形",
	"font",
	"MJ文字図形名",
	"対応するUCS",
	"実装したUCS",
	"実装したMoji_JohoコレクションIVS",
	"実装したSVS",
	"戸籍統一文字番号",
	"住基ネット統一文字コード",
	"入管正字コード",
	"入管外字コード",
	"漢字施策",
	"対応する互換漢字",
	"X0213",
	"X0213 包摂連番",
	"X0213 包摂区分",
	"X0212",
	"MJ文字図形バージョン",
	"登記統一文字番号(参考)",
	"部首1(参考)",
	"内画数1(参考)",
	"部首2(参考)",
	"内画数2(参考)",
	"部首3(参考)",
	"内画数3(参考)",
	"部首4(参考)",
	"内画数4(参考)",
	"総画数(参考)",
	"読み(参考)",
	"大漢和",
	"日本語漢字辞典",
	"新大字典",
	"大字源",
	"大漢語林",
	"更新履歴",
	"備考",
}

// the order defines the bit position of MJShrinkSchemeCombo
var shrinkSchemeNames = [4]string{
	"JIS包摂規準・UCS統合規則",
	"読み・字形による類推",
	"法務省告示582号別表第四",
	"法務省戸籍法関連通達・通知",
}

var mjReprRegexp = regexp.MustCompile(`^MJ([0-9]+)$`)
var uniReprRegexp = regexp.MustCompile(`^[uU]\+([0-9A-Fa-f]{4,6})$`)

type uivsPair struct {
	// base character
	U rune
	// variation selector; 0 if none
	S rune
}

type mjMapping struct {
	MJ uint32
	// 実装したUCS; 0 if none
	I  rune
	V  []uivsPair
	Sh [4][]rune
}

func parseMJRepr(v string) (uint32, error) {
	m := mjReprRegexp.FindStringSubmatch(v)
	if m == nil {
		return 0, fmt.Errorf("invalid MJ repr: %s", v)
	}
	n, err := strconv.ParseUint(m[1], 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid MJ repr: %s", v)
	}
	return uint32(n), nil
}

func parseRuneRepr(v string) (rune, error) {
	m := uniReprRegexp.FindStringSubmatch(v)
	if m == nil {
		return 0, fmt.Errorf("invalid unicode repr: %s", v)
	}
	n, err := strconv.ParseUint(m[1], 16, 32)
	if err != nil || n > 0x10ffff {
		return 0, fmt.Errorf("invalid unicode repr: %s", v)
	}
	return rune(n), nil
}

func parseUnderscoreDelimitedRuneHexRepr(v string) ([]rune, error) {
	var retval []rune
	for _, c := range strings.Split(strings.TrimSpace(v), "_") {
		n, err := strconv.ParseUint(c, 16, 32)
		if err != nil || n > 0x10ffff {
			return nil, fmt.Errorf("invalid unicode hex repr: %s", v)
		}
		retval = append(retval, rune(n))
	}
	return retval, nil
}

func isVariationSelector(r rune) bool {
	return (r >= 0xfe00 && r < 0xfe10) || (r >= 0xe0100 && r < 0xe01f0)
}

func readMJExcelFile(f string) ([]*mjMapping, error) {
	wb, err := excelize.OpenFile(f)
	if err != nil {
		return nil, err
	}
	defer wb.Close()
	sheetNames := wb.GetSheetList()
	if len(sheetNames) < 1 {
		return nil, fmt.Errorf("too few worksheets in the workbook")
	}
	rows, err := wb.GetRows(sheetNames[0])
	if err != nil {
		return nil, err
	}
	if len(rows) < 1 {
		return nil, fmt.Errorf("too few rows in the worksheet")
	}

	// assert if it is formatted in the expected manner
	if len(rows[0]) < len(mjFields) {
		return nil, fmt.Errorf("a column of the first row does not match to the expected values")
	}
	for i, f := range mjFields {
		if rows[0][i] != f {
			return nil, fmt.Errorf("a column of the first row does not match to the expected values (%q != %q)", rows[0][i], f)
		}
	}

	var mappings []*mjMapping
	for ro, row := range rows[1:] {
		if len(row) < 7 || row[2] == "" || row[3] == "" {
			continue
		}
		mj, err := parseMJRepr(row[2])
		if err != nil {
			return nil, fmt.Errorf("failed to parse MJ code at row %d: %w", ro+1, err)
		}
		uivps := map[uivsPair]struct{}{}
		u, err := parseRuneRepr(row[3])
		if err != nil {
			return nil, fmt.Errorf("failed to parse rune at row %d: %w", ro+1, err)
		}
		uivps[uivsPair{u, 0}] = struct{}{}
		var iu rune
		if row[4] != "" {
			iu, err = parseRuneRepr(row[4])
			if err != nil {
				return nil, fmt.Errorf("failed to parse rune at row %d: %w", ro+1, err)
			}
			uivps[uivsPair{iu, 0}] = struct{}{}
		}
		// implemented Moji_Joho IVS and SVS
		for _, c := range row[5:7] {
			if c == "" {
				continue
			}
			for _, r := range strings.Split(c, ";") {
				if strings.TrimSpace(r) == "" {
					continue
				}
				us, err := parseUnderscoreDelimitedRuneHexRepr(r)
				if err != nil {
					return nil, fmt.Errorf("failed to parse IVS at row %d: %w", ro+1, err)
				}
				if len(us) != 2 || !isVariationSelector(us[1]) {
					return nil, fmt.Errorf("invalid IVS representation at row %d: %s", ro+1, r)
				}
				uivps[uivsPair{us[0], us[1]}] = struct{}{}
			}
		}
		m := &mjMapping{MJ: mj, I: iu, V: make([]uivsPair, 0, len(uivps))}
		for p := range uivps {
			m.V = append(m.V, p)
		}
		sort.Slice(m.V, func(i, j int) bool {
			if m.V[i].U != m.V[j].U {
				return m.V[i].U < m.V[j].U
			}
			return m.V[i].S < m.V[j].S
		})
		mappings = append(mappings, m)
	}
	sort.SliceStable(mappings, func(i, j int) bool { return mappings[i].MJ < mappings[j].MJ })
	return mappings, nil
}

func readMJShrinkFile(f string) (map[uint32][4][]rune, error) {
	var data struct {
		Content []map[string]json.RawMessage `json:"content"`
	}
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, err
	}
	retval := make(map[uint32][4][]rune, len(data.Content))
	for i, entry := range data.Content {
		var mjRepr string
		if err := json.Unmarshal(entry["MJ文字図形名"], &mjRepr); err != nil {
			return nil, fmt.Errorf("failed to read MJ code of entry %d: %w", i, err)
		}
		mj, err := parseMJRepr(mjRepr)
		if err != nil {
			return nil, fmt.Errorf("failed to parse MJ code of entry %d: %w", i, err)
		}
		var us [4][]rune
		empty := true
		for k, name := range shrinkSchemeNames {
			raw, ok := entry[name]
			if !ok {
				continue
			}
			var codesets []struct {
				UCS string `json:"UCS"`
			}
			if err := json.Unmarshal(raw, &codesets); err != nil {
				return nil, fmt.Errorf("failed to read %s of entry %d: %w", name, i, err)
			}
			seen := map[rune]struct{}{}
			for _, cs := range codesets {
				u, err := parseRuneRepr(cs.UCS)
				if err != nil {
					return nil, fmt.Errorf("failed to parse rune in %s of entry %d: %w", name, i, err)
				}
				if _, ok := seen[u]; !ok {
					seen[u] = struct{}{}
					us[k] = append(us[k], u)
				}
			}
			sort.Slice(us[k], func(i, j int) bool { return us[k][i] < us[k][j] })
			if len(us[k]) > 0 {
				empty = false
			}
		}
		if empty {
			continue
		}
		retval[mj] = us
	}
	return retval, nil
}

func doIt(dest string, srcMJ string, srcMJShrink string, p string, gapThr int) error {
	fmt.Fprintf(os.Stderr, "reading %s...\n", srcMJ)
	mappings, err := readMJExcelFile(srcMJ)
	if err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "reading %s...\n", srcMJShrink)
	shrinkMappings, err := readMJShrinkFile(srcMJShrink)
	if err != nil {
		return err
	}
	for _, m := range mappings {
		m.Sh = shrinkMappings[m.MJ]
	}

	fmt.Fprintf(os.Stderr, "building reverse mappings...\n")
	revMap := map[rune][]uint32{}
	for i, m := range mappings {
		for _, p := range m.V {
			is := revMap[p.U]
			if len(is) == 0 || is[len(is)-1] != uint32(i) {
				revMap[p.U] = append(is, uint32(i))
			}
		}
	}
	revRunes := make([]rune, 0, len(revMap))
	for u := range revMap {
		revRunes = append(revRunes, u)
	}
	sort.Slice(revRunes, func(i, j int) bool { return revRunes[i] < revRunes[j] })

	type runeRange struct {
		start, end rune
		off        int
	}
	var ranges []runeRange
	var revSlots [][]uint32
	for i, u := range revRunes {
		if i == 0 || int(u-revRunes[i-1]) >= gapThr {
			if i > 0 {
				ranges[len(ranges)-1].end = revRunes[i-1]
			}
			ranges = append(ranges, runeRange{start: u, off: len(revSlots)})
		} else {
			for j := revRunes[i-1] + 1; j < u; j++ {
				revSlots = append(revSlots, nil)
			}
		}
		revSlots = append(revSlots, revMap[u])
	}
	if len(ranges) > 0 {
		ranges[len(ranges)-1].end = revRunes[len(revRunes)-1]
	}

	destFile, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer destFile.Close()
	w := bufio.NewWriter(destFile)

	fmt.Fprintf(w, "// Code generated by gen_mj.go; DO NOT EDIT.\n\npackage %s\n\n", p)
	fmt.Fprint(w, `type mjUIVSPair struct {
	// base character
	u rune
	// variation selector; 0 if none
	s rune
}

type mjMapping struct {
	// MJ code
	mj uint32
	// 実装したUCS, i.e. the glyph a bare code point stands for; 0 if none
	iu rune
	// variants span mjUIVSPool[v:next v]
	v uint32
	// shrink candidates for scheme i span mjShrinkPool[sh[i]:sh[i+1]]
	sh [5]uint32
}

type runeRangeToMJMappings struct {
	start, end rune
	// candidates for rune r span mjRevPool[mjRevOffsets[off+r-start]:mjRevOffsets[off+r-start+1]]
	off uint32
}

`)

	fmt.Fprintf(w, "var mjMappings = [%d]mjMapping{\n", len(mappings)+1)
	var vo, so uint32
	for _, m := range mappings {
		fmt.Fprintf(w, "\t{%d, 0x%x, %d, [5]uint32{%d", m.MJ, m.I, vo, so)
		for _, us := range m.Sh {
			so += uint32(len(us))
			fmt.Fprintf(w, ", %d", so)
		}
		fmt.Fprint(w, "}},\n")
		vo += uint32(len(m.V))
	}
	fmt.Fprintf(w, "\t{0xffffffff, 0, %d, [5]uint32{%d, %d, %d, %d, %d}},\n}\n\n", vo, so, so, so, so, so)

	fmt.Fprintf(w, "var mjUIVSPool = [%d]mjUIVSPair{\n", vo)
	for _, m := range mappings {
		for _, p := range m.V {
			fmt.Fprintf(w, "\t{0x%x, 0x%x},\n", p.U, p.S)
		}
	}
	fmt.Fprint(w, "}\n\n")

	fmt.Fprintf(w, "var mjShrinkPool = [%d]rune{\n", so)
	for _, m := range mappings {
		for _, us := range m.Sh {
			for _, u := range us {
				fmt.Fprintf(w, "\t0x%x,\n", u)
			}
		}
	}
	fmt.Fprint(w, "}\n\n")

	fmt.Fprint(w, "var runeRangeToMJMappingsTable = []runeRangeToMJMappings{\n")
	for _, r := range ranges {
		fmt.Fprintf(w, "\t{0x%x, 0x%x, %d},\n", r.start, r.end, r.off)
	}
	fmt.Fprint(w, "}\n\n")

	fmt.Fprintf(w, "var mjRevOffsets = [%d]uint32{\n", len(revSlots)+1)
	var ro uint32
	for _, s := range revSlots {
		fmt.Fprintf(w, "\t%d,\n", ro)
		ro += uint32(len(s))
	}
	fmt.Fprintf(w, "\t%d,\n}\n\n", ro)

	fmt.Fprintf(w, "var mjRevPool = [%d]uint32{\n", ro)
	for _, s := range revSlots {
		for _, i := range s {
			fmt.Fprintf(w, "\t%d,\n", i)
		}
	}
	fmt.Fprint(w, "}\n")

	fmt.Fprintf(os.Stderr, "%d MJ mappings, %d MJ shrink mappings, %d reverse mapping ranges.\n", len(mappings), len(shrinkMappings), len(ranges))
	return w.Flush()
}

func main() {
	flag.Parse()
	srcMJ := flag.Arg(0)
	srcMJShrink := flag.Arg(1)
	dest := flag.Arg(2)
	if srcMJ == "" {
		fmt.Fprintf(os.Stderr, "specify an MJ .xlsx file\n")
		os.Exit(255)
	}
	if srcMJShrink == "" {
		fmt.Fprintf(os.Stderr, "specify an MJ shrink map .json file\n")
		os.Exit(255)
	}
	if dest == "" {
		fmt.Fprintf(os.Stderr, "specify an output file\n")
		os.Exit(255)
	}
	err := doIt(dest, srcMJ, srcMJShrink, "jntajis", 256)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err.Error())
		os.Exit(1)
	}
}
