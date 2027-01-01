package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Only a fixed synthetic text is sent. Neither the text returned nor keys are
// copied into status, a report, or any chat history.
const probeBody = `{"model":"chatai","stream":false,"max_tokens":64,"temperature":0,"seed":20261227,"messages":[{"role":"user","content":"Viết 5 câu tiếng Việt ngắn giải thích cho người mới học cách chia một bài toán lớn thành các bước nhỏ."}]}`

func measure(ctx context.Context, e *engine, row *modelCheck) error {
	req, err := http.NewRequestWithContext(ctx, "POST", e.url+"/v1/chat/completions", strings.NewReader(probeBody))
	if err != nil {
		return errors.New("Không tạo được lượt đo.")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+e.key)
	start := time.Now()
	resp, err := local.Do(req)
	if err != nil {
		return errors.New("Bộ chạy không phản hồi. Hãy thử lại.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Bộ chạy báo lỗi HTTP %d.", resp.StatusCode)
	}
	var data struct {
		Choices []struct{ Message struct{ Content string } }
		Usage   struct {
			Tokens int `json:"completion_tokens"`
		}
		Timings struct {
			N     int     `json:"predicted_n"`
			Speed float64 `json:"predicted_per_second"`
		}
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&data) != nil || len(data.Choices) == 0 || strings.TrimSpace(data.Choices[0].Message.Content) == "" {
		return errors.New("Chưa có câu trả lời hợp lệ để đo.")
	}
	elapsed := time.Since(start)
	row.RequestMS = elapsed.Milliseconds()
	count := data.Usage.Tokens
	if count == 0 {
		count = data.Timings.N
	}
	if count < 1 {
		return errors.New("Không có số token trong phản hồi. Không thể tính tốc độ.")
	}
	row.CompletionTokens = count
	row.EndToEndTPS = math.Round(float64(count)*100/elapsed.Seconds()) / 100
	if data.Timings.Speed > 0 && data.Timings.Speed < 1e8 {
		row.GenerationTPS = math.Round(data.Timings.Speed*100) / 100
	}
	return nil
}

type gpuSummary struct {
	Index                              int
	Name                               string
	TotalMiB                           int
	BeforeMiB, LoadedMiB, SampleMaxMiB *int
	Samples                            int
}
type reading struct {
	index       int
	name        string
	used, total int
}
type cardSampler struct {
	path   string
	memory map[int]*gpuSummary
}

func newCardSampler() *cardSampler {
	return &cardSampler{path: smiPath(), memory: map[int]*gpuSummary{}}
}
func parseVRAM(b string) []reading {
	var cards []reading
	r := csv.NewReader(strings.NewReader(b))
	r.TrimLeadingSpace = true
	r.FieldsPerRecord = -1
	for {
		fields, err := r.Read()
		if err != nil {
			break
		}
		if len(fields) != 4 {
			continue
		}
		index, ei := strconv.Atoi(strings.TrimSpace(fields[0]))
		name := strings.TrimSpace(fields[1])
		used, eu := strconv.Atoi(strings.TrimSpace(fields[2]))
		total, et := strconv.Atoi(strings.TrimSpace(fields[3]))
		if ei != nil || eu != nil || et != nil || index < 0 || name == "" || used < 0 || total < 1 || used > total {
			continue
		}
		cards = append(cards, reading{index, name, used, total})
	}
	return cards
}
func (s *cardSampler) add(point reading, when string) {
	g := s.memory[point.index]
	if g == nil {
		g = &gpuSummary{Index: point.index, Name: point.name, TotalMiB: point.total}
		s.memory[point.index] = g
	}
	if g.Name != point.name || g.TotalMiB != point.total {
		return
	}
	d := point.used
	if when == "before" {
		g.BeforeMiB = &d
		return
	}
	if when == "loaded" {
		g.LoadedMiB = &d
	}
	if g.SampleMaxMiB == nil || d > *g.SampleMaxMiB {
		g.SampleMaxMiB = &d
	}
	g.Samples++
}
func (s *cardSampler) sample(parent context.Context, when string) {
	if s.path == "" || parent.Err() != nil {
		return
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, s.path, "--query-gpu=index,name,memory.used,memory.total", "--format=csv,noheader,nounits")
	options(cmd)
	b, err := cmd.Output()
	if err != nil {
		return
	}
	for _, gpu := range parseVRAM(string(b)) {
		s.add(gpu, when)
	}
}
func (s *cardSampler) monitor(ctx context.Context) func() {
	if s.path == "" {
		return func() {}
	}
	sub, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for {
			select {
			case <-tick.C:
				s.sample(sub, "running")
			case <-sub.Done():
				return
			}
		}
	}()
	return func() { cancel(); <-done }
}
func (s *cardSampler) summary() []gpuSummary {
	result := make([]gpuSummary, 0, len(s.memory))
	for _, g := range s.memory {
		result = append(result, *g)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Index < result[j].Index })
	return result
}
