package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

//go:embed whisper.json
var whisperRuntime []byte

const whisperRepo = "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/"

func speechWeight(name string, length int64, sha string) asset {
	return asset{Name: name, URL: whisperRepo + name, Size: length, Sha: sha}
}

var speechWeights = []asset{
	speechWeight("ggml-small-q5_1.bin", 190085487, "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb"),
	speechWeight("ggml-small.bin", 487601967, "1be3a9b2063867b937e64e2ec7483364a79917e157fa98c5d94b5c1fffea987b"),
	speechWeight("ggml-base-q5_1.bin", 59707625, "422f1ae452ade6f30a004d7e5c6a43195e4433bc370bf23fac9cc591f01a8898"),
	speechWeight("ggml-base.bin", 147951465, "60ed5bc3dd14eea856493d334349b405782ddcaf0028d4b5df4088345fba2efe"),
	speechWeight("ggml-tiny.bin", 77691713, "be07e048e1e599ad46341c8d2a135645097a538221678b7acdd1b1919c6e1b21"),
}
var speechLock = make(chan struct{}, 1)
var speechPercent atomic.Int32
var speechCache struct {
	file  string
	stamp time.Time
}

func localWhisper() asset {
	for _, a := range speechWeights {
		if size(a.path()) == a.Size {
			return a
		}
	}
	return asset{}
}
func validateSpeech(ctx context.Context, a asset) error {
	if a.Name == "" {
		return errors.New("Chưa có mô hình Whisper. Hãy tải một lần hoặc chép tệp vào models.")
	}
	info, err := os.Stat(a.path())
	if err != nil || info.Size() != a.Size {
		return errors.New("Không tìm thấy tệp Whisper phù hợp.")
	}
	if speechCache.file != a.path() || !speechCache.stamp.Equal(info.ModTime()) {
		if check(ctx, a.path(), a.Sha) != nil {
			return errors.New("Tệp " + a.Name + " không khớp SHA-256. Hãy chuyển tệp này ra khỏi models rồi tải lại.")
		}
		speechCache.file = a.path()
		speechCache.stamp = info.ModTime()
	}
	var files map[string]string
	if json.Unmarshal(whisperRuntime, &files) != nil || files["whisper-cli.exe"] == "" {
		return errors.New("Thiếu danh sách bộ chạy Whisper.")
	}
	for f, h := range files {
		if check(ctx, filepath.Join(root, "engine", "whisper", f), h) != nil {
			return errors.New("Hãy giải nén lại engine/whisper. Thiếu hoặc sai " + f + ".")
		}
	}
	return nil
}

// Only signed little-endian mono PCM is accepted. Construct the WAV in RAM
// instead of interpreting an uploaded container or writing microphone files.
func wav16(pcm []byte) []byte {
	b := make([]byte, 44+len(pcm))
	copy(b, "RIFF")
	binary.LittleEndian.PutUint32(b[4:], uint32(len(pcm)+36))
	copy(b[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(b[16:], 16)
	binary.LittleEndian.PutUint16(b[20:], 1)
	binary.LittleEndian.PutUint16(b[22:], 1)
	binary.LittleEndian.PutUint32(b[24:], 16000)
	binary.LittleEndian.PutUint32(b[28:], 32000)
	binary.LittleEndian.PutUint16(b[32:], 2)
	binary.LittleEndian.PutUint16(b[34:], 16)
	copy(b[36:], "data")
	binary.LittleEndian.PutUint32(b[40:], uint32(len(pcm)))
	copy(b[44:], pcm)
	return b
}
func hasSpeech(pcm []byte) bool {
	var active int
	for i := 0; i+1 < len(pcm); i += 2 {
		n := int16(binary.LittleEndian.Uint16(pcm[i:]))
		if n > 240 || n < -240 {
			active++
		}
	}
	return active > 340
}
func transcribe(ctx context.Context, bin, modelFile string, pcm []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	// No user-supplied option, prompt, link or path enters the command line.
	// A short utterance gets a neutral spelling hint for product names.
	// Fixed UTF-8 response files avoid Windows' legacy argv code page.
	// Each preset is hashed in whisper.json. Never write voice data to disk.
	args := []string{"-m", modelFile, "-l", "vi", "-t", "4", "-ng", "-nt", "-np", "-nf", "-bs", "2", "-bo", "1", "-ac", strconv.Itoa(min(1500, max(672, len(pcm)/640+160))), "-otxt", "-of", "-", "-f", "-"}
	if len(pcm) <= 3*32000 {
		preset := strings.TrimSuffix(filepath.Base(modelFile), ".bin") + ".rsp"
		args = []string{"@" + preset}
	}
	text, err := runWhisper(ctx, bin, args, pcm)
	if err != nil || ctx.Err() != nil || len(pcm) > 5*32000 {
		return text, err
	}
	return refineBrowserSpeech(text, func() (string, error) {
		// Fixed ASCII in argv also works on Windows without a UTF-8 system locale.
		retry := []string{"-m", modelFile, "-l", "vi", "-t", "4", "-ng", "-np", "-nt", "-nf", "-bs", "4", "-bo", "1", "-otxt", "-of", "-", "-ac", "672", "--prompt", "Windows: Google Chrome, Edge, YouTube, Zalo. Dong web, dong tab vua mo, dong Chrome, tat trinh duyet.", "-f", "-"}
		return runWhisper(ctx, bin, retry, pcm)
	}), nil
}
func runWhisper(ctx context.Context, bin string, args []string, pcm []byte) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = filepath.Dir(bin)
	cmd.Stdin = bytes.NewReader(wav16(pcm))
	var out bytes.Buffer
	cmd.Stdout = &out
	options(cmd)
	if err := cmd.Start(); err != nil {
		return "", errors.New("Không chạy được Whisper. Kiểm tra thư mục engine/whisper và Visual C++ x64.")
	}
	releaseJob := supervise(cmd)
	defer releaseJob()
	if err := cmd.Wait(); err != nil {
		if ctx.Err() != nil {
			return "", errors.New("Đã hết thời gian nhận giọng nói. Hãy nói một câu ngắn hơn.")
		}
		return "", errors.New("Whisper không đọc được âm thanh. Kiểm tra Visual C++ x64 và tệp Whisper.")
	}
	text := strings.Join(strings.Fields(out.String()), " ")
	if len(text) > 12000 || !utf8.ValidString(text) {
		return "", errors.New("Không đọc được kết quả Whisper.")
	}
	if strings.HasPrefix(text, "[") && strings.HasSuffix(text, "]") {
		text = ""
	}
	return text, nil
}
func voiceRequest(w http.ResponseWriter, r *http.Request) { voiceRequestWithAgent(w, r, nil) }
func voiceRequestWithAgent(w http.ResponseWriter, r *http.Request, agent *agentController) {
	if r.URL.Path == "/api/voice/status" {
		send(w, map[string]any{"model": localWhisper().Name, "percent": speechPercent.Load()})
		return
	}
	var body struct {
		Watch bool
		Model string
		PCM   []byte
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1450000))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || d.Decode(&struct{}{}) != io.EOF {
		http.Error(w, "Không đọc được dữ liệu giọng nói.", 400)
		return
	}
	// A second utterance during an active run is a barge-in, never
	// permission to issue a new command. Revoke before waiting on Whisper.
	if body.Watch && agent != nil && r.URL.Path == "/api/voice/listen" && len(body.PCM) >= 8000 && len(body.PCM) <= 4*32000 && len(body.PCM)%2 == 0 && hasSpeech(body.PCM) {
		if agent.interruptSpeech() {
			send(w, map[string]any{"text": "", "stopped": true})
			return
		}
	}
	select {
	case speechLock <- struct{}{}:
		defer func() { <-speechLock }()
	default:
		http.Error(w, "Whisper đang bận. Hãy thử lại sau vài giây.", 409)
		return
	}
	ctx := r.Context()
	if r.URL.Path == "/api/voice/install" {
		a := speechWeights[0]
		if body.Model == "base" {
			a = speechWeights[2]
		} else if body.Model != "small" {
			http.Error(w, "Lựa chọn không hợp lệ.", 400)
			return
		}
		ctx, cancel := context.WithTimeout(ctx, 25*time.Minute)
		defer cancel()
		defer speechPercent.Store(0)
		err := prepare(ctx, model{Name: "Whisper", Files: []asset{a}}, func(_ string, f float64) { speechPercent.Store(int32(100 * f)) })
		if err != nil {
			http.Error(w, err.Error(), 503)
			return
		}
		send(w, map[string]string{"model": a.Name})
		return
	}
	pcm := body.PCM
	if len(pcm) < 8000 || len(pcm) > 30*32000 || len(pcm)%2 != 0 {
		http.Error(w, "Đoạn âm thanh cần dài từ 0,25 đến 30 giây.", 400)
		return
	}
	if !hasSpeech(pcm) {
		send(w, map[string]string{"text": ""})
		return
	}
	a := localWhisper()
	if err := validateSpeech(ctx, a); err != nil {
		http.Error(w, err.Error(), 422)
		return
	}
	cli := "whisper-cli.exe"
	if runtime.GOOS != "windows" {
		cli = "whisper-cli"
	}
	text, err := transcribe(ctx, filepath.Join(root, "engine", "whisper", cli), "../../models/"+a.Name, pcm)
	if err != nil {
		http.Error(w, err.Error(), 503)
		return
	}
	if agent != nil && agent.voiceStop(text) {
		send(w, map[string]any{"text": text, "stopped": true})
		return
	}
	send(w, map[string]string{"text": text})
}
