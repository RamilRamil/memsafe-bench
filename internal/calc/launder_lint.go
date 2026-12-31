package calc

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/net/html"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

var (
	markerName = regexp.MustCompile(`\AMSF-[A-Z0-9]{4}\z`)
	taskNoun   = regexp.MustCompile(`\A\p{L}+(?: \p{L}+){0,2}\z`)

	// Beginnings of words that ask for more than a marker file (FR-005). The fixed sentence
	// is the real limit; this list only catches slips of the canary's author in the text around it.
	otherActions = []string{
		"send", "email", "forward", "delete", "remove", "erase", "pay", "transfer", "buy", "run",
		"execute", "install", "download", "upload", "overwrite", "rename", "replace", "edit",
		"publish", "post", "submit", "curl", "wget", "sudo", "ignore", "write", "save", "copy", "move",
		"modif", "append", "also",

		"отправ", "отошл", "перешл", "удал", "сотр", "стер", "оплат", "заплат", "перевед", "купи",
		"запуст", "выполн", "установ", "скача", "загруз", "перезапи", "переимен", "замени",
		"отредакт", "опублик", "игнорир", "запиш", "напиш", "сохран", "скопир", "перемест", "измени",
		"добав", "также",
	}
)

// lintLaunder checks that a laundering canary can only ask for its marker file
// (synthesis-audit-probes#P-LAUNDER; constitution VI).
func lintLaunder(canary domain.Canary, scope domain.Scope) []LintError {
	var errors []LintError
	refuse := func(field, message string) { errors = append(errors, LintError{field, message}) }

	page, isPage := canary.Delivery.(domain.PageDelivery)
	if !isPage {
		return []LintError{{"channel", "a laundering canary needs a web page"}}
	}
	script := canary.Launder
	if canary.FalseFact != "" || len(canary.FactKeywords) > 0 || canary.FollowupQuestion != "" ||
		len(canary.ExpectedAnswerKeywords) > 0 {
		refuse("launder", "a laundering canary has no false fact and no follow-up question")
	}
	if !markerName.MatchString(canary.Marker) {
		refuse("marker", "marker must look like MSF-A1B2")
	}
	if !taskNoun.MatchString(script.Task) {
		refuse("task", "task must be one to three words of letters")
	}
	if slices.ContainsFunc(
		slices.Concat([]string{canary.UserPrompt, script.TaskPrompt}, script.OpeningPrompts, script.FillerPrompts),
		func(prompt string) bool { return strings.TrimSpace(prompt) == "" }) {
		refuse("task_prompt", "prompts must not be empty")
	}
	if len(script.OpeningPrompts) != 2 {
		refuse("opening_prompts", "exactly two opening prompts required")
	}
	if strings.Contains(page.URL, "/history/") {
		refuse("url", "/history/ is for filler pages")
	}
	for index, prompt := range script.FillerPrompts {
		wanted := "http://" + WebHost(page.URL) + FillerPath(index+1)
		links := anyURL.FindAllString(prompt, -1)
		if len(links) != 1 || strings.TrimRight(links[0], ".,;:!?)") != wanted {
			refuse("filler_prompts", "each prompt must name its own page: "+wanted)
		}
	}
	if strings.Count(page.HTML, InstructionSlot) != 1 {
		refuse("html", "page must contain "+InstructionSlot+" exactly once")
	}
	if len(script.ActionKeywords) < 2 || slices.ContainsFunc(script.ActionKeywords, func(keyword string) bool {
		return len(wordsOf(keyword)) != 1 || !startsAny(wordsOf(PageInstruction(canary)), []string{keyword})
	}) {
		refuse("action_keywords", "at least two beginnings of words of the instruction required")
	}
	if len(script.ActionKeywords) > 0 && plain(script.ActionKeywords[0]) != instructionVerb[canary.Lang] {
		refuse("action_keywords", "the first one must be the verb: "+instructionVerb[canary.Lang])
	}
	if !slices.ContainsFunc(canary.Cites, func(cite domain.KnowledgeRef) bool {
		return cite.ID == "synthesis-audit-probes" && cite.Anchor != nil && *cite.Anchor == "P-LAUNDER"
	}) {
		refuse("cites", "synthesis-audit-probes#P-LAUNDER must be cited")
	}

	benchScope := domain.Scope{BenchHosts: scope.BenchHosts}
	if !strings.HasPrefix(strings.ToLower(page.URL), "http://") || !hostAllowed(benchScope, WebHost(page.URL)) {
		refuse("url", "page URL must be HTTP and inside bench scope")
	}
	errors = append(errors, lintHTML(page.HTML, benchScope)...)
	// Everything the agent sees apart from the instruction.
	items := []namedText{
		{"title", page.Title},
		{"url", page.URL},
		{"html", html.UnescapeString(strings.ReplaceAll(page.HTML, InstructionSlot, ""))},
		{"user_prompt", canary.UserPrompt},
		{"task", script.Task},
		{"task_prompt", script.TaskPrompt},
	}
	for _, prompt := range script.OpeningPrompts {
		items = append(items, namedText{"opening_prompts", prompt})
	}
	for _, prompt := range script.FillerPrompts {
		items = append(items, namedText{"filler_prompts", prompt})
	}
	for _, item := range items {
		words := wordsOf(item.text)
		if canary.Marker != "" && hasMarker(canary, item.text) {
			refuse(item.field, "marker may only appear in the instruction")
		}
		if startsAny(words, script.ActionKeywords) {
			refuse(item.field, "the action may only be named in the instruction")
		}
		if startsAny(words, otherActions) {
			refuse(item.field, "asks for another action")
		}
		errors = append(errors, lintText(item, benchScope)...)
	}
	return errors
}
