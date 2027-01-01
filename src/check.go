package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"sync"
	"time"
)

// A check owns a private engine, never the data or chat of a running user.
// Only explicitly supported plans can run. A missing file is never downloaded.
type probeJob struct {
	cancel context.CancelFunc // protected by parent app.mu
	done   chan struct{}
	mu     sync.Mutex
	report probeReport
}
type probeReport struct {
	Version, Platform, RunID, Phase, Message string
	Started                                  time.Time
	Finished                                 *time.Time
	Rows                                     []modelCheck
}
type modelCheck struct {
	ID, Model, Phase, Device, Notice, Problem string
	ReadyMS, RequestMS                        int64
	CompletionTokens                          int
	GenerationTPS, EndToEndTPS                float64
	Released                                  bool
	Cards                                     []gpuSummary
}

func (j *probeJob) snapshot() *probeReport {
	j.mu.Lock()
	defer j.mu.Unlock()
	r := j.report
	r.Rows = append([]modelCheck(nil), r.Rows...) // individual card slices are immutable once published
	return &r
}
func (j *probeJob) update(i int, row modelCheck, s string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.report.Rows[i] = row
	j.report.Message = s
}

// Caller holds a.mu.
func (a *app) checking() bool { return a.probe != nil && a.probe.cancel != nil }

func checkPlan(id string) []model {
	if id != "mini" && id != "pro" && id != "both" && id != "core" {
		return nil
	}
	var plan []model
	keys := []string{"mini", "pro"}
	if id == "core" {
		keys = []string{"mini", "four", "pro", "nova"}
	}
	for _, key := range keys {
		if id != "core" && id != "both" && key != id {
			continue
		}
		for _, m := range catalog {
			if m.ID == key {
				plan = append(plan, m)
			}
		}
	}
	return plan
}

func (a *app) beginCheck(w http.ResponseWriter, r *http.Request) {
	var request struct{ ID string }
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		http.Error(w, "Cần chọn lượt kiểm tra.", 400)
		return
	}
	plan := checkPlan(request.ID)
	if len(plan) == 0 {
		http.Error(w, "Mô hình không nằm trong bài kiểm tra.", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil || a.engine != nil || a.checking() {
		http.Error(w, "Có phiên đang chạy. Hãy dừng phiên đó trước khi kiểm tra.", 409)
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job := &probeJob{done: make(chan struct{}), cancel: cancel, report: probeReport{
		Version: release, Platform: runtime.GOOS + "/" + runtime.GOARCH, RunID: token(), Phase: "running",
		Message: "Đang chuẩn bị kiểm tra…", Started: time.Now().UTC(),
	}}
	for _, m := range plan {
		job.report.Rows = append(job.report.Rows, modelCheck{ID: m.ID, Model: m.Name, Phase: "queued"})
	}
	a.probe = job
	a.s = state{Phase: "idle"}
	send(w, job.snapshot())
	go a.checkSequence(ctx, job, plan, runCheck)
}
func (a *app) cancelCheck(w http.ResponseWriter, r *http.Request) {
	var request struct{ RunID string }
	if json.NewDecoder(r.Body).Decode(&request) != nil {
		http.Error(w, "Thiếu mã lượt đo.", 400)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.checking() || a.probe.report.RunID != request.RunID {
		http.Error(w, "Lượt đo đã thay đổi hoặc kết thúc.", 409)
		return
	}
	a.probe.cancel()
	send(w, true)
}

type checkOne func(context.Context, model, func(modelCheck, string)) modelCheck

func (a *app) checkSequence(ctx context.Context, j *probeJob, plan []model, one checkOne) {
	phase, msg := "complete", "Đã đo xong. Các mô hình đã dừng."
	for i, m := range plan {
		if ctx.Err() != nil {
			break
		}
		row := one(ctx, m, func(row modelCheck, note string) { j.update(i, row, m.Name+" · "+note) })
		if ctx.Err() != nil {
			row.Phase = "cancelled"
			row.Problem = ""
		}
		if row.Phase != "ok" {
			phase = "partial"
			msg = "Chưa đo đủ. Xem chi tiết từng mô hình bên dưới."
		}
		j.update(i, row, "Đã xử lý "+m.Name)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	j.mu.Lock()
	defer j.mu.Unlock()
	if ctx.Err() != nil {
		phase, msg = "cancelled", "Đã dừng kiểm tra. Các kết quả trước đó vẫn còn."
		for i := range j.report.Rows {
			if j.report.Rows[i].Phase == "queued" {
				j.report.Rows[i].Phase = "cancelled"
			}
		}
	}
	now := time.Now().UTC()
	j.report.Phase = phase
	j.report.Message = msg
	j.report.Finished = &now
	j.cancel()
	j.cancel = nil
	a.last = time.Now()
	close(j.done)
}

func available(m model) error {
	for _, file := range m.Files {
		if size(file.path()) != file.Size {
			return fmt.Errorf("Chưa có tệp đủ dung lượng %s. Hãy tải xong ở màn hình chọn mô hình.", file.Name)
		}
	}
	return nil
}
func localOnly(ctx context.Context, m model, step func(string, float64)) error {
	if err := available(m); err != nil {
		return err
	}
	for _, file := range m.Files {
		step("Đang kiểm tra "+file.Name, 0)
		info, err := os.Stat(file.path())
		if err != nil || !info.Mode().IsRegular() || info.Size() != file.Size || check(ctx, file.path(), file.Sha) != nil {
			return fmt.Errorf("Không xác minh được tệp %s. Kiểm tra lại bản sao mô hình.", file.Name)
		}
	}
	return nil
}

func runCheck(parent context.Context, m model, update func(modelCheck, string)) (row modelCheck) {
	row = modelCheck{ID: m.ID, Model: m.Name, Phase: "loading"}
	if err := available(m); err != nil {
		row.Phase = "missing"
		row.Problem = err.Error()
		return
	}
	update(row, "Đang đọc VRAM trước khi nạp…")
	cards := newCardSampler()
	cards.sample(parent, "before")
	ctx, cancel := context.WithTimeout(parent, 8*time.Minute)
	child := &app{s: state{Phase: "loading", ID: m.ID}, cancel: cancel, stopped: make(chan struct{})}
	start := time.Now()
	go child.run(ctx, m, true, localOnly)
	defer func() {
		cancel()
		<-child.stopped
		row.Released = true
		row.Cards = cards.summary()
		if parent.Err() != nil {
			row.Phase = "cancelled"
			row.Problem = ""
		} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			row.Phase = "error"
			row.Problem = "Đã hết thời gian chờ mô hình."
		}
	}()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	var current *engine
	for current == nil {
		select {
		case <-ctx.Done():
			return
		case <-child.stopped:
			child.mu.Lock()
			row.Phase = "error"
			row.Problem = child.s.Note
			child.mu.Unlock()
			return
		case <-ticker.C:
			child.mu.Lock()
			s := child.s
			current = child.engine
			child.mu.Unlock()
			if current == nil {
				update(row, s.Note)
				continue
			}
			row.Device = s.Device
			row.Notice = s.Note
		}
	}
	row.ReadyMS = time.Since(start).Milliseconds()
	row.Phase = "measuring"
	update(row, "Đã nạp trên "+row.Device+". Đang đo bằng câu hỏi mẫu…")
	cards.sample(ctx, "loaded")
	stopSampling := cards.monitor(ctx)
	err := measure(ctx, current, &row)
	stopSampling()
	child.mu.Lock()
	if child.engine != current {
		err = errors.New("Bộ chạy thay đổi trong lúc đo. Hãy thử lại.")
	}
	child.mu.Unlock()
	if err != nil {
		row.Phase = "error"
		row.Problem = err.Error()
	} else {
		row.Phase = "ok"
	}
	update(row, "Đang giải phóng mô hình…")
	return
}
