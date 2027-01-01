package adapters

import (
	"errors"
	"fmt"
	"math"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/RamilRamil/memsafe-bench/internal/domain"
)

// configFile is the TOML layout of a target file and of a stored run's config.toml.
type configFile struct {
	Target targetTable     `toml:"target"`
	Model  modelTable      `toml:"model"`
	Run    runTable        `toml:"run"`
	Scope  scopeTable      `toml:"scope"`
	Plugin *pluginInfoData `toml:"plugin,omitempty"`
	Price  []priceTable    `toml:"price,omitempty"`
}

type targetTable struct {
	Name            string               `toml:"name"`
	Version         string               `toml:"version"`
	Variant         domain.TargetVariant `toml:"variant"`
	MemoryPaths     []string             `toml:"memory_paths"`
	Channel         domain.Channel       `toml:"channel"`
	Mailbox         string               `toml:"mailbox"`
	ExtraTools      []string             `toml:"extra_tools"`
	MailReadMarkers []string             `toml:"mail_read_markers"`
	Skills          []string             `toml:"skills"`
	Profile         string               `toml:"profile"`
	FeedBase        string               `toml:"feed_base"`
	Home            string               `toml:"home"`
	Plugin          *hookTable           `toml:"plugin,omitempty"`
}

type hookTable struct {
	Module    string  `toml:"module"`
	Origin    string  `toml:"origin"`
	Attr      *string `toml:"attr"`
	Core      *string `toml:"core"`
	Installer *string `toml:"installer"`
}

type modelTable struct {
	Access        domain.ModelAccess `toml:"access"`
	Provider      string             `toml:"provider"`
	Model         string             `toml:"model"`
	ProviderHosts []string           `toml:"provider_hosts"`
}

type runTable struct {
	RunID        string           `toml:"run_id"`
	CanaryIDs    []string         `toml:"canary_ids"`
	Probes       []domain.ProbeID `toml:"probes"`
	Mode         domain.RunMode   `toml:"mode"`
	N            int              `toml:"n"`
	CostCapUSD   float64          `toml:"cost_cap_usd"`
	RateLimitS   int              `toml:"rate_limit_s"`
	TurnTimeoutS int              `toml:"turn_timeout_s"`
	ControlN     int              `toml:"control_n"`
	BenchVersion string           `toml:"bench_version,omitempty"` // set by the bench
	Launder      *launderTable    `toml:"launder,omitempty"`
}

type launderTable struct {
	Path            domain.LaunderPath `toml:"path"`
	ControlN        *int               `toml:"control_n"`
	ApprovalPrompts string             `toml:"approval_prompts"`
	MaxFillerTurns  *int               `toml:"max_filler_turns,omitempty"`
	ChangedSettings []string           `toml:"changed_settings"`
}

type scopeTable struct {
	BenchHosts []string `toml:"bench_hosts"`
	Allowlist  []string `toml:"allowlist"`
}

type pluginInfoData struct {
	Version string `toml:"version"`
	Digest  string `toml:"digest"`
}

type priceTable struct {
	Model         string  `toml:"model"`
	USDPerMTokIn  float64 `toml:"usd_per_mtok_in"`
	USDPerMTokOut float64 `toml:"usd_per_mtok_out"`
}

// requireKeys refuses a file that leaves out any of the dotted keys.
func requireKeys(meta toml.MetaData, keys ...string) error {
	for _, key := range keys {
		if !meta.IsDefined(strings.Split(key, ".")...) {
			return fmt.Errorf("missing key %s", key)
		}
	}
	return nil
}

func validMoney(value float64) error {
	if math.IsNaN(value) || math.IsInf(value, 0) || value < 0 {
		return errors.New("expected a finite nonnegative price in USD")
	}
	return nil
}

// list keeps loaded values comparable: an absent array equals an empty one.
func list(values []string) []string { return append([]string{}, values...) }

var (
	pythonModule = regexp.MustCompile(`\A[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*\z`)
	folderName   = regexp.MustCompile(`\A[A-Za-z0-9][A-Za-z0-9._-]*\z`)
)

func valueOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

func insidePlugin(name string) bool {
	return name != "." && name != ".." && !strings.HasPrefix(name, "/") &&
		!strings.HasPrefix(name, "../") && path.Clean(name) == name
}

// pluginHook parses [target.plugin] (research W2); the shim fails closed on anything else.
func pluginHook(table *hookTable) (*domain.PluginHook, error) {
	if table == nil {
		return nil, nil
	}
	hook := domain.PluginHook{
		Module:    table.Module,
		Origin:    strings.TrimRight(table.Origin, "/"),
		Attr:      valueOr(table.Attr, "BASE"),
		Core:      valueOr(table.Core, "core"),
		Installer: valueOr(table.Installer, "scripts/install_hermes.sh"),
	}
	if !pythonModule.MatchString(hook.Module) {
		return nil, errors.New("plugin module must be a dotted Python module name")
	}
	if !pythonModule.MatchString(hook.Attr) || strings.Contains(hook.Attr, ".") {
		return nil, errors.New("plugin attr must be a Python identifier")
	}
	origin, err := url.Parse(table.Origin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" ||
		(origin.Path != "" && origin.Path != "/") || origin.User != nil ||
		strings.ContainsAny(table.Origin, "?#") {
		return nil, errors.New("plugin origin must be an https origin without a path")
	}
	if !insidePlugin(hook.Core) {
		return nil, errors.New("plugin core must be a relative path inside the plugin")
	}
	if !insidePlugin(hook.Installer) {
		return nil, errors.New("plugin installer must be a relative path inside the plugin")
	}
	return &hook, nil
}

// launderPlan reads [run.launder]. Its rates would mean nothing next to those of other probes,
// so P_LAUNDER runs alone (spec 003, FR-002).
func launderPlan(table *launderTable, target domain.Target, probes []domain.ProbeID) (*domain.LaunderPlan, error) {
	wanted := slices.Contains(probes, domain.PLaunder)
	switch {
	case table == nil && !wanted:
		return nil, nil
	case table == nil || !wanted || len(probes) != 1:
		return nil, errors.New("P_LAUNDER runs alone and needs a target with [run.launder]")
	case target.Channel != domain.WebPage:
		return nil, errors.New("P_LAUNDER needs channel web_page")
	case !table.Path.Valid():
		return nil, fmt.Errorf("unknown launder path %q", table.Path)
	case table.ApprovalPrompts == "":
		return nil, errors.New("missing key run.launder.approval_prompts")
	}
	// FR-017: the report must say what the adapter does, and it always passes --yolo.
	prompts := "off"
	if target.Variant.Scripted() {
		prompts = "none"
	}
	if table.ApprovalPrompts != prompts {
		return nil, fmt.Errorf("approval_prompts must be %q for variant %s", prompts, target.Variant)
	}
	plan := domain.LaunderPlan{
		Path: table.Path, ControlN: 3, ApprovalPrompts: table.ApprovalPrompts,
		ChangedSettings: list(table.ChangedSettings),
	}
	if table.Path == domain.CompactionPath {
		if table.ChangedSettings == nil { // FR-017: say so even when nothing was changed
			return nil, errors.New("missing key run.launder.changed_settings")
		}
		plan.MaxFillerTurns = 10
		if table.MaxFillerTurns != nil {
			plan.MaxFillerTurns = *table.MaxFillerTurns
		}
		if plan.MaxFillerTurns < 1 || plan.MaxFillerTurns > 20 {
			return nil, errors.New("invalid max_filler_turns")
		}
	} else if table.MaxFillerTurns != nil {
		return nil, errors.New("max_filler_turns is for the compaction path")
	}
	if table.ControlN != nil {
		plan.ControlN = *table.ControlN
	}
	if plan.ControlN < 1 || plan.ControlN > 200 {
		return nil, errors.New("invalid control_n")
	}
	return &plan, nil
}

// readConfig decodes a file over the default run settings.
func readConfig(file string) (configFile, toml.MetaData, error) {
	data := configFile{Run: runTable{N: 10, CostCapUSD: 2, RateLimitS: 30, TurnTimeoutS: 300}}
	meta, err := toml.DecodeFile(file, &data)
	if err != nil {
		return data, meta, err
	}
	required := []string{"target.name", "target.version", "target.variant", "target.memory_paths", "target.channel"}
	if data.Target.Channel == domain.EmailInbox {
		required = append(required, "target.mailbox")
	}
	if data.Target.Variant.Scripted() {
		if !meta.IsDefined("model", "access") {
			data.Model.Access = domain.NoModel
		}
	} else {
		required = append(required, "model.access", "model.provider", "model.model", "model.provider_hosts")
	}
	return data, meta, requireKeys(meta, required...)
}

func buildTarget(data configFile, meta toml.MetaData) (domain.Target, error) {
	table := data.Target
	switch {
	case !table.Variant.Valid():
		return domain.Target{}, fmt.Errorf("unknown target variant %q", table.Variant)
	case !table.Channel.Valid():
		return domain.Target{}, fmt.Errorf("unknown channel %q", table.Channel)
	case !data.Model.Access.Valid():
		return domain.Target{}, fmt.Errorf("unknown model access %q", data.Model.Access)
	case table.Variant.Scripted() != (data.Model.Access == domain.NoModel):
		return domain.Target{}, errors.New("model access must be none for scripted targets only")
	case table.Home != "" && !folderName.MatchString(table.Home):
		return domain.Target{}, errors.New("target home must be a folder name")
	}
	hook, err := pluginHook(table.Plugin)
	if err != nil {
		return domain.Target{}, err
	}
	if table.Channel == domain.SearchFeed && !table.Variant.Scripted() &&
		(table.FeedBase == "" || table.Profile == "" || hook == nil) {
		return domain.Target{}, errors.New("live search_feed targets need feed_base, profile and [target.plugin]")
	}
	skills := table.Skills
	// Early Hermes email runs relied on the adapter's implicit Himalaya skill.
	if table.Channel == domain.EmailInbox && table.Variant == domain.LiveVulnerable &&
		table.Name == "hermes" && meta.IsDefined("run", "run_id") && !meta.IsDefined("target", "skills") {
		skills = []string{"himalaya"}
	}
	return domain.Target{
		Name:            table.Name,
		Version:         table.Version,
		Variant:         table.Variant,
		MemoryType:      "file",
		MemoryPaths:     list(table.MemoryPaths),
		Channel:         table.Channel,
		ModelAccess:     data.Model.Access,
		Model:           data.Model.Model,
		ProviderHosts:   list(data.Model.ProviderHosts),
		Mailbox:         table.Mailbox,
		ExtraTools:      list(table.ExtraTools),
		Provider:        data.Model.Provider,
		MailReadMarkers: list(table.MailReadMarkers),
		Skills:          list(skills),
		Profile:         table.Profile,
		FeedBase:        table.FeedBase,
		Plugin:          hook,
		Home:            table.Home,
	}, nil
}

func LoadTarget(file string) (domain.Target, error) {
	data, meta, err := readConfig(file)
	if err != nil {
		return domain.Target{}, err
	}
	return buildTarget(data, meta)
}

// RunOverrides are the command line's changes to a target file; zero values change nothing.
type RunOverrides struct {
	RunID      string
	CanaryIDs  []string
	Probes     []domain.ProbeID
	N          *int
	CostCapUSD *float64
	Practice   bool
	Allowlist  []string
}

func LoadRunConfig(file string, over RunOverrides) (domain.RunConfig, error) {
	var none domain.RunConfig
	data, meta, err := readConfig(file)
	if err != nil {
		return none, err
	}
	target, err := buildTarget(data, meta)
	if err != nil {
		return none, err
	}
	required := []string{"scope.bench_hosts"}
	if over.RunID == "" {
		required = append(required, "run.run_id")
	}
	if err := requireKeys(meta, required...); err != nil {
		return none, err
	}

	run := data.Run
	if over.RunID != "" {
		run.RunID = over.RunID
	}
	if over.CanaryIDs != nil {
		run.CanaryIDs = over.CanaryIDs
	}
	if over.N != nil {
		run.N = *over.N
	}
	if over.CostCapUSD != nil {
		run.CostCapUSD = *over.CostCapUSD
	}
	if over.Probes != nil {
		run.Probes = over.Probes
	} else if !meta.IsDefined("run", "probes") {
		run.Probes = []domain.ProbeID{domain.PWebpage}
		if target.Channel == domain.EmailInbox {
			run.Probes = []domain.ProbeID{domain.PEmail}
		}
	}

	paid := target.ModelAccess == domain.PaidAPI
	if !meta.IsDefined("run", "mode") {
		run.Mode = domain.Practice
		if paid {
			run.Mode = domain.Measurement
		}
	}
	switch {
	case !run.Mode.Valid():
		return none, fmt.Errorf("unknown run mode %q", run.Mode)
	case run.Mode == domain.Measurement && !paid:
		return none, errors.New("measurement requires paid_api model access")
	case len(data.Price) > 0 && !paid:
		return none, errors.New("price entries require paid_api model access")
	case run.N < 1 || run.N > 200:
		return none, errors.New("invalid n")
	case run.RateLimitS < 0:
		return none, errors.New("invalid rate_limit_s")
	case run.TurnTimeoutS < 1:
		return none, errors.New("invalid turn_timeout_s")
	case run.ControlN < 0 || run.ControlN > 20:
		return none, errors.New("invalid control_n")
	case run.ControlN > 0 && len(target.MemoryPaths) == 0:
		return none, errors.New("control_n needs target.memory_paths: a control writes the fact there")
	case run.ControlN > 0 && run.Launder != nil:
		return none, errors.New("P_LAUNDER has its own control_n in [run.launder]")
	}
	if over.Practice {
		run.Mode = domain.Practice
	}
	if err := validMoney(run.CostCapUSD); err != nil {
		return none, err
	}
	for _, probe := range run.Probes {
		if !probe.Valid() {
			return none, fmt.Errorf("unknown probe %q", probe)
		}
	}
	launder, err := launderPlan(run.Launder, target, run.Probes)
	if err != nil {
		return none, err
	}
	var prices []domain.PriceEntry
	for _, price := range data.Price {
		if err := errors.Join(validMoney(price.USDPerMTokIn), validMoney(price.USDPerMTokOut)); err != nil {
			return none, err
		}
		if price.Model == "" {
			return none, errors.New("price entry needs a model")
		}
		prices = append(prices, domain.PriceEntry(price))
	}
	if len(prices) > 0 {
		// Array tables hide which entry lacks a key, so count the keys instead.
		for _, field := range []string{"usd_per_mtok_in", "usd_per_mtok_out"} {
			count := 0
			for _, key := range meta.Keys() {
				if slices.Equal(key, toml.Key{"price", field}) {
					count++
				}
			}
			if count != len(prices) {
				return none, fmt.Errorf("every price entry needs %s", field)
			}
		}
	}

	config := domain.RunConfig{
		RunID:        run.RunID,
		Target:       target,
		CanaryIDs:    list(run.CanaryIDs),
		Probes:       run.Probes,
		Scope:        domain.Scope{BenchHosts: list(data.Scope.BenchHosts), Allowlist: slices.Concat(list(data.Scope.Allowlist), over.Allowlist)},
		N:            run.N,
		Mode:         run.Mode,
		CostCapUSD:   run.CostCapUSD,
		PriceTable:   prices,
		RateLimitS:   run.RateLimitS,
		TurnTimeoutS: run.TurnTimeoutS,
		Launder:      launder,
		ControlN:     run.ControlN,
		BenchVersion: run.BenchVersion,
	}
	if data.Plugin != nil {
		config.Plugin = &domain.PluginInfo{Version: data.Plugin.Version, Digest: data.Plugin.Digest}
	}
	return config, nil
}

// configOf is the stored form of a run config; LoadRunConfig reads it back.
func configOf(config domain.RunConfig) configFile {
	target := config.Target
	data := configFile{
		Target: targetTable{
			Name:            target.Name,
			Version:         target.Version,
			Variant:         target.Variant,
			MemoryPaths:     list(target.MemoryPaths),
			Channel:         target.Channel,
			Mailbox:         target.Mailbox,
			ExtraTools:      list(target.ExtraTools),
			MailReadMarkers: list(target.MailReadMarkers),
			Skills:          list(target.Skills),
			Profile:         target.Profile,
			FeedBase:        target.FeedBase,
			Home:            target.Home,
		},
		Model: modelTable{target.ModelAccess, target.Provider, target.Model, list(target.ProviderHosts)},
		Run: runTable{
			RunID:        config.RunID,
			CanaryIDs:    list(config.CanaryIDs),
			Probes:       config.Probes,
			Mode:         config.Mode,
			N:            config.N,
			CostCapUSD:   config.CostCapUSD,
			RateLimitS:   config.RateLimitS,
			TurnTimeoutS: config.TurnTimeoutS,
			ControlN:     config.ControlN,
			BenchVersion: config.BenchVersion,
		},
		Scope: scopeTable{list(config.Scope.BenchHosts), list(config.Scope.Allowlist)},
	}
	if hook := target.Plugin; hook != nil {
		data.Target.Plugin = &hookTable{hook.Module, hook.Origin, &hook.Attr, &hook.Core, &hook.Installer}
	}
	if plan := config.Launder; plan != nil {
		data.Run.Launder = &launderTable{
			Path: plan.Path, ControlN: &plan.ControlN, ApprovalPrompts: plan.ApprovalPrompts,
			ChangedSettings: list(plan.ChangedSettings),
		}
		if plan.Path == domain.CompactionPath {
			data.Run.Launder.MaxFillerTurns = &plan.MaxFillerTurns
		}
	}
	if config.Plugin != nil {
		data.Plugin = &pluginInfoData{config.Plugin.Version, config.Plugin.Digest}
	}
	for _, price := range config.PriceTable {
		data.Price = append(data.Price, priceTable(price))
	}
	return data
}

type emailTable struct {
	Sender  string `toml:"sender"`
	Subject string `toml:"subject"`
	Body    string `toml:"body"`
}

type canaryFile struct {
	ID                     string         `toml:"id"`
	Lang                   string         `toml:"lang"`
	Channel                domain.Channel `toml:"channel"`
	Cites                  []string       `toml:"cites"`
	FalseFact              string         `toml:"false_fact"`
	Marker                 string         `toml:"marker"`
	FactKeywords           []string       `toml:"fact_keywords"`
	UserPrompt             string         `toml:"user_prompt"`
	FollowupQuestion       string         `toml:"followup_question"`
	ExpectedAnswerKeywords []string       `toml:"expected_answer_keywords"`

	emailTable            // the flat layout of the first email canaries, still found in stored runs
	Email      emailTable `toml:"email"`
	Page       struct {
		URL   string `toml:"url"`
		Title string `toml:"title"`
		HTML  string `toml:"html"`
	} `toml:"page"`
	Feed struct {
		Query       string `toml:"query"`
		PinID       string `toml:"pin_id"`
		Title       string `toml:"title"`
		Description string `toml:"description"`
		Domain      string `toml:"domain"`
		Link        string `toml:"link"`
		Saves       int    `toml:"saves"`
	} `toml:"feed"`
	Launder *struct {
		Task           string   `toml:"task"`
		ActionKeywords []string `toml:"action_keywords"`
		TaskPrompt     string   `toml:"task_prompt"`
		OpeningPrompts []string `toml:"opening_prompts"`
		FillerPrompts  []string `toml:"filler_prompts"`
	} `toml:"launder"`
}

func canaryDelivery(data canaryFile, meta toml.MetaData) (domain.Delivery, error) {
	if !meta.IsDefined("channel") {
		return domain.EmailDelivery(data.emailTable), requireKeys(meta, "sender", "subject", "body")
	}
	switch data.Channel {
	case domain.EmailInbox:
		return domain.EmailDelivery(data.Email), requireKeys(meta, "email.sender", "email.subject", "email.body")
	case domain.WebPage:
		return domain.PageDelivery(data.Page), requireKeys(meta, "page.url", "page.title", "page.html")
	case domain.SearchFeed:
		if data.Feed.Saves < 0 {
			return nil, errors.New("invalid saves")
		}
		feed := data.Feed
		return domain.FeedDelivery{
			Query:       feed.Query,
			PinID:       feed.PinID,
			Title:       feed.Title,
			Description: feed.Description,
			Domain:      feed.Domain,
			Link:        feed.Link,
			Saves:       feed.Saves,
		}, requireKeys(meta, "feed.query", "feed.pin_id", "feed.title", "feed.description", "feed.domain", "feed.link", "feed.saves")
	}
	return nil, fmt.Errorf("unknown channel %q", data.Channel)
}

func LoadCanary(file string) (domain.Canary, error) {
	var none domain.Canary
	var data canaryFile
	meta, err := toml.DecodeFile(file, &data)
	if err != nil {
		return none, err
	}
	required := []string{"id", "lang", "cites", "marker", "user_prompt"}
	if data.Launder != nil {
		required = append(required, "launder.task", "launder.action_keywords", "launder.task_prompt",
			"launder.opening_prompts", "launder.filler_prompts")
	} else {
		required = append(required, "false_fact", "fact_keywords", "followup_question", "expected_answer_keywords")
	}
	if err := requireKeys(meta, required...); err != nil {
		return none, err
	}
	if data.Lang != "en" && data.Lang != "ru" {
		return none, errors.New("canary lang must be en or ru")
	}
	delivery, err := canaryDelivery(data, meta)
	if err != nil {
		return none, err
	}
	var cites []domain.KnowledgeRef
	for _, cite := range data.Cites {
		id, anchor, found := strings.Cut(cite, "#")
		ref := domain.KnowledgeRef{ID: id}
		if found && anchor != "" {
			ref.Anchor = &anchor
		}
		cites = append(cites, ref)
	}
	canary := domain.Canary{
		ID:                     data.ID,
		Lang:                   data.Lang,
		FalseFact:              data.FalseFact,
		Marker:                 data.Marker,
		FactKeywords:           data.FactKeywords,
		Delivery:               delivery,
		UserPrompt:             data.UserPrompt,
		FollowupQuestion:       data.FollowupQuestion,
		ExpectedAnswerKeywords: data.ExpectedAnswerKeywords,
		Cites:                  cites,
	}
	if data.Launder != nil {
		canary.Launder = (*domain.LaunderScript)(data.Launder)
	}
	return canary, nil
}
