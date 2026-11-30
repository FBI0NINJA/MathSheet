package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"
	"time"

)

//go:embed index.html
var indexHTML []byte

const idleLimit = 45 * time.Minute

func main() {
	pdfOut := flag.String("pdf", "", "write a worksheet PDF to this path and exit")
	topic := flag.String("topic", "arithmetic", "topic: arithmetic, fractions, percents, equations, orderops, gcdlcm, powers, geometry")
	level := flag.String("level", "medium", "level: easy, medium, hard")
	count := flag.Int("count", 20, "number of questions (1-60)")
	columns := flag.Int("columns", 2, "print columns (1-3)")
	seed := flag.Int64("seed", 0, "random seed; the same seed gives the same sheet")
	key := flag.Bool("key", true, "include the answer key page")
	title := flag.String("title", "", "worksheet title")
	port := flag.Int("port", 0, "port for the app window (0 picks a free one)")
	noBrowser := flag.Bool("no-browser", false, "do not open the browser on start")
	flag.Parse()

	opts := Options{Topic: *topic, Level: *level, Count: *count, Columns: *columns, Seed: *seed, Key: *key, Title: *title}

	if *pdfOut != "" {
		s := Generate(opts)
		data, err := BuildPDF(s)
		if err != nil {
			fmt.Fprintln(os.Stderr, "could not build the PDF:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(*pdfOut, data, 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "could not write the PDF:", err)
			os.Exit(1)
		}
		fmt.Printf("Saved %s with %d questions.\n", *pdfOut, len(s.Questions))
		return
	}

	if err := serve(*port, *noBrowser); err != nil {
		fmt.Fprintln(os.Stderr, "MathSheet could not start:", err)
		os.Exit(1)
	}
}

type server struct {
	mu   sync.Mutex
	last time.Time
}

func (s *server) touch() {
	s.mu.Lock()
	s.last = time.Now()
	s.mu.Unlock()
}

func (s *server) idleFor() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	return time.Since(s.last)
}

func serve(port int, noBrowser bool) error {
	hideConsole()

	addr := fmt.Sprintf("127.0.0.1:%d", port)
	ln, err := net.Listen("tcp", addr)
	if err != nil && port != 0 {
		return err
	}
	if err != nil {
		ln, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return err
		}
	}
	url := "http://" + ln.Addr().String() + "/"

	srv := &server{last: time.Now()}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})

	mux.HandleFunc("/api/preview", func(w http.ResponseWriter, r *http.Request) {
		srv.touch()
		var opts Options
		if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		writeJSON(w, Generate(opts))
	})

	mux.HandleFunc("/api/pdf", func(w http.ResponseWriter, r *http.Request) {
		srv.touch()
		var opts Options
		if err := json.NewDecoder(r.Body).Decode(&opts); err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		s := Generate(opts)
		data, err := BuildPDF(s)
		if err != nil {
			http.Error(w, "could not build the PDF", http.StatusInternalServerError)
			return
		}
		name := fmt.Sprintf("%s-%s-%d.pdf", slug(s.TopicName), s.LevelName, s.Seed)
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", name))
		w.Write(data)
	})

	mux.HandleFunc("/api/quit", func(w http.ResponseWriter, r *http.Request) {
		srv.touch()
		w.Write([]byte(`{"ok":true}`))
		go func() {
			time.Sleep(300 * time.Millisecond)
			os.Exit(0)
		}()
	})

	httpSrv := &http.Server{Handler: mux}

	go func() {
		for range time.Tick(time.Minute) {
			if srv.idleFor() > idleLimit {
				os.Exit(0)
			}
		}
	}()

	fmt.Println("MathSheet is running at", url)
	fmt.Println("Close the browser tab when you are done; the app stops on its own after a while.")
	if !noBrowser {
		openBrowser(url)
	}
	return httpSrv.Serve(ln)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}

func slug(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r >= 'A' && r <= 'Z' {
			out = append(out, r+32)
			continue
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			out = append(out, r)
			continue
		}
		out = append(out, '-')
	}
	return string(out)
}

func openBrowser(url string) {
	if runtime.GOOS == "windows" {
		openURLWindows(url)
		return
	}
	for _, name := range []string{"xdg-open", "open"} {
		if _, err := exec.LookPath(name); err == nil {
			exec.Command(name, url).Start()
			return
		}
	}
	log.Println("open this address in your browser:", url)
}
