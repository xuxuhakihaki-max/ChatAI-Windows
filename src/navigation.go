package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type webLaunch struct{ link, message string }

var validVideo = regexp.MustCompile("^[A-Za-z0-9_-]{11}$")
var initialYouTube = regexp.MustCompile("(?:\\bytInitialData\\b[\"']?\\]?)\\s*=\\s*\\{")

type itemSection struct {
	Item struct {
		Contents []struct {
			Lockup struct{ ContentType, ContentID string } `json:"lockupViewModel"`
			Video  struct {
				ID string `json:"videoId"`
			} `json:"videoRenderer"`
		} `json:"contents"`
	} `json:"itemSectionRenderer"`
}

// Only standard video renderers in the main results, never promoted slots,
// sidebars, recommendations, raw videoId fragments or playlist thumbnails.
func youtubeID(page []byte) string {
	for _, pos := range initialYouTube.FindAllIndex(page, 4) {
		var result struct {
			Contents struct {
				Columns struct {
					Primary struct {
						Sections struct {
							Rows []itemSection `json:"contents"`
						} `json:"sectionListRenderer"`
					} `json:"primaryContents"`
				} `json:"twoColumnSearchResultsRenderer"`
			} `json:"contents"`
		}
		if json.NewDecoder(bytes.NewReader(page[pos[1]-1:])).Decode(&result) != nil {
			continue
		}
		for _, row := range result.Contents.Columns.Primary.Sections.Rows {
			for _, v := range row.Item.Contents {
				if v.Lockup.ContentType == "LOCKUP_CONTENT_TYPE_VIDEO" && validVideo.MatchString(v.Lockup.ContentID) {
					return v.Lockup.ContentID
				}
				if validVideo.MatchString(v.Video.ID) {
					return v.Video.ID
				}
			}
		}
	}
	// Accessible, server-rendered results may not include the initial JSON.
	z := html.NewTokenizer(bytes.NewReader(page))
	for {
		t := z.Next()
		if t == html.ErrorToken {
			return ""
		}
		if t != html.StartTagToken {
			continue
		}
		tok := z.Token()
		if tok.Data != "a" {
			continue
		}
		var href, id string
		for _, a := range tok.Attr {
			switch a.Key {
			case "href":
				href = a.Val
			case "id":
				id = a.Val
			}
		}
		u, e := url.Parse(href)
		if id == "video-title" && e == nil && u.Path == "/watch" && (u.Host == "" || u.Host == "www.youtube.com") && validVideo.MatchString(u.Query().Get("v")) {
			return u.Query().Get("v")
		}
	}
}

func firstSite(page []byte) string {
	z := html.NewTokenizer(bytes.NewReader(page))
	z.SetMaxBuf(96 << 10)
	for {
		typ := z.Next()
		if typ == html.ErrorToken {
			return ""
		}
		if typ != html.StartTagToken {
			continue
		}
		a := z.Token()
		if a.Data != "a" {
			continue
		}
		class, href := "", ""
		for _, at := range a.Attr {
			switch at.Key {
			case "class":
				class = " " + strings.Join(strings.Fields(at.Val), " ") + " "
			case "href":
				href = at.Val
			}
		}
		if !strings.Contains(class, " result__a ") || strings.Contains(class, "result__a--ad") {
			continue
		}
		link := destination(href)
		if u, err := url.Parse(link); err == nil && publicDomain(u.Hostname()) && !forbiddenExtension.MatchString(u.Path) && !strings.Contains(u.Path, "\\") {
			return link
		}
	}
}

// Only the provider's search page is read here. Chrome handles navigation.
func resultPage(ctx context.Context, client *http.Client, target string, limit int64) []byte {
	ctx, cancel := context.WithTimeout(ctx, 7200*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", target, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "text/html")
	req.Header.Set("Accept-Language", "vi-VN,vi;q=0.9,en;q=0.7")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/145.0.0.0 Safari/537.36")
	r, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 || !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "text/html") {
		return nil
	}
	b, err := io.ReadAll(io.LimitReader(r.Body, limit+1))
	if err != nil || int64(len(b)) > limit || ctx.Err() != nil {
		return nil
	}
	return b
}
func navigation(ctx context.Context, client *http.Client, q quickIntent) webLaunch {
	if ctx.Err() != nil {
		return webLaunch{}
	}
	switch q.app {
	case "link":
		if !explicitWebAddress(q.query) {
			return webLaunch{}
		}
		u, _ := url.Parse(q.query)
		return webLaunch{q.query, "Đã mở " + u.Hostname() + "."}
	case "play":
		search := q.website()
		id := youtubeID(resultPage(ctx, client, search, 4<<20))
		if id != "" {
			return webLaunch{"https://www.youtube.com/watch?v=" + id, "Đã mở video đầu tiên trên YouTube."}
		}
		return webLaunch{search, "Chưa lấy được video đầu tiên. Đã mở kết quả tìm kiếm trên YouTube."}
	case "youtube", "google":
		if q.query != "" {
			site := "Google"
			if q.app == "youtube" {
				site = "YouTube"
			}
			return webLaunch{q.website(), "Đã mở trang tìm kiếm trên " + site + "."}
		}
	case "chrome":
		return webLaunch{q.website(), "Đã mở trình duyệt mặc định."}
	case "site", "open", "zalo":
	default:
		return webLaunch{}
	}
	name := q.targetName()
	if link := namedWebsite(name); link != "" {
		title := map[string]string{"youtube": "YouTube", "google": "Google", "zalo": "Zalo", "gmail": "Gmail", "facebook": "Facebook", "tiktok": "TikTok", "shopee": "Shopee"}[keyName(name)]
		if title == "" {
			title = name
		}
		return webLaunch{link, "Đã mở " + title + "."}
	}
	if !permittedQuery(name) {
		return webLaunch{}
	}
	query := name
	if q.app != "site" {
		query += " trang chủ"
	}
	page := resultPage(ctx, client, searchPage+"?"+url.Values{"q": {query}, "kl": {"vn-vi"}}.Encode(), maxWebPage)
	if link := firstSite(page); link != "" {
		u, _ := url.Parse(link)
		return webLaunch{link, "Đã mở " + u.Hostname() + " từ kết quả DuckDuckGo."}
	}
	return webLaunch{"https://duckduckgo.com/?q=" + url.QueryEscape(name), "Chưa xác định được trang. Đã mở kết quả DuckDuckGo."}
}
