package main

import (
	"embed"
	"flag"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

//go:embed templates/day.html templates/settings.html
var templateFS embed.FS

var tmpl = template.Must(template.New("").Funcs(template.FuncMap{
	"chip":  chipLabel,
	"wdays": weekdayLabel,
}).ParseFS(templateFS, "templates/*.html"))

// weekdayOrder is Monday-first for display; BitIndex is int(time.Weekday).
type weekday struct {
	BitIndex int
	Label    string
}

var weekdayOrder = []weekday{
	{1, "Mon"}, {2, "Tue"}, {3, "Wed"}, {4, "Thu"}, {5, "Fri"}, {6, "Sat"}, {0, "Sun"},
}

func weekdayLabel(mask int) string {
	if mask&weekdaysAll == weekdaysAll {
		return "Every day"
	}
	var parts []string
	for _, wd := range weekdayOrder {
		if mask&(1<<wd.BitIndex) != 0 {
			parts = append(parts, wd.Label)
		}
	}
	return strings.Join(parts, " ")
}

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
	Name   string
	Label  string
	Blocks []Block
	Tasks  []Task
}

type dayView struct {
	DateLabel  string
	Date       string
	IsToday    bool
	Committed  bool
	Meter      meter
	Segments   []segmentView
	Domains    []string
	Chips      []int
	Back       string // where row actions return to
	ActiveLine string // the protocol line in introduction, "" once done
	Question   bool   // day 15+: append the affirmation to the morning confirm
	QuestionOn int    // which line the affirmation is about (double-tap guard)
	Cues       []cueView
}

var segmentLabels = map[string]string{
	"morning": "Morning", "afternoon": "Afternoon", "evening": "Evening",
}

func (sv *server) renderDay(w http.ResponseWriter, date string, isToday bool, back string) {
	view, err := sv.buildDayView(date, isToday, back)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "day.html", view); err != nil {
		log.Printf("render: %v", err)
	}
}

func (sv *server) buildDayView(date string, isToday bool, back string) (dayView, error) {
	// Serve before being summoned: the draft is current before it renders.
	if err := sv.store.AdvanceToToday(sv.today()); err != nil {
		return dayView{}, err
	}
	bySegment, err := sv.store.TasksForDay(date)
	if err != nil {
		return dayView{}, err
	}
	dayStart, err := sv.store.Setting("day_start")
	if err != nil {
		return dayView{}, err
	}
	dayEnd, err := sv.store.Setting("day_end")
	if err != nil {
		return dayView{}, err
	}
	avail, err := availableMinutes(dayStart, dayEnd)
	if err != nil {
		return dayView{}, err
	}
	planned, err := sv.store.PlannedMinutes(date)
	if err != nil {
		return dayView{}, err
	}
	blockMin, err := sv.store.BlockMinutes(date)
	if err != nil {
		return dayView{}, err
	}
	blocksBySegment, err := sv.store.BlocksForDay(date)
	if err != nil {
		return dayView{}, err
	}
	committed, err := sv.store.IsCommitted(date)
	if err != nil {
		return dayView{}, err
	}
	domainsRaw, err := sv.store.Setting("domains")
	if err != nil {
		return dayView{}, err
	}
	d, err := time.Parse(dateLayout, date)
	if err != nil {
		return dayView{}, err
	}
	label := d.Format("Monday, January 2")
	if !isToday {
		label = "Tomorrow · " + label
	}
	view := dayView{
		DateLabel: label,
		Date:      date,
		IsToday:   isToday,
		Committed: committed,
		Meter:     buildMeter(planned+blockMin, avail),
		Domains:   splitDomains(domainsRaw),
		Chips:     []int{15, 30, 60, 120},
		Back:      back,
	}
	for _, seg := range segments {
		view.Segments = append(view.Segments, segmentView{
			Name: seg, Label: segmentLabels[seg],
			Blocks: blocksBySegment[seg], Tasks: bySegment[seg],
		})
	}
	if isToday {
		line, since, err := sv.store.ProtocolState(date)
		if err != nil {
			return dayView{}, err
		}
		if line <= len(ladder) {
			view.ActiveLine = ladder[line-1].text
			view.Question = questionDue(line, since, date)
			view.QuestionOn = line
		}
		s, err := parseHM(dayStart)
		if err != nil {
			return dayView{}, err
		}
		e, err := parseHM(dayEnd)
		if err != nil {
			return dayView{}, err
		}
		now := sv.now()
		view.Cues = cuesFor(line, now.Hour()*60+now.Minute(), s, e, dayStart)
	}
	return view, nil
}

func (sv *server) handleToday(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	sv.renderDay(w, sv.today(), true, "/")
}

func (sv *server) handleTomorrow(w http.ResponseWriter, r *http.Request) {
	tomorrow := sv.now().AddDate(0, 0, 1).Format(dateLayout)
	sv.renderDay(w, tomorrow, false, "/tomorrow")
}

// back returns where a POST should land afterward; only in-app paths pass.
func back(r *http.Request) string {
	if b := r.PostFormValue("back"); b == "/tomorrow" {
		return b
	}
	return "/"
}

func (sv *server) handleCapture(w http.ResponseWriter, r *http.Request) {
	title := r.PostFormValue("title")
	if title == "" {
		// Nothing typed, nothing saved, nothing said.
		http.Redirect(w, r, back(r), http.StatusSeeOther)
		return
	}
	dur, err := strconv.Atoi(r.PostFormValue("duration"))
	if err != nil || !validDuration(dur) {
		http.Error(w, "duration must be one of the four chips", http.StatusBadRequest)
		return
	}
	date, segment := sv.today(), segmentForHour(sv.now().Hour())
	if back(r) == "/tomorrow" {
		// Captured while looking at tomorrow: lands there, reviewed at
		// morning confirm, so it starts the day.
		date, segment = sv.now().AddDate(0, 0, 1).Format(dateLayout), "morning"
	}
	if _, err := sv.store.CreateTask(title, dur, date, segment, r.PostFormValue("domain")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, back(r), http.StatusSeeOther)
}

func (sv *server) handleCommit(w http.ResponseWriter, r *http.Request) {
	if err := sv.store.CommitDay(sv.today(), sv.now().Format(time.RFC3339)); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (sv *server) handleDuration(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad task id", http.StatusBadRequest)
		return
	}
	min, err := strconv.Atoi(r.PostFormValue("minutes"))
	if err != nil {
		http.Error(w, "bad duration", http.StatusBadRequest)
		return
	}
	if err := sv.store.SetDuration(id, min); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, back(r), http.StatusSeeOther)
}

func (sv *server) handleSegment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad task id", http.StatusBadRequest)
		return
	}
	if err := sv.store.SetSegment(id, r.PostFormValue("segment")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, back(r), http.StatusSeeOther)
}

func (sv *server) handleMove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad task id", http.StatusBadRequest)
		return
	}
	if err := sv.store.Move(id, r.PostFormValue("dir") == "up"); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, back(r), http.StatusSeeOther)
}

type settingsView struct {
	DayStart, DayEnd, Domains string
	Blocks                    []Block
	Chips                     []int
	SegmentNames              []string
	Weekdays                  []weekday
}

func (sv *server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		for _, key := range []string{"day_start", "day_end"} {
			if v := r.PostFormValue(key); v != "" {
				if _, err := parseHM(v); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				if err := sv.store.SetSetting(key, v); err != nil {
					http.Error(w, err.Error(), http.StatusInternalServerError)
					return
				}
			}
		}
		if err := sv.store.SetSetting("domains", r.PostFormValue("domains")); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	view := settingsView{Chips: []int{15, 30, 60, 120}, SegmentNames: segments, Weekdays: weekdayOrder}
	var err error
	if view.DayStart, err = sv.store.Setting("day_start"); err == nil {
		if view.DayEnd, err = sv.store.Setting("day_end"); err == nil {
			if view.Domains, err = sv.store.Setting("domains"); err == nil {
				view.Blocks, err = sv.store.ListBlocks()
			}
		}
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "settings.html", view); err != nil {
		log.Printf("render: %v", err)
	}
}

func (sv *server) handleBlockAdd(w http.ResponseWriter, r *http.Request) {
	title := r.PostFormValue("title")
	if title == "" {
		http.Redirect(w, r, "/settings", http.StatusSeeOther)
		return
	}
	dur, err := strconv.Atoi(r.PostFormValue("duration"))
	if err != nil || !validDuration(dur) {
		http.Error(w, "duration must be one of the four chips", http.StatusBadRequest)
		return
	}
	mask := 0
	for _, v := range r.PostForm["wd"] {
		bit, err := strconv.Atoi(v)
		if err == nil && bit >= 0 && bit < 7 {
			mask |= 1 << bit
		}
	}
	if _, err := sv.store.CreateBlock(title, dur, r.PostFormValue("segment"), mask); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

func (sv *server) handleBlockDelete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PostFormValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "bad block id", http.StatusBadRequest)
		return
	}
	if err := sv.store.DeleteBlock(id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/settings", http.StatusSeeOther)
}

// handleLine is the day-15+ affirmation: Holding advances the ladder,
// anything else reopens the window. Stale or repeated answers no-op.
func (sv *server) handleLine(w http.ResponseWriter, r *http.Request) {
	line, err := strconv.Atoi(r.PostFormValue("line"))
	if err != nil {
		http.Error(w, "bad line", http.StatusBadRequest)
		return
	}
	holding := r.PostFormValue("answer") == "holding"
	if err := sv.store.AnswerLine(line, holding, sv.today()); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// taskAction wraps the one-tap row actions: done, defer to next day, kill.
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
		http.Redirect(w, r, back(r), http.StatusSeeOther)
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
	mux.HandleFunc("GET /", sv.handleToday)
	mux.HandleFunc("GET /tomorrow", sv.handleTomorrow)
	mux.HandleFunc("POST /capture", sv.handleCapture)
	mux.HandleFunc("POST /commit", sv.handleCommit)
	mux.HandleFunc("POST /duration", sv.handleDuration)
	mux.HandleFunc("POST /segment", sv.handleSegment)
	mux.HandleFunc("POST /move", sv.handleMove)
	mux.HandleFunc("GET /settings", sv.handleSettings)
	mux.HandleFunc("POST /settings", sv.handleSettings)
	mux.HandleFunc("POST /blocks", sv.handleBlockAdd)
	mux.HandleFunc("POST /blocks/delete", sv.handleBlockDelete)
	mux.HandleFunc("POST /line", sv.handleLine)
	mux.HandleFunc("POST /done", sv.taskAction(store.MarkDone))
	mux.HandleFunc("POST /kill", sv.taskAction(store.Kill))
	mux.HandleFunc("POST /defer", sv.taskAction(store.DeferNext))

	log.Printf("lighten listening on %s (db: %s)", *addr, *dbPath)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
