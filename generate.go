package main

import (
	"fmt"
	"math"
	"math/rand"
	"strconv"
)

// Options describes one worksheet request.
type Options struct {
	Topic   string `json:"topic"`
	Level   string `json:"level"`
	Count   int    `json:"count"`
	Columns int    `json:"columns"`
	Seed    int64  `json:"seed"`
	Key     bool   `json:"key"`
	Title   string `json:"title"`
}

// Question is one exercise with its answer.
type Question struct {
	Text   string `json:"text"`
	Answer string `json:"answer"`
}

// Sheet is a finished worksheet.
type Sheet struct {
	Title     string     `json:"title"`
	Subtitle  string     `json:"subtitle"`
	Topic     string     `json:"topic"`
	TopicName string     `json:"topic_name"`
	Level     string     `json:"level"`
	LevelName string     `json:"level_name"`
	Seed      int64      `json:"seed"`
	Columns   int        `json:"columns"`
	ShowKey   bool       `json:"key"`
	Questions []Question `json:"questions"`
}

// Topics lists the supported worksheet subjects.
var Topics = []string{"arithmetic", "fractions", "percents", "equations", "orderops", "gcdlcm", "powers", "geometry"}

// Levels lists the supported difficulty names.
var Levels = []string{"easy", "medium", "hard"}

var topicNames = map[string]string{
	"arithmetic": "Arithmetic",
	"fractions":  "Fractions",
	"percents":   "Percentages",
	"equations":  "Linear Equations",
	"orderops":   "Order of Operations",
	"gcdlcm":     "GCD and LCM",
	"powers":     "Powers and Roots",
	"geometry":   "Geometry",
}

var levelNames = map[string]string{"easy": "Easy", "medium": "Medium", "hard": "Hard"}

// TopicName returns the display name of a topic.
func TopicName(t string) string {
	if n, ok := topicNames[t]; ok {
		return n
	}
	return topicNames["arithmetic"]
}

// LevelName returns the display name of a level.
func LevelName(l string) string {
	if n, ok := levelNames[l]; ok {
		return n
	}
	return levelNames["medium"]
}

func levelIndex(l string) int {
	switch l {
	case "easy":
		return 1
	case "hard":
		return 3
	}
	return 2
}

// Normalize fills defaults and clamps values into the supported range.
func Normalize(o Options) Options {
	if _, ok := topicNames[o.Topic]; !ok {
		o.Topic = "arithmetic"
	}
	if _, ok := levelNames[o.Level]; !ok {
		o.Level = "medium"
	}
	if o.Title == "" {
		o.Title = "Mathematics Practice"
	}
	if len(o.Title) > 60 {
		o.Title = o.Title[:60]
	}
	if o.Count <= 0 {
		o.Count = 20
	}
	if o.Count > 60 {
		o.Count = 60
	}
	if o.Columns < 1 || o.Columns > 3 {
		o.Columns = 2
	}
	return o
}

// Generate builds a worksheet for the given options.
func Generate(o Options) Sheet {
	o = Normalize(o)
	r := rand.New(rand.NewSource(o.Seed))
	lvl := levelIndex(o.Level)

	questions := make([]Question, 0, o.Count)
	seen := make(map[string]bool, o.Count*2)
	for attempts := 0; len(questions) < o.Count && attempts < 6000; attempts++ {
		text, answer := ask(o.Topic, r, lvl)
		if text == "" || answer == "" {
			continue
		}
		if seen[text] && attempts < 5000 {
			continue
		}
		seen[text] = true
		questions = append(questions, Question{Text: text, Answer: answer})
	}
	for len(questions) < o.Count && len(questions) > 0 {
		questions = append(questions, questions[len(questions)%o.Count])
	}

	subtitle := fmt.Sprintf("%s  ·  %s  ·  %d questions", TopicName(o.Topic), LevelName(o.Level), len(questions))

	return Sheet{
		Title:     o.Title,
		Subtitle:  subtitle,
		Topic:     o.Topic,
		TopicName: TopicName(o.Topic),
		Level:     o.Level,
		LevelName: LevelName(o.Level),
		Seed:      o.Seed,
		Columns:   o.Columns,
		ShowKey:   o.Key,
		Questions: questions,
	}
}

func ask(topic string, r *rand.Rand, lvl int) (string, string) {
	switch topic {
	case "fractions":
		return fractions(r, lvl)
	case "percents":
		return percents(r, lvl)
	case "equations":
		return equations(r, lvl)
	case "orderops":
		return orderops(r, lvl)
	case "gcdlcm":
		return gcdlcm(r, lvl)
	case "powers":
		return powers(r, lvl)
	case "geometry":
		return geometry(r, lvl)
	}
	return arithmetic(r, lvl)
}

func arithmetic(r *rand.Rand, lvl int) (string, string) {
	op := r.Intn(4)
	switch lvl {
	case 1:
		switch op {
		case 0:
			a, b := 2+r.Intn(19), 2+r.Intn(19)
			return fmt.Sprintf("%d + %d =", a, b), strconv.Itoa(a + b)
		case 1:
			a := 12 + r.Intn(38)
			b := 2 + r.Intn(a-3)
			return fmt.Sprintf("%d − %d =", a, b), strconv.Itoa(a - b)
		case 2:
			a, b := 2+r.Intn(8), 2+r.Intn(8)
			return fmt.Sprintf("%d × %d =", a, b), strconv.Itoa(a * b)
		default:
			b := 2 + r.Intn(8)
			q := 2 + r.Intn(8)
			return fmt.Sprintf("%d ÷ %d =", b*q, b), strconv.Itoa(q)
		}
	case 3:
		switch op {
		case 0:
			a, b := 120+r.Intn(800), 120+r.Intn(800)
			return fmt.Sprintf("%d + %d =", a, b), strconv.Itoa(a + b)
		case 1:
			a := 300 + r.Intn(700)
			b := 105 + r.Intn(a-200)
			return fmt.Sprintf("%d − %d =", a, b), strconv.Itoa(a - b)
		case 2:
			a, b := 12+r.Intn(88), 12+r.Intn(88)
			return fmt.Sprintf("%d × %d =", a, b), strconv.Itoa(a * b)
		default:
			b := 11 + r.Intn(30)
			q := 4 + r.Intn(40)
			return fmt.Sprintf("%d ÷ %d =", b*q, b), strconv.Itoa(q)
		}
	}
	switch op {
	case 0:
		a, b := 15+r.Intn(85), 15+r.Intn(85)
		return fmt.Sprintf("%d + %d =", a, b), strconv.Itoa(a + b)
	case 1:
		a := 40 + r.Intn(60)
		b := 11 + r.Intn(a-15)
		return fmt.Sprintf("%d − %d =", a, b), strconv.Itoa(a - b)
	case 2:
		a, b := 11+r.Intn(19), 3+r.Intn(8)
		return fmt.Sprintf("%d × %d =", a, b), strconv.Itoa(a * b)
	default:
		b := 3 + r.Intn(8)
		q := 4 + r.Intn(20)
		return fmt.Sprintf("%d ÷ %d =", b*q, b), strconv.Itoa(q)
	}
}

func gcd(a, b int) int {
	a, b = absInt(a), absInt(b)
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b int) int {
	if a == 0 || b == 0 {
		return 0
	}
	return absInt(a*b) / gcd(a, b)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func reducedFraction(r *rand.Rand, maxD int) (int, int) {
	for i := 0; i < 60; i++ {
		d := 2 + r.Intn(maxD-1)
		n := 1 + r.Intn(d-1)
		if gcd(n, d) == 1 {
			return n, d
		}
	}
	return 1, 2
}

func fracStr(n, d int) string {
	if d == 0 {
		return "undefined"
	}
	if d < 0 {
		n, d = -n, -d
	}
	g := gcd(n, d)
	if g != 0 {
		n, d = n/g, d/g
	}
	if d == 1 {
		return strconv.Itoa(n)
	}
	return fmt.Sprintf("%d/%d", n, d)
}

func fractions(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		d := 4 + r.Intn(6)
		a := 1 + r.Intn(d-1)
		b := 1 + r.Intn(d-1)
		if r.Intn(2) == 0 {
			return fmt.Sprintf("%d/%d + %d/%d =", a, d, b, d), fracStr(a+b, d)
		}
		if a < b {
			a, b = b, a
		}
		if a == b {
			b = 1
		}
		return fmt.Sprintf("%d/%d − %d/%d =", a, d, b, d), fracStr(a-b, d)
	case 3:
		a, d1 := reducedFraction(r, 9)
		b, d2 := reducedFraction(r, 9)
		if r.Intn(2) == 0 {
			return fmt.Sprintf("%d/%d × %d/%d =", a, d1, b, d2), fracStr(a*b, d1*d2)
		}
		return fmt.Sprintf("%d/%d ÷ %d/%d =", a, d1, b, d2), fracStr(a*d2, d1*b)
	}
	a, d1 := reducedFraction(r, 9)
	b, d2 := reducedFraction(r, 9)
	for d1 == d2 {
		b, d2 = reducedFraction(r, 9)
	}
	if r.Intn(2) == 0 {
		return fmt.Sprintf("%d/%d + %d/%d =", a, d1, b, d2), fracStr(a*d2+b*d1, d1*d2)
	}
	return fmt.Sprintf("%d/%d − %d/%d =", a, d1, b, d2), fracStr(a*d2-b*d1, d1*d2)
}

func percents(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		base := 20 * (2 + r.Intn(9))
		p := []int{10, 20, 25, 50}[r.Intn(4)]
		return fmt.Sprintf("What is %d%% of %d?", p, base), strconv.Itoa(base * p / 100)
	case 3:
		base := 20 * (2 + r.Intn(24))
		p := []int{5, 10, 15, 20, 25, 30, 40, 50, 60, 75}[r.Intn(10)]
		if r.Intn(2) == 0 {
			return fmt.Sprintf("%d is what percent of %d?", base*p/100, base), strconv.Itoa(p) + "%"
		}
		if r.Intn(2) == 0 {
			return fmt.Sprintf("A price of %d EGP rises by %d%%. What is the new price?", base, p), strconv.Itoa(base+base*p/100) + " EGP"
		}
		return fmt.Sprintf("A price of %d EGP drops by %d%%. What is the new price?", base, p), strconv.Itoa(base-base*p/100) + " EGP"
	}
	base := 20 * (2 + r.Intn(24))
	p := 5 * (1 + r.Intn(19))
	return fmt.Sprintf("What is %d%% of %d?", p, base), strconv.Itoa(base * p / 100)
}

func coef(a int) string {
	switch a {
	case 1:
		return ""
	case -1:
		return "−"
	}
	return strconv.Itoa(a)
}

func term(v int) string {
	if v < 0 {
		return fmt.Sprintf("− %d", -v)
	}
	return fmt.Sprintf("+ %d", v)
}

func equations(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		if r.Intn(2) == 0 {
			a := 3 + r.Intn(28)
			b := 3 + r.Intn(28)
			return fmt.Sprintf("x + %d = %d", a, b), fmt.Sprintf("x = %d", b-a)
		}
		a := 2 + r.Intn(8)
		x := 2 + r.Intn(11)
		return fmt.Sprintf("%dx = %d", a, a*x), fmt.Sprintf("x = %d", x)
	case 3:
		a := 2 + r.Intn(8)
		c := 1 + r.Intn(8)
		for c == a {
			c = 1 + r.Intn(8)
		}
		x := -9 + r.Intn(18)
		if x >= 0 {
			x++
		}
		b := 1 + r.Intn(20)
		d := a*x + b - c*x
		return fmt.Sprintf("%sx %s = %sx %s", coef(a), term(b), coef(c), term(d)), fmt.Sprintf("x = %d", x)
	}
	a := 2 + r.Intn(8)
	x := -9 + r.Intn(19)
	b := 1 + r.Intn(20)
	c := a*x + b
	return fmt.Sprintf("%sx %s = %d", coef(a), term(b), c), fmt.Sprintf("x = %d", x)
}

func orderops(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		a, b, c := 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9)
		switch r.Intn(3) {
		case 0:
			return fmt.Sprintf("%d + %d × %d =", a, b, c), strconv.Itoa(a + b*c)
		case 1:
			return fmt.Sprintf("%d × %d − %d =", a, b, c), strconv.Itoa(a*b - c)
		default:
			return fmt.Sprintf("(%d + %d) × %d =", a, b, c), strconv.Itoa((a + b) * c)
		}
	case 3:
		a, b, c, d, e := 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9)
		switch r.Intn(3) {
		case 0:
			return fmt.Sprintf("(%d + %d) × %d − %d =", a, b, c, d), strconv.Itoa((a+b)*c - d)
		case 1:
			q := 2 + r.Intn(9)
			return fmt.Sprintf("%d ÷ %d × (%d + %d) =", q*d, d, a, b), strconv.Itoa(q * (a + b))
		default:
			return fmt.Sprintf("%d × %d − %d × %d + %d =", a, b, c, d, e), strconv.Itoa(a*b - c*d + e)
		}
	}
	a, b, c, d := 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9), 2+r.Intn(9)
	switch r.Intn(3) {
	case 0:
		return fmt.Sprintf("%d + %d × %d − %d =", a, b, c, d), strconv.Itoa(a + b*c - d)
	case 1:
		return fmt.Sprintf("%d × %d + %d × %d =", a, b, c, d), strconv.Itoa(a*b + c*d)
	default:
		q := 2 + r.Intn(8)
		return fmt.Sprintf("%d ÷ %d + %d × %d =", q*d, d, a, b), strconv.Itoa(q + a*b)
	}
}

func gcdlcm(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		a := 4 + r.Intn(40)
		b := 4 + r.Intn(40)
		if r.Intn(2) == 0 {
			return fmt.Sprintf("Find the GCD of %d and %d.", a, b), strconv.Itoa(gcd(a, b))
		}
		return fmt.Sprintf("Find the LCM of %d and %d.", a, b), strconv.Itoa(lcm(a, b))
	case 3:
		if r.Intn(2) == 0 {
			a := 12 + r.Intn(90)
			b := 12 + r.Intn(90)
			c := 12 + r.Intn(90)
			return fmt.Sprintf("Find the GCD of %d, %d and %d.", a, b, c), strconv.Itoa(gcd(gcd(a, b), c))
		}
		a := 12 + r.Intn(80)
		b := 12 + r.Intn(80)
		return fmt.Sprintf("Find the LCM of %d and %d.", a, b), strconv.Itoa(lcm(a, b))
	}
	a := 12 + r.Intn(90)
	b := 12 + r.Intn(90)
	if r.Intn(2) == 0 {
		return fmt.Sprintf("Find the GCD of %d and %d.", a, b), strconv.Itoa(gcd(a, b))
	}
	return fmt.Sprintf("Find the LCM of %d and %d.", a, b), strconv.Itoa(lcm(a, b))
}

func powers(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		if r.Intn(2) == 0 {
			n := 2 + r.Intn(19)
			return fmt.Sprintf("%d² =", n), strconv.Itoa(n * n)
		}
		m := 2 + r.Intn(19)
		return fmt.Sprintf("√%d =", m*m), strconv.Itoa(m)
	case 3:
		switch r.Intn(3) {
		case 0:
			n := 2 + r.Intn(11)
			e := 4 + r.Intn(3)
			v := 1
			for i := 0; i < e; i++ {
				v *= n
			}
			return fmt.Sprintf("%d^%d =", n, e), strconv.Itoa(v)
		case 1:
			m := 2 + r.Intn(11)
			return fmt.Sprintf("∛%d =", m*m*m), strconv.Itoa(m)
		default:
			n := 2 + r.Intn(14)
			m := 2 + r.Intn(14)
			return fmt.Sprintf("%d² + %d² =", n, m), strconv.Itoa(n*n + m*m)
		}
	}
	switch r.Intn(3) {
	case 0:
		n := 2 + r.Intn(29)
		return fmt.Sprintf("%d² =", n), strconv.Itoa(n * n)
	case 1:
		m := 2 + r.Intn(24)
		return fmt.Sprintf("√%d =", m*m), strconv.Itoa(m)
	default:
		n := 2 + r.Intn(11)
		return fmt.Sprintf("%d³ =", n), strconv.Itoa(n * n * n)
	}
}

func fmtNum(v float64) string {
	s := strconv.FormatFloat(math.Round(v*100)/100, 'f', -1, 64)
	if s == "-0" {
		s = "0"
	}
	return s
}

func geometry(r *rand.Rand, lvl int) (string, string) {
	switch lvl {
	case 1:
		l := 3 + r.Intn(12)
		w := 2 + r.Intn(10)
		if r.Intn(2) == 0 {
			return fmt.Sprintf("A rectangle is %d cm long and %d cm wide. Find its area.", l, w), strconv.Itoa(l*w) + " cm²"
		}
		return fmt.Sprintf("A rectangle is %d cm long and %d cm wide. Find its perimeter.", l, w), strconv.Itoa(2*(l+w)) + " cm"
	case 3:
		switch r.Intn(3) {
		case 0:
			r1 := 2 + r.Intn(9)
			return fmt.Sprintf("A circle has radius %d cm. Find its area (use π = 3.14).", r1), fmtNum(3.14*float64(r1)*float64(r1)) + " cm²"
		case 1:
			r1 := 2 + r.Intn(9)
			return fmt.Sprintf("A circle has radius %d cm. Find its circumference (use π = 3.14).", r1), fmtNum(2*3.14*float64(r1)) + " cm"
		default:
			a, b, h := 4+r.Intn(10), 4+r.Intn(10), 2+r.Intn(8)
			return fmt.Sprintf("A trapezium has parallel sides %d cm and %d cm and height %d cm. Find its area.", a, b, h), fmtNum(float64(a+b)*float64(h)/2) + " cm²"
		}
	}
	if r.Intn(2) == 0 {
		b := 4 + r.Intn(16)
		h := 2 + r.Intn(12)
		if b*h%2 != 0 {
			h++
		}
		return fmt.Sprintf("A triangle has base %d cm and height %d cm. Find its area.", b, h), strconv.Itoa(b*h/2) + " cm²"
	}
	side := 3 + r.Intn(10)
	return fmt.Sprintf("A square has side %d cm. Find its area.", side), strconv.Itoa(side*side) + " cm²"
}
