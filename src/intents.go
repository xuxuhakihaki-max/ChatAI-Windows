package main

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

var youtubeFirst = regexp.MustCompile("(?i)^(?:hãy |hay )?(?:mở|mo) you ?tube (?:và |va )?(?:phát|phat|bật|bat) (?:(?:bài nhạc|bài hát|bài|nhạc|video|clip|bai nhac|bai hat|nhac) )?(.+)$")
var playCommand = regexp.MustCompile("(?i)^(?:hãy |hay )?(?:mở|mo|bật|bat|phát|phat) (?:giúp (?:mình|tôi|tao) )?(?:(?:bài nhạc|bài hát|bài|nhạc|video|clip|bai nhac|bai hat|nhac) )?(.+?) (?:trên |tren )?you ?tube$")
var directCommand = regexp.MustCompile("(?i)^(?:hãy |hay )?(mở|mo|đóng|dong|tắt|tat) (?:giúp (?:tôi|mình|tao) )?(.+?)(?: (?:đi|lên|giúp tôi|giúp mình|giúp tao))?$")
var webPrefix = regexp.MustCompile("(?i)^(?:trang chủ|trang chu|trang web|trang|web|website) (?:của )?(.+)$")
var appPrefix = regexp.MustCompile("(?i)^(?:ứng dụng|ung dung|phần mềm|phan mem|app) ")
var domainName = regexp.MustCompile("(?i)^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?[.])+(?:[a-z]{2,63}|xn--[a-z0-9-]{2,59})$")
var compoundCommand = regexp.MustCompile(" (?:va|roi|sau do|xong|dong thoi|de) (?:hay |ben )?(?:mo|tat|dong|chay|bat|xoa|phat|tai|tim) ")
var siteBook = map[string]string{
	"youtube": "www.youtube.com/", "google": "www.google.com/", "gmail": "mail.google.com/",
	"facebook": "www.facebook.com/", "tiktok": "www.tiktok.com/", "shopee": "shopee.vn/",
	"zalo": "chat.zalo.me/", "messenger": "www.messenger.com/", "instagram": "www.instagram.com/",
	"spotify": "open.spotify.com/", "discord": "discord.com/app", "github": "github.com/",
	"google maps": "maps.google.com/", "google drive": "drive.google.com/", "netflix": "www.netflix.com/",
	"chatgpt": "chatgpt.com/", "claude": "claude.ai/", "wikipedia": "vi.wikipedia.org/",
	"telegram": "web.telegram.org/", "outlook": "outlook.live.com/", "zoom": "zoom.us/",
}
var equivalents = map[string]string{
	"you tube": "youtube", "za lo": "zalo", "tik tok": "tiktok", "face book": "facebook", "fb": "facebook",
	"google chrome": "chrome", "g mail": "gmail", "vs code": "visual studio code", "vscode": "visual studio code",
	"microsoft edge": "edge", "msedge": "edge", "ms edge": "edge", "mozilla firefox": "firefox", "coccoc": "coc coc",
	"winword": "word", "microsoft word": "word", "microsoft excel": "excel", "powerpnt": "powerpoint",
	"microsoft powerpoint": "powerpoint", "power point": "powerpoint", "ms teams": "teams", "ms-teams": "teams",
	"microsoft teams": "teams", "brave browser": "brave", "vlc media player": "vlc", "calculator": "calculator",
}

func folded(s string) string {
	s = strings.Map(func(ch rune) rune {
		switch ch {
		case 'à', 'á', 'ả', 'ã', 'ạ', 'ă', 'ằ', 'ắ', 'ẳ', 'ẵ', 'ặ', 'â', 'ầ', 'ấ', 'ẩ', 'ẫ', 'ậ':
			return 'a'
		case 'è', 'é', 'ẻ', 'ẽ', 'ẹ', 'ê', 'ề', 'ế', 'ể', 'ễ', 'ệ':
			return 'e'
		case 'ì', 'í', 'ỉ', 'ĩ', 'ị':
			return 'i'
		case 'ò', 'ó', 'ỏ', 'õ', 'ọ', 'ô', 'ồ', 'ố', 'ổ', 'ỗ', 'ộ', 'ơ', 'ờ', 'ớ', 'ở', 'ỡ', 'ợ':
			return 'o'
		case 'ù', 'ú', 'ủ', 'ũ', 'ụ', 'ư', 'ừ', 'ứ', 'ử', 'ữ', 'ự':
			return 'u'
		case 'ỳ', 'ý', 'ỷ', 'ỹ', 'ỵ':
			return 'y'
		case 'đ':
			return 'd'
		}
		if unicode.Is(unicode.Mn, ch) {
			return -1
		}
		return ch
	}, strings.ToLower(s))
	return strings.Join(strings.Fields(s), " ")
}
func keyName(s string) string {
	k := folded(s)
	if v := equivalents[k]; v != "" {
		return v
	}
	return k
}

var forbiddenExtension = regexp.MustCompile("(?i)[.](?:exe|bat|cmd|vbs|js|msi|ps1|reg|lnk|url|scr|com[0-9]|hta|pif|cpl|dll|jar|zip|rar|vbe|iso|sh|bin|local|internal|localhost|lan|home|invalid|test|onion)$")

func publicDomain(s string) bool {
	return len(s) <= 253 && domainName.MatchString(s) && !forbiddenExtension.MatchString(s) && destination("https://"+s) != ""
}
func namedWebsite(name string) string {
	if link := siteBook[keyName(name)]; link != "" {
		return "https://" + link
	}
	if publicDomain(name) {
		return "https://" + strings.ToLower(name) + "/"
	}
	return ""
}
func explicitWebAddress(s string) bool {
	if len(s) > 4096 || !strings.HasPrefix(strings.ToLower(s), "https://") || strings.ContainsAny(s, "\\\r\n\t ") {
		return false
	}
	u, err := url.Parse(s)
	return err == nil && u.User == nil && (u.Port() == "" || u.Port() == "443") &&
		publicDomain(u.Hostname()) && !forbiddenExtension.MatchString(u.Path) && !strings.ContainsAny(u.Path, "\\\r\n")
}
func parseDesktop(s string) (quickIntent, bool) {
	no := quickIntent{}
	s = strings.TrimRight(s, ".!?… ")
	if m := youtubeFirst.FindStringSubmatch(s); m != nil {
		term := strings.TrimSpace(m[1])
		if term != "" && utf8.RuneCountInString(term) <= 200 && !compoundCommand.MatchString(folded(term)) {
			return quickIntent{"play", term}, true
		}
		return no, false
	}
	if compoundCommand.MatchString(folded(s)) {
		return no, false
	}
	if m := playCommand.FindStringSubmatch(s); m != nil {
		term := strings.Trim(m[1], " “”\"")
		if term != "" && folded(term) != "tren" && utf8.RuneCountInString(term) <= 200 {
			return quickIntent{"play", term}, true
		}
		return no, false
	}
	m := directCommand.FindStringSubmatch(s)
	if m == nil {
		return no, false
	}
	closing := folded(m[1]) != "mo"
	name := appPrefix.ReplaceAllString(m[2], "")
	if closing {
		name = strings.TrimSpace(strings.TrimRight(name, ",，"))
	}
	if !closing && (folded(name) == "trang chu" || folded(name) == "trang web") {
		return no, false
	}
	if closing {
		k := folded(name)
		switch k {
		case "tab", "tab nay", "tab hien tai", "web", "trang web", "website", "web nay", "trang web nay":
			return quickIntent{"tab", ""}, true
		case "tab vua mo", "web vua mo", "trang web vua mo", "the vua mo", "tab moi mo", "tab moi nhat", "tab moi vua mo":
			return quickIntent{"tab", "recent"}, true
		case "trinh duyet", "han trinh duyet", "cua so trinh duyet", "trinh duyet vua mo":
			return quickIntent{"browser", ""}, true
		case "trang chu":
			return no, false
		}
		for _, prefix := range []string{"han trinh duyet ", "trinh duyet ", "han "} {
			if strings.HasPrefix(k, prefix) {
				if b := keyName(strings.TrimPrefix(k, prefix)); b == "chrome" || b == "edge" {
					return quickIntent{"close", map[string]string{"chrome": "Chrome", "edge": "Edge"}[b]}, true
				}
				return no, false
			}
		}
		// Do not let malformed browser phrases fall through to shortcut lookup.
		for _, prefix := range []string{"tab ", "web ", "trang web ", "trinh duyet ", "chrome ", "edge ", "google chrome ", "microsoft edge "} {
			if strings.HasPrefix(k, prefix) {
				return no, false
			}
		}
	}
	kind := "open"
	if closing {
		kind = "close"
	} else if w := webPrefix.FindStringSubmatch(name); w != nil {
		kind = "site"
		name = w[1]
	}
	if !closing && explicitWebAddress(name) {
		return quickIntent{"link", name}, true
	}
	if name == "" || !permittedQuery(strings.TrimPrefix(strings.ToLower(name), "www.")) || strings.Contains(name, "--") || strings.Contains(name, "..") || strings.HasPrefix(name, "-") {
		return no, false
	}
	if strings.Contains(name, ".") && !strings.Contains(name, " ") {
		if !closing && publicDomain(name) {
			return quickIntent{"site", name}, true
		}
		return no, false
	}
	for _, c := range name {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsMark(c) && !strings.ContainsRune(" +#-()_.", c) {
			return no, false
		}
	}
	k := folded(name)
	switch k {
	case "file", "tep", "la", "may tinh", "may", "nguon", "pc", "may tinh cua toi", "windows", "he thong", "tat ca", "ung dung", "phan mem", "trang", "tab", "web", "trang chu", "trang web", "thu muc", "cua so", "trinh duyet", "ung dung nay", "ung dung la", "cua", "len", "giup toi":
		return no, false
	}
	if strings.HasPrefix(k, "file ") || strings.HasPrefix(k, "tep ") || strings.HasPrefix(k, "thu muc ") || strings.HasPrefix(k, "rong ") || strings.Contains(k, " roi ") || strings.Contains(k, " la gi") || strings.Contains(k, " nhu the nao") || strings.Contains(k, " duoc khong") || strings.Contains(k, " va mo ") {
		return no, false
	}
	if len(strings.Fields(k)) > 9 || forbiddenExtension.MatchString(name) || !strings.ContainsFunc(k, unicode.IsLetter) {
		return no, false
	}
	return quickIntent{kind, name}, true
}
func (q quickIntent) targetName() string {
	if q.app == "open" || q.app == "site" || q.app == "close" {
		return q.query
	}
	return q.app
}
