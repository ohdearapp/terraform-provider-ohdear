// Package fakeohdear is an in-memory stand-in for the parts of the Oh Dear API
// that this provider calls. The acceptance tests run against it, so they never
// create real monitors on ohdear.app. A real monitor triggers check runs and
// team notifications.
//
// It copies the behaviour of the real API where the provider depends on it:
//   - a new HTTP monitor gets every check type that fits its URL, then only the
//     requested checks stay enabled (all default checks when none are given);
//   - certificate_health and mixed_content only exist on https:// URLs;
//   - the performance check follows the uptime check, and enabling or disabling
//     it directly answers 422;
//   - a URL can be monitored at most 10 times per team;
//   - a PUT that leaves out send_report_to_emails empties that list;
//   - changing the URL keeps the monitor. Checks that only fit https are
//     removed for an http URL, and added, enabled, for an https URL;
//   - a deleted monitor is only marked for deletion, and keeps answering 200
//     with marked_for_deletion_at set. The real API removes it later in a job.
package fakeohdear

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// httpCheckTypes lists the check types the real API attaches to an HTTP monitor,
// in the order it returns them.
var httpCheckTypes = []string{
	"uptime", "performance", "certificate_health", "broken_links", "mixed_content",
	"lighthouse", "cron", "application_health", "sitemap", "dns", "domain", "dns_blocklist",
}

// defaultEnabledChecks is what the real API enables when a request has no "checks" field.
var defaultEnabledChecks = []string{
	"uptime", "performance", "certificate_health", "broken_links", "mixed_content",
	"lighthouse", "dns", "domain", "dns_blocklist",
}

var httpsOnlyChecks = []string{"certificate_health", "mixed_content"}

// allCheckTypes is every check type the API accepts in a "checks" field.
var allCheckTypes = append(slices.Clone(httpCheckTypes), "ai", "ports")

type Check struct {
	ID      int    `json:"id"`
	Type    string `json:"type"`
	Enabled bool   `json:"enabled"`
}

type Monitor struct {
	ID     int      `json:"id"`
	TeamID int      `json:"team_id"`
	Type   string   `json:"type"`
	URL    string   `json:"url"`
	Checks []*Check `json:"checks"`

	SendReportToEmails  []string `json:"send_report_to_emails"`
	MarkedForDeletionAt *string  `json:"marked_for_deletion_at"`
}

type Server struct {
	*httptest.Server

	Token  string
	TeamID int

	mu         sync.Mutex
	nextID     int
	monitors   map[int]*Monitor
	unexpected []string
}

// New starts a fake API that accepts token and lets it manage monitors in teamID.
func New(token string, teamID int) *Server {
	s := &Server{Token: token, TeamID: teamID, nextID: 1, monitors: map[int]*Monitor{}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/me", s.me)
	mux.HandleFunc("POST /api/monitors", s.createMonitor)
	mux.HandleFunc("GET /api/monitors/{id}", s.getMonitor)
	mux.HandleFunc("PUT /api/monitors/{id}", s.updateMonitor)
	mux.HandleFunc("DELETE /api/monitors/{id}", s.deleteMonitor)
	mux.HandleFunc("POST /api/checks/{id}/enable", s.toggleCheck(true))
	mux.HandleFunc("POST /api/checks/{id}/disable", s.toggleCheck(false))
	mux.HandleFunc("/", s.notImplemented)

	s.Server = httptest.NewServer(s.authenticated(mux))

	return s
}

// UnexpectedRequests lists requests the fake does not implement. A test should
// fail when this is not empty, because the provider then calls an endpoint the
// fake knows nothing about.
func (s *Server) UnexpectedRequests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.unexpected)
}

// SetReportRecipients sets who gets the monitor's report, the way a user
// does in the Oh Dear UI.
func (s *Server) SetReportRecipients(id int, emails []string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.monitors[id].SendReportToEmails = emails
}

// ReportRecipients returns who gets the monitor's report.
func (s *Server) ReportRecipients(id int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.monitors[id].SendReportToEmails)
}

// Purge removes a monitor the way the real API's queued deletion job does.
// After that, the monitor answers 404.
func (s *Server) Purge(id int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.monitors, id)
}

func (s *Server) authenticated(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+s.Token {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthenticated."})
			return
		}

		s.mu.Lock()
		defer s.mu.Unlock()

		next.ServeHTTP(w, r)
	})
}

func (s *Server) notImplemented(w http.ResponseWriter, r *http.Request) {
	s.unexpected = append(s.unexpected, r.Method+" "+r.URL.Path)
	writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
}

// me answers like a full-access token of a user in one team.
func (s *Server) me(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"teams":        []map[string]int{{"id": s.TeamID}},
		"capabilities": map[string]any{"full_access": true, "monitor_ids": []int{}},
	})
}

func (s *Server) getMonitor(w http.ResponseWriter, r *http.Request) {
	monitor, ok := s.monitors[pathID(r)]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}

	writeJSON(w, http.StatusOK, monitor)
}

func (s *Server) updateMonitor(w http.ResponseWriter, r *http.Request) {
	monitor, ok := s.monitors[pathID(r)]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}

	var body map[string]any
	var emails struct {
		SendReportToEmails []string `json:"send_report_to_emails"`
	}
	raw, _ := io.ReadAll(r.Body)
	if json.Unmarshal(raw, &body) != nil || json.Unmarshal(raw, &emails) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid JSON"})
		return
	}

	errs := map[string][]string{}
	for _, field := range []string{"type", "team_id"} {
		if _, sent := body[field]; sent {
			errs[field] = []string{"The " + field + " field must be missing."}
		}
	}
	url, _ := body["url"].(string)
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		errs["url"] = []string{"The url field must be a valid URL."}
	}
	if len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": "The given data was invalid.", "errors": errs})
		return
	}

	monitor.URL = url
	monitor.SendReportToEmails = append([]string{}, emails.SendReportToEmails...)
	s.attachChecksForURL(monitor)

	writeJSON(w, http.StatusOK, monitor)
}

// attachChecksForURL mirrors Monitor::attachAppropriateChecks() for the checks
// that depend on the URL scheme.
func (s *Server) attachChecksForURL(monitor *Monitor) {
	https := strings.HasPrefix(monitor.URL, "https://")

	monitor.Checks = slices.DeleteFunc(monitor.Checks, func(check *Check) bool {
		return !https && slices.Contains(httpsOnlyChecks, check.Type)
	})

	if !https {
		return
	}

	for _, checkType := range httpsOnlyChecks {
		has := slices.ContainsFunc(monitor.Checks, func(check *Check) bool { return check.Type == checkType })
		if has {
			continue
		}

		monitor.Checks = append(monitor.Checks, &Check{ID: s.nextID, Type: checkType, Enabled: true})
		s.nextID++
	}
}

func (s *Server) deleteMonitor(w http.ResponseWriter, r *http.Request) {
	monitor, ok := s.monitors[pathID(r)]
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
		return
	}

	markedAt := time.Now().Format(time.DateTime)
	monitor.MarkedForDeletionAt = &markedAt
	w.WriteHeader(http.StatusNoContent)
}

type createMonitorRequest struct {
	URL    string    `json:"url"`
	Type   string    `json:"type"`
	TeamID int       `json:"team_id"`
	Checks *[]string `json:"checks"`
}

func (s *Server) createMonitor(w http.ResponseWriter, r *http.Request) {
	var body createMonitorRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid JSON"})
		return
	}

	if errs := s.validate(body); len(errs) > 0 {
		writeJSON(w, http.StatusUnprocessableEntity, map[string]any{"message": "The given data was invalid.", "errors": errs})
		return
	}

	monitor := s.newMonitor(body.URL, body.TeamID)

	wanted := defaultEnabledChecks
	if body.Checks != nil {
		wanted = *body.Checks
	}
	for _, check := range monitor.Checks {
		if check.Enabled != slices.Contains(wanted, check.Type) {
			setEnabled(monitor, check, !check.Enabled)
		}
	}

	s.monitors[monitor.ID] = monitor

	writeJSON(w, http.StatusCreated, monitor)
}

func (s *Server) validate(body createMonitorRequest) map[string][]string {
	errs := map[string][]string{}

	if !strings.HasPrefix(body.URL, "http://") && !strings.HasPrefix(body.URL, "https://") {
		errs["url"] = []string{"The url field must be a valid URL."}
	}
	if body.Type != "http" {
		errs["type"] = []string{"The selected type is invalid."}
	}
	if body.TeamID != s.TeamID {
		errs["team_id"] = []string{"The selected team id is invalid."}
	}
	maps.Copy(errs, invalidChecks(body.Checks))
	sameURL := 0
	for _, existing := range s.monitors {
		if existing.TeamID == body.TeamID && existing.URL == body.URL {
			sameURL++
		}
	}
	if sameURL >= 10 {
		errs["url"] = []string{"You've already added this monitor a couple of times."}
	}

	return errs
}

func invalidChecks(checks *[]string) map[string][]string {
	errs := map[string][]string{}
	if checks == nil {
		return errs
	}

	for i, check := range *checks {
		if !slices.Contains(allCheckTypes, check) {
			errs["checks."+strconv.Itoa(i)] = []string{"The selected check type is invalid."}
		}
	}

	return errs
}

// newMonitor attaches every check type that fits the URL, all enabled, the way
// Monitor::attachAppropriateChecks() does in the real API.
func (s *Server) newMonitor(url string, teamID int) *Monitor {
	monitor := &Monitor{ID: s.nextID, TeamID: teamID, Type: "http", URL: url, SendReportToEmails: []string{}}
	s.nextID++

	for _, checkType := range httpCheckTypes {
		if slices.Contains(httpsOnlyChecks, checkType) && !strings.HasPrefix(url, "https://") {
			continue
		}
		monitor.Checks = append(monitor.Checks, &Check{ID: s.nextID, Type: checkType, Enabled: true})
		s.nextID++
	}

	return monitor
}

func (s *Server) toggleCheck(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := pathID(r)
		for _, monitor := range s.monitors {
			for _, check := range monitor.Checks {
				if check.ID != id {
					continue
				}

				if check.Type == "performance" {
					writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
						"message": "You cannot enable or disable performance checks directly.",
					})

					return
				}

				setEnabled(monitor, check, enabled)
				writeJSON(w, http.StatusOK, check)

				return
			}
		}

		writeJSON(w, http.StatusNotFound, map[string]string{"message": "Not Found"})
	}
}

func pathID(r *http.Request) int {
	id, _ := strconv.Atoi(r.PathValue("id"))

	return id
}

// setEnabled mirrors Check::enable() and Check::disable() in the real API.
func setEnabled(monitor *Monitor, check *Check, enabled bool) {
	if check.Type == "performance" {
		return
	}

	check.Enabled = enabled

	if check.Type != "uptime" {
		return
	}

	for _, other := range monitor.Checks {
		if other.Type == "performance" {
			other.Enabled = enabled
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		panic(fmt.Sprintf("fakeohdear: could not encode response: %v", err))
	}
}
