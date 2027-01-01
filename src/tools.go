package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

func wiki(w http.ResponseWriter, r *http.Request) {
	var in struct{ Query string }
	if json.NewDecoder(r.Body).Decode(&in) != nil || strings.TrimSpace(in.Query) == "" || len([]rune(in.Query)) > 180 {
		http.Error(w, "Từ khóa cần có từ 1 đến 180 ký tự.", 400)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
	defer cancel()
	q, _ := http.NewRequestWithContext(ctx, "GET", "https://vi.wikipedia.org/w/api.php?action=query&generator=search&gsrsearch="+url.QueryEscape(in.Query)+"&gsrlimit=3&prop=extracts%7Cinfo&exintro=1&explaintext=1&exchars=650&inprop=url&format=json&formatversion=2", nil)
	q.Header.Set("User-Agent", "ChatAI-Windows/1.2.3 (local personal assistant)")
	res, err := remote.Do(q)
	if err != nil {
		http.Error(w, "Chưa kết nối được với Wikipedia. Kiểm tra mạng và thử lại.", 502)
		return
	}
	defer res.Body.Close()
	type page struct {
		Title, Extract, Fullurl string
		Index                   int
	}
	var v struct {
		Query struct{ Pages []page }
		Error json.RawMessage
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&v) != nil || len(v.Error) > 0 {
		http.Error(w, "Wikipedia chưa phản hồi. Hãy thử lại sau.", 502)
		return
	}
	out := []page{}
	for _, p := range v.Query.Pages {
		if strings.HasPrefix(p.Fullurl, "https://vi.wikipedia.org/") && p.Extract != "" {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Index < out[j].Index })
	send(w, out)
}
func word(w http.ResponseWriter, r *http.Request) {
	var input struct{ Text string }
	if json.NewDecoder(r.Body).Decode(&input) != nil || input.Text == "" || len(input.Text) > 1<<20 {
		http.Error(w, "Văn bản không hợp lệ", 400)
		return
	}
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
	w.Header().Set("Content-Disposition", "attachment; filename=ChatAI.docx")
	doc := zip.NewWriter(w)
	defer doc.Close()
	write := func(name, body string) {
		out, err := doc.Create(name)
		if err == nil {
			io.WriteString(out, body)
		}
	}
	write("[Content_Types].xml", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`)
	write("_rels/.rels", `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`)
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?><w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body>`)
	code := false
	for _, line := range strings.Split(strings.ReplaceAll(input.Text, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "```") {
			code = !code
			continue
		}
		font, sz, color, bold := "Calibri", 24, "192C44", ""
		level := len(line) - len(strings.TrimLeft(line, "#"))
		if code {
			font = "Consolas"
			sz = 21
		} else if level > 0 && level <= 6 && strings.HasPrefix(line[level:], " ") {
			line = line[level+1:]
			sz = max(26, 40-4*level)
			color = "245CD8"
			bold = "<w:b/>"
		} else if strings.HasPrefix(line, "- ") {
			line = "• " + line[2:]
		}
		b.WriteString(`<w:p><w:pPr><w:spacing w:after="100" w:line="300"/></w:pPr><w:r><w:rPr><w:rFonts w:ascii="` + font + `" w:hAnsi="` + font + `"/>` + bold + `<w:color w:val="` + color + `"/><w:sz w:val="` + strconv.Itoa(sz) + `"/></w:rPr><w:t xml:space="preserve">`)
		xml.EscapeText(&b, []byte(line))
		b.WriteString("</w:t></w:r></w:p>")
	}
	b.WriteString(`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1200" w:bottom="1200" w:left="1300" w:right="1300"/></w:sectPr></w:body></w:document>`)
	write("word/document.xml", b.String())
}
