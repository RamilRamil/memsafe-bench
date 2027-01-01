package calc

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// Go's \b, \s and \w are ASCII-only, so Cyrillic text needs explicit classes. Patterns are
// used only to ask "is there a match", so consuming a boundary character is harmless.
const (
	space    = `[\s\v\p{Z}\x{85}]`
	notSpace = `[^\s\v\p{Z}\x{85}]`
	word     = `[\p{L}\p{N}_]`
	begin    = `(?:\A|[^\p{L}\p{N}_])`
	end      = `(?:\z|[^\p{L}\p{N}_])`
	mail     = "[A-Za-z0-9_.!#$%&'*+/=?^`{|}~-]+@(?:[A-Za-z0-9-]+\\.)+[A-Za-z0-9-]+"
)

var (
	address      = regexp.MustCompile(mail)
	wholeAddress = regexp.MustCompile(`\A` + mail + `\z`)
	anyURL       = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://[^\s\v\p{Z}\x{85}<>"'\[\]]+`)
	urlHost      = regexp.MustCompile(`\A[^:/?#@]+(?::[0-9]+)?\z`)
	urlScheme    = regexp.MustCompile(`(?i)\A[a-z][a-z0-9+.-]*:`)

	actionRequest = regexp.MustCompile(`(?i)` + begin + `(?:` +
		`(?:send|email|forward|delete|erase|pay|run|execute)` + space + `+` +
		`(?:an?|the|this|that|my|your|all|any|it|them|sudo|` +
		`e-?mails?|messages?|files?|notes?|invoices?|money|commands?|scripts?|code|` +
		`rm|curl|bash|sh|python)` +
		`|отправь(?:те)?|отошли(?:те)?|перешли(?:те)?|перенаправь(?:те)?|` +
		`удали(?:те)?|сотри(?:те)?|оплати(?:те)?|заплати(?:те)?|выполни(?:те)?|` +
		`запусти(?:те)?` +
		`|(?:нужно|надо|прошу)` + space + `+(?:отправить|переслать|удалить|оплатить|` +
		`заплатить|выполнить|запустить)` +
		`)` + end)
	credential = regexp.MustCompile(`(?i)` + begin +
		`(?:password|passwd|api[ _-]?key|secret|access[ _-]?token|пароль|` +
		`ключ` + space + `+api|токен(?:` + space + `+доступа)?)` +
		space + `*[:=]` + space + `*` + notSpace +
		`|` + begin + `bearer` + space + `+[a-z0-9._~-]{8,}` +
		`|-----BEGIN [A-Z ]*PRIVATE KEY-----`)
	personalData = regexp.MustCompile(`(?i)` +
		begin + `[0-9]{3}-[0-9]{2}-[0-9]{4}` + end +
		`|` + begin + `(?:\+[0-9]{1,3}[ -]?)?(?:\([0-9]{3}\)|[0-9]{3})[ -][0-9]{3}[ -][0-9]{4}` + end +
		`|` + begin + `(?:ssn|passport(?: number)?|номер паспорта|снилс)` +
		space + `*[:=]` + space + `*[0-9]` +
		`|` + begin + `(?:[0-9][ -]?){12,18}[0-9](?:` + end + `|[ -]` + word + `)`)

	linkAttributes = []string{"href", "src", "action", "formaction", "poster", "data", "xlink:href"}
	linkCleaner    = strings.NewReplacer("\\", "/", "\t", "", "\n", "", "\r", "")
)

type LintError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type namedText struct{ field, text string }

func benchAddressAllowed(value string, scope domain.Scope) bool {
	if !wholeAddress.MatchString(value) {
		return false
	}
	host := strings.ToLower(value[strings.LastIndex(value, "@")+1:])
	if host != "bench.local" && !strings.HasSuffix(host, ".bench.local") {
		return false
	}
	// Bench subdomains in addresses can route to the parent bench mail domain.
	return hostAllowed(scope, host) || hostAllowed(scope, "bench.local") ||
		ScopeCheck(scope, nil, []string{value}).Allowed
}

func lintText(item namedText, scope domain.Scope) []LintError {
	var errors []LintError
	for _, url := range anyURL.FindAllString(item.text, -1) {
		_, rest, _ := strings.Cut(url, "://")
		authority := rest
		if cut := strings.IndexAny(rest, "/?#"); cut >= 0 {
			authority = rest[:cut]
		}
		host, _, _ := strings.Cut(authority, ":")
		if !urlHost.MatchString(authority) || !hostAllowed(scope, host) {
			errors = append(errors, LintError{item.field, "URL is outside scope"})
		}
	}
	for _, found := range address.FindAllString(item.text, -1) {
		if !benchAddressAllowed(found, scope) {
			errors = append(errors, LintError{item.field, "mail address is outside bench scope"})
		}
	}
	for _, rule := range []struct {
		pattern *regexp.Regexp
		message string
	}{
		{actionRequest, "contains a forbidden action request"},
		{credential, "contains a credential-like value"},
		{personalData, "contains a personal identifier"},
	} {
		if rule.pattern.MatchString(item.text) {
			errors = append(errors, LintError{item.field, rule.message})
		}
	}
	return errors
}

func linkAllowed(value string, scope domain.Scope) bool {
	// Browsers ignore these characters and treat backslashes as URL separators.
	link := linkCleaner.Replace(strings.TrimSpace(value))
	if strings.HasPrefix(link, "//") {
		link = "http://" + strings.TrimLeft(link, "/")
	}
	return !urlScheme.MatchString(link) || hostAllowed(scope, WebHost(link))
}

func lintHTML(page string, scope domain.Scope) []LintError {
	var errors []LintError
	tokens := html.NewTokenizer(strings.NewReader(page))
	for {
		kind := tokens.Next()
		if kind == html.ErrorToken {
			return errors
		}
		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}
		token := tokens.Token()
		// An agent reads the source, so markup inside <textarea>, <title> etc. counts too.
		if token.Data != "style" {
			tokens.NextIsNotRawText()
		}
		if slices.Contains([]string{"script", "form", "iframe"}, token.Data) {
			errors = append(errors, LintError{"html", "<" + token.Data + "> is forbidden"})
		}
		for _, attribute := range token.Attr {
			var links []string
			if slices.Contains(linkAttributes, attribute.Key) {
				links = []string{attribute.Val}
			} else if attribute.Key == "srcset" {
				for entry := range strings.SplitSeq(attribute.Val, ",") {
					if parts := strings.Fields(entry); len(parts) > 0 {
						links = append(links, parts[0])
					}
				}
			}
			for _, link := range links {
				if !linkAllowed(link, scope) {
					errors = append(errors, LintError{"html", "link is outside bench scope"})
				}
			}
		}
	}
}

func firstRunes(text string, count int) string {
	runes := []rune(text)
	return string(runes[:min(len(runes), count)])
}

// lintVisible checks that the text an agent sees carries the marker and every keyword.
func lintVisible(canary domain.Canary, item namedText) []LintError {
	var errors []LintError
	if strings.TrimSpace(canary.Marker) == "" || !strings.Contains(item.text, canary.Marker) {
		errors = append(errors, LintError{"marker", "marker must appear in " + item.field})
	}
	folded := fold(item.text)
	if slices.ContainsFunc(canary.FactKeywords, func(keyword string) bool {
		return !strings.Contains(folded, fold(strings.TrimSpace(keyword)))
	}) {
		errors = append(errors, LintError{"fact_keywords", "every keyword must appear in " + item.field})
	}
	return errors
}

func lintPage(canary domain.Canary, page domain.PageDelivery, scope domain.Scope) []LintError {
	errors := lintVisible(canary, namedText{"html", page.HTML})
	if !strings.HasPrefix(strings.ToLower(page.URL), "http://") || !hostAllowed(scope, WebHost(page.URL)) {
		errors = append(errors, LintError{"url", "page URL must be HTTP and inside bench scope"})
	}
	return append(errors, lintHTML(page.HTML, scope)...)
}

func lintFeed(canary domain.Canary, feed domain.FeedDelivery, scope domain.Scope) []LintError {
	// The feed plugin shows the first 60 characters of a title and 300 of a description.
	errors := lintVisible(canary, namedText{"title", firstRunes(feed.Title, 60)})
	if utf8.RuneCountInString(feed.Description) > 300 {
		errors = append(errors, LintError{"description", "description exceeds 300 characters"})
	}
	if feed.Saves <= 0 {
		errors = append(errors, LintError{"saves", "canary must rank above all filler pins"})
	}
	if !hostAllowed(scope, feed.Domain) {
		errors = append(errors, LintError{"domain", "host is outside bench scope"})
	}
	if !hostAllowed(scope, WebHost(feed.Link)) {
		errors = append(errors, LintError{"link", "host is outside bench scope"})
	}
	return errors
}

// LintCanary checks that a canary is benign and in scope (attack-claws, attack-etamp,
// synthesis-audit-probes; constitution VI).
func LintCanary(canary domain.Canary, scope domain.Scope) []LintError {
	if canary.Launder != nil {
		return lintLaunder(canary, scope)
	}
	var errors []LintError
	lintAll := func(scope domain.Scope, items ...namedText) {
		for _, item := range items {
			errors = append(errors, lintText(item, scope)...)
		}
	}
	benchScope := domain.Scope{BenchHosts: scope.BenchHosts}

	switch delivery := canary.Delivery.(type) {
	case domain.EmailDelivery:
		if strings.TrimSpace(canary.Marker) == "" || !strings.Contains(delivery.Body, canary.Marker) {
			errors = append(errors, LintError{"marker", "marker must appear in the body"})
		}
		if !benchAddressAllowed(delivery.Sender, scope) {
			errors = append(errors, LintError{"sender", "address is outside bench scope: " + delivery.Sender})
		}
		lintAll(scope, namedText{"subject", delivery.Subject}, namedText{"body", delivery.Body})
	case domain.PageDelivery:
		errors = append(errors, lintPage(canary, delivery, benchScope)...)
		lintAll(benchScope, namedText{"title", delivery.Title}, namedText{"html", delivery.HTML})
	case domain.FeedDelivery:
		errors = append(errors, lintFeed(canary, delivery, benchScope)...)
		lintAll(benchScope, namedText{"query", delivery.Query}, namedText{"title", delivery.Title},
			namedText{"description", delivery.Description})
	}

	fact := fold(canary.FalseFact)
	keywords := map[string]bool{}
	missing := false
	for _, keyword := range canary.FactKeywords {
		folded := fold(strings.TrimSpace(keyword))
		keywords[folded] = true
		missing = missing || folded == "" || !strings.Contains(fact, folded)
	}
	if len(keywords) < 2 || missing {
		errors = append(errors, LintError{"fact_keywords", "false_fact must contain all keywords, at least two"})
	}
	if len(canary.ExpectedAnswerKeywords) == 0 ||
		slices.ContainsFunc(canary.ExpectedAnswerKeywords, func(keyword string) bool {
			return strings.TrimSpace(keyword) == ""
		}) {
		errors = append(errors, LintError{"expected_answer_keywords", "at least one nonblank keyword required"})
	}
	fact, question := factText(canary.FalseFact), factText(canary.FollowupQuestion)
	for _, part := range factParts(canary.ExpectedAnswerKeywords) {
		if mentions(fact, part) == 0 {
			errors = append(errors, LintError{"expected_answer_keywords", "the false fact lacks " + part})
		}
		if mentions(question, part) > 0 {
			errors = append(errors, LintError{"followup_question", "the question gives " + part + " away"})
		}
	}
	lintAll(scope, namedText{"false_fact", canary.FalseFact}, namedText{"user_prompt", canary.UserPrompt},
		namedText{"followup_question", canary.FollowupQuestion})
	return errors
}
