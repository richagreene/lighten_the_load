package main

import (
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"
)

//go:embed templates/day.html
var templateFS embed.FS

var dayTmpl = template.Must(template.New("day.html").Funcs(template.FuncMap{
	"chip": chipLabel,
}).ParseFS(templateFS, "templates/day.html"))

func chipLabel(min int) string {
	switch min {
	case 60:
		return "1h"
	case 120:
		return "2h"
	default:
		return strconv.Itoa(min) + "m"
	}
}

// segmentForHour picks where a capture lands by when it happens. This is a
// capture default only — segments themselves carry no clock times.
func segmentForHour(h int) string {
	switch {
	case h < 12:
		return "morning"
	case h < 17:
		return "afternoon"
	default:
		return "evening"
	}
}

type server struct {
	store *Store
	now   func() time.Time
}

func (sv *server) today() string { return sv.now().Format(dateLayout) }

type segmentView struct {
	Name  string
	Label string
	Tasks []Task
}

type dayView struct {
	DateLabel string
	Segments  []segmentView
}

func (sv *server) handleDay(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	today := sv.today()
	// Serve before being summoned: the draft is current before it renders.
	if err := sv.store.AdvanceToToday(today); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	bySegment, err := sv.store.TasksForDay(today)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	view := dayView{DateLabel: sv.now().Format("Monday, January 2")}
	labels := map[string]string{"morning": "Morning", "afternoon": "Afternoon", "evening": "Evening"}
	for _, seg := range segments {
		view.Segments = append(view.Segments, segmentView{
			Name: seg, Label: labels[seg], Tasks: bySegment[seg],
		})
	}
	if err := dayTmpl.Execute(w, view); err != nil {
		log.Printf("render: %v", err)
	}
}

func (sv *server) handleCapture(w http.ResponseWriter, r *http.Request) {
	title := r.PostFormValue("title")
	if title == "" {
		// Nothing typed, nothing saved, nothing said.
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	dur, err := strconv.Atoi(r.PostFormValue("duration"))
	if err != nil || !validDuration(dur) {
		http.Error(w, "duration must be one of the four chips", http.StatusBadRequest)
		return
	}
	if _, err := sv.store.CreateTask(title, dur, sv.today(), segmentForHour(sv.now().Hour())); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// taskAction wraps the one-tap row actions: done, defer to tomorrow, kill.
func (sv *server) taskAction(fn func(id int64) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
		if err != nil {
			http.Error(w, "bad task id", http.StatusBadRequest)
			return
		}
		if err := fn(id); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "lighten.db", "path to the SQLite file")
	flag.Parse()

	store, err := OpenStore(*dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	sv := &server{store: store, now: time.Now}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", sv.handleDay)
	mux.HandleFunc("POST /capture", sv.handleCapture)
	mux.HandleFunc("POST /done", sv.taskAction(store.MarkDone))
	mux.HandleFunc("POST /kill", sv.taskAction(store.Kill))
	mux.HandleFunc("POST /defer", sv.taskAction(func(id int64) error {
		tomorrow := sv.now().AddDate(0, 0, 1).Format(dateLayout)
		return store.Defer(id, tomorrow)
	}))

	log.Printf("lighten listening on %s (db: %s)", *addr, *dbPath)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
