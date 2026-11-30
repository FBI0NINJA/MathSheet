package main

import (
	"math/rand"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// ---- helpers -------------------------------------------------------------

func parseLinear(s string) (int, int, bool) {
	tokens := strings.Fields(strings.TrimSpace(s))
	a, b := 0, 0
	sign := 1
	for _, t := range tokens {
		switch t {
		case "+":
			sign = 1
			continue
		case "−", "-":
			sign = -1
			continue
		}
		if strings.HasSuffix(t, "x") {
			c := strings.TrimSuffix(t, "x")
			n := 1
			if c != "" {
				v, err := strconv.Atoi(strings.ReplaceAll(c, "−", "-"))
				if err != nil {
					return 0, 0, false
				}
				n = v
			}
			a += sign * n
		} else {
			v, err := strconv.Atoi(t)
			if err != nil {
				return 0, 0, false
			}
			b += sign * v
		}
		sign = 1
	}
	return a, b, true
}

type exprParser struct {
	toks []string
	i    int
}

func evalExpr(text string) (int, bool) {
	t := strings.NewReplacer("(", " ( ", ")", " ) ").Replace(text)
	toks := strings.Fields(t)
	p := &exprParser{toks: toks}
	v := p.expr()
	return v, p.i == len(p.toks)
}

func (p *exprParser) expr() int {
	v := p.term()
	for p.i < len(p.toks) {
		switch p.toks[p.i] {
		case "+":
			p.i++
			v += p.term()
		case "−":
			p.i++
			v -= p.term()
		default:
			return v
		}
	}
	return v
}

func (p *exprParser) term() int {
	v := p.factor()
	for p.i < len(p.toks) {
		switch p.toks[p.i] {
		case "×":
			p.i++
			v *= p.factor()
		case "÷":
			p.i++
			d := p.factor()
			if d != 0 {
				v /= d
			}
		default:
			return v
		}
	}
	return v
}

func (p *exprParser) factor() int {
	if p.i < len(p.toks) && p.toks[p.i] == "(" {
		p.i++
		v := p.expr()
		if p.i < len(p.toks) && p.toks[p.i] == ")" {
			p.i++
		}
		return v
	}
	if p.i >= len(p.toks) {
		return 0
	}
	n, err := strconv.Atoi(p.toks[p.i])
	if err != nil {
		n = 0
	}
	p.i++
	return n
}

func rational(s string) (int, int, bool) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/") {
		parts := strings.SplitN(s, "/", 2)
		n, err1 := strconv.Atoi(parts[0])
		d, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || d == 0 {
			return 0, 0, false
		}
		return n, d, true
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, 0, false
	}
	return n, 1, true
}

func sameValue(a, b string) bool {
	n1, d1, ok1 := rational(a)
	n2, d2, ok2 := rational(b)
	if !ok1 || !ok2 {
		return false
	}
	return n1*d2 == n2*d1
}

var (
	reArith     = regexp.MustCompile(`^(\d+) ([+\-−×÷]) (\d+) =$`)
	reFrac      = regexp.MustCompile(`^(\d+)/(\d+) ([+−×÷]) (\d+)/(\d+) =$`)
	rePercent   = regexp.MustCompile(`^What is (\d+)% of (\d+)\?$`)
	reWhatPct   = regexp.MustCompile(`^(\d+) is what percent of (\d+)\?$`)
	rePrice     = regexp.MustCompile(`^A price of (\d+) EGP (rises|drops) by (\d+)%\. What is the new price\?$`)
	reGcdLcm    = regexp.MustCompile(`^Find the (GCD|LCM) of (\d+)(?:, (\d+))? and (\d+)\.$`)
	reSquare    = regexp.MustCompile(`^(\d+)² =$`)
	reSqrt      = regexp.MustCompile(`^√(\d+) =$`)
	reCube      = regexp.MustCompile(`^(\d+)³ =$`)
	reCbrt      = regexp.MustCompile(`^∛(\d+) =$`)
	rePower     = regexp.MustCompile(`^(\d+)\^(\d+) =$`)
	reSquares   = regexp.MustCompile(`^(\d+)² \+ (\d+)² =$`)
	reRect      = regexp.MustCompile(`^A rectangle is (\d+) cm long and (\d+) cm wide\. Find its (area|perimeter)\.$`)
	reSquareG   = regexp.MustCompile(`^A square has side (\d+) cm\. Find its area\.$`)
	reTri       = regexp.MustCompile(`^A triangle has base (\d+) cm and height (\d+) cm\. Find its area\.$`)
	reCircleA   = regexp.MustCompile(`^A circle has radius (\d+) cm\. Find its area \(use π = 3\.14\)\.$`)
	reCircleC   = regexp.MustCompile(`^A circle has radius (\d+) cm\. Find its circumference \(use π = 3\.14\)\.$`)
	rePlainExpr = regexp.MustCompile(`^[0-9 (]+[0-9)+\-−×÷ ()=]*=$`)
	reTrap      = regexp.MustCompile(`^A trapezium has parallel sides (\d+) cm and (\d+) cm and height (\d+) cm\. Find its area\.$`)
)

func atoi(t *testing.T, s string) int {
	t.Helper()
	v, err := strconv.Atoi(s)
	if err != nil {
		t.Fatalf("not a number: %q", s)
	}
	return v
}

func numPart(t *testing.T, s string) int {
	t.Helper()
	f := strings.Fields(s)
	if len(f) == 0 {
		t.Fatalf("empty answer")
	}
	v, err := strconv.Atoi(f[0])
	if err != nil {
		t.Fatalf("answer %q does not start with a number", s)
	}
	return v
}

// ---- the checks ----------------------------------------------------------

func checkQuestion(t *testing.T, q Question) {
	t.Helper()
	text, ans := q.Text, q.Answer

	if m := reArith.FindStringSubmatch(text); m != nil {
		a, b := atoi(t, m[1]), atoi(t, m[3])
		var want int
		switch m[2] {
		case "+":
			want = a + b
		case "-", "−":
			want = a - b
		case "×":
			want = a * b
		case "÷":
			if b == 0 || a%b != 0 {
				t.Fatalf("division is not exact: %q", text)
			}
			want = a / b
		}
		if atoi(t, ans) != want {
			t.Fatalf("%q answered %s, want %d", text, ans, want)
		}
		return
	}

	if m := reFrac.FindStringSubmatch(text); m != nil {
		a, d1 := atoi(t, m[1]), atoi(t, m[2])
		b, d2 := atoi(t, m[4]), atoi(t, m[5])
		var n, d int
		switch m[3] {
		case "+":
			n, d = a*d2+b*d1, d1*d2
		case "−":
			n, d = a*d2-b*d1, d1*d2
		case "×":
			n, d = a*b, d1*d2
		case "÷":
			n, d = a*d2, d1*b
		}
		if !sameValue(ans, strconv.Itoa(n)+"/"+strconv.Itoa(d)) {
			t.Fatalf("%q answered %s, want %d/%d", text, ans, n, d)
		}
		return
	}

	if strings.Contains(text, "x") && strings.Contains(text, "=") && strings.HasPrefix(ans, "x = ") {
		parts := strings.SplitN(text, "=", 2)
		a1, b1, ok1 := parseLinear(parts[0])
		a2, b2, ok2 := parseLinear(parts[1])
		if !ok1 || !ok2 || a1 == a2 {
			t.Fatalf("could not read equation %q", text)
		}
		x, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(ans, "x = ")))
		if err != nil {
			t.Fatalf("bad answer %q", ans)
		}
		if a1*x+b1 != a2*x+b2 {
			t.Fatalf("%q: x = %d does not satisfy the equation (%d vs %d)", text, x, a1*x+b1, a2*x+b2)
		}
		return
	}

	if rePlainExpr.MatchString(text) {
		got, ok := evalExpr(strings.TrimSuffix(text, "="))
		if !ok {
			t.Fatalf("could not evaluate %q", text)
		}
		if atoi(t, ans) != got {
			t.Fatalf("%q answered %s, want %d", text, ans, got)
		}
		return
	}

	if m := rePercent.FindStringSubmatch(text); m != nil {
		p, base := atoi(t, m[1]), atoi(t, m[2])
		if base*p%100 != 0 {
			t.Fatalf("%q does not have a whole-number answer", text)
		}
		if atoi(t, ans) != base*p/100 {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}

	if m := reWhatPct.FindStringSubmatch(text); m != nil {
		x, y := atoi(t, m[1]), atoi(t, m[2])
		if atoi(t, strings.TrimSuffix(ans, "%"))*y != x*100 {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}

	if m := rePrice.FindStringSubmatch(text); m != nil {
		base, p := atoi(t, m[1]), atoi(t, m[3])
		want := base + base*p/100
		if m[2] == "drops" {
			want = base - base*p/100
		}
		if numPart(t, ans) != want {
			t.Fatalf("%q answered %s, want %d", text, ans, want)
		}
		return
	}

	if m := reGcdLcm.FindStringSubmatch(text); m != nil {
		a, b := atoi(t, m[2]), atoi(t, m[4])
		want := 0
		if m[1] == "GCD" {
			want = gcd(a, b)
			if m[3] != "" {
				want = gcd(want, atoi(t, m[3]))
			}
		} else {
			want = lcm(a, b)
		}
		if atoi(t, ans) != want {
			t.Fatalf("%q answered %s, want %d", text, ans, want)
		}
		return
	}

	if m := reSquare.FindStringSubmatch(text); m != nil {
		n := atoi(t, m[1])
		if atoi(t, ans) != n*n {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := reSqrt.FindStringSubmatch(text); m != nil {
		n := atoi(t, m[1])
		if atoi(t, ans)*atoi(t, ans) != n {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := reCube.FindStringSubmatch(text); m != nil {
		n := atoi(t, m[1])
		if atoi(t, ans) != n*n*n {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := reCbrt.FindStringSubmatch(text); m != nil {
		n := atoi(t, m[1])
		if atoi(t, ans)*atoi(t, ans)*atoi(t, ans) != n {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := rePower.FindStringSubmatch(text); m != nil {
		n, e := atoi(t, m[1]), atoi(t, m[2])
		want := 1
		for i := 0; i < e; i++ {
			want *= n
		}
		if atoi(t, ans) != want {
			t.Fatalf("%q answered %s, want %d", text, ans, want)
		}
		return
	}
	if m := reSquares.FindStringSubmatch(text); m != nil {
		a, b := atoi(t, m[1]), atoi(t, m[2])
		if atoi(t, ans) != a*a+b*b {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}

	if m := reRect.FindStringSubmatch(text); m != nil {
		l, w := atoi(t, m[1]), atoi(t, m[2])
		want := l * w
		if m[3] == "perimeter" {
			want = 2 * (l + w)
		}
		if numPart(t, ans) != want {
			t.Fatalf("%q answered %s, want %d", text, ans, want)
		}
		return
	}
	if m := reSquareG.FindStringSubmatch(text); m != nil {
		s := atoi(t, m[1])
		if numPart(t, ans) != s*s {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := reTri.FindStringSubmatch(text); m != nil {
		b, h := atoi(t, m[1]), atoi(t, m[2])
		if b*h%2 != 0 {
			t.Fatalf("%q has a fractional area", text)
		}
		if numPart(t, ans) != b*h/2 {
			t.Fatalf("%q answered %s", text, ans)
		}
		return
	}
	if m := reCircleA.FindStringSubmatch(text); m != nil {
		r := atoi(t, m[1])
		want := 3.14 * float64(r) * float64(r)
		if got, _ := strconv.ParseFloat(strings.Fields(ans)[0], 64); got < want-0.02 || got > want+0.02 {
			t.Fatalf("%q answered %s, want %.2f", text, ans, want)
		}
		return
	}
	if m := reCircleC.FindStringSubmatch(text); m != nil {
		r := atoi(t, m[1])
		want := 2 * 3.14 * float64(r)
		if got, _ := strconv.ParseFloat(strings.Fields(ans)[0], 64); got < want-0.02 || got > want+0.02 {
			t.Fatalf("%q answered %s, want %.2f", text, ans, want)
		}
		return
	}
	if m := reTrap.FindStringSubmatch(text); m != nil {
		a, b, h := atoi(t, m[1]), atoi(t, m[2]), atoi(t, m[3])
		want := float64(a+b) * float64(h) / 2
		if got, _ := strconv.ParseFloat(strings.Fields(ans)[0], 64); got != want {
			t.Fatalf("%q answered %s, want %v", text, ans, want)
		}
		return
	}

	t.Fatalf("unrecognised question: %q -> %q", text, ans)
}

func TestAnswersAreCorrect(t *testing.T) {
	for _, topic := range Topics {
		for _, level := range Levels {
			for seed := int64(1); seed <= 6; seed++ {
				s := Generate(Options{Topic: topic, Level: level, Count: 30, Columns: 2, Seed: seed, Key: true})
				if len(s.Questions) != 30 {
					t.Fatalf("%s/%s seed %d: got %d questions", topic, level, seed, len(s.Questions))
				}
				seen := map[string]bool{}
				for _, q := range s.Questions {
					if q.Text == "" || q.Answer == "" {
						t.Fatalf("%s/%s seed %d: empty question or answer", topic, level, seed)
					}
					if seen[q.Text] {
						t.Fatalf("%s/%s seed %d: repeated question %q", topic, level, seed, q.Text)
					}
					seen[q.Text] = true
					checkQuestion(t, q)
				}
			}
		}
	}
}

func TestSameSeedSameSheet(t *testing.T) {
	a := Generate(Options{Topic: "geometry", Level: "hard", Count: 20, Seed: 99})
	b := Generate(Options{Topic: "geometry", Level: "hard", Count: 20, Seed: 99})
	for i := range a.Questions {
		if a.Questions[i] != b.Questions[i] {
			t.Fatalf("question %d differs between two runs with the same seed", i)
		}
	}
	c := Generate(Options{Topic: "geometry", Level: "hard", Count: 20, Seed: 100})
	same := true
	for i := range a.Questions {
		if a.Questions[i] != c.Questions[i] {
			same = false
		}
	}
	if same {
		t.Fatalf("a different seed produced an identical sheet")
	}
}

func TestPDFBuilds(t *testing.T) {
	for _, topic := range Topics {
		for _, columns := range []int{1, 2, 3} {
			s := Generate(Options{Topic: topic, Level: "hard", Count: 50, Columns: columns, Seed: 3, Key: true})
			data, err := BuildPDF(s)
			if err != nil {
				t.Fatalf("%s with %d columns: %v", topic, columns, err)
			}
			if len(data) < 2000 || string(data[:5]) != "%PDF-" {
				t.Fatalf("%s with %d columns: output is not a PDF", topic, columns)
			}
		}
	}
}

func TestLevelsDiffer(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	easy, _ := arithmetic(r, 1)
	hard, _ := arithmetic(r, 3)
	if easy == hard {
		t.Fatalf("easy and hard arithmetic produced the same question")
	}
}
