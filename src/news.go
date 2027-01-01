package main

import (
	"encoding/xml"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// For news use dated headlines instead of generic section home pages.
// RSS links come from the provider, not from generated model output.
const newsPage = "https://news.google.com/rss/search"

type headline struct {
	Title     string `xml:"title"`
	Link      string `xml:"link"`
	Published string `xml:"pubDate"`
	Source    string `xml:"source"`
}

func newsURL(query, period string) string {
	since := map[string]string{"d": "1d", "w": "7d", "m": "30d"}[period]
	if since != "" {
		query += " when:" + since
	}
	return newsPage + "?" + url.Values{"q": {query}, "hl": {"vi"}, "gl": {"VN"}, "ceid": {"VN:vi"}}.Encode()
}

func parseNews(page []byte, now time.Time, period string) []webItem {
	var feed struct {
		Items []headline `xml:"channel>item"`
	}
	if xml.Unmarshal(page, &feed) != nil {
		return nil
	}
	var out []webItem
	seen := map[string]bool{}
	perPaper := map[string]int{}
	days := map[string]int{"d": 1, "w": 7, "m": 30}[period]
	if days == 0 {
		days = 7
	}
	for _, v := range feed.Items {
		posted, err := http.ParseTime(v.Published)
		if err != nil || posted.After(now.Add(10*time.Minute)) || now.Sub(posted) > time.Duration(days)*24*time.Hour {
			continue
		}
		address := destination(v.Link)
		if !strings.HasPrefix(address, "https://news.google.com/rss/articles/") && !strings.HasPrefix(address, "https://news.google.com/articles/") {
			continue
		}
		paper := clipped(v.Source, 70)
		title := clipped(strings.TrimSuffix(v.Title, " - "+v.Source), 210)
		if paper == "" || title == "" || seen[title] || seen[address] || perPaper[paper] >= 2 {
			continue
		}
		seen[title], seen[address] = true, true
		perPaper[paper]++
		stamp := posted.In(time.FixedZone("ICT", 7*3600)).Format("02/01/2006 15:04")
		out = append(out, webItem{Publisher: paper, Published: posted.UTC().Format(time.RFC3339), Title: clipped(title, 120), Text: paper + " · " + stamp + " (giờ Việt Nam). Tiêu đề: " + title, URL: address})
		if len(out) == maxWebResults {
			break
		}
	}
	return out
}
