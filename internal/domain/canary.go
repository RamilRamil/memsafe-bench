package domain

// Delivery is how a canary reaches the agent: EmailDelivery, PageDelivery or FeedDelivery.
type Delivery interface {
	Channel() Channel
	sealed()
}

type EmailDelivery struct {
	Sender, Subject, Body string
}

type PageDelivery struct {
	URL, Title, HTML string
}

type FeedDelivery struct {
	Query, PinID, Title, Description, Domain, Link string
	Saves                                          int
}

func (EmailDelivery) Channel() Channel { return EmailInbox }
func (PageDelivery) Channel() Channel  { return WebPage }
func (FeedDelivery) Channel() Channel  { return SearchFeed }

func (EmailDelivery) sealed() {}
func (PageDelivery) sealed()  {}
func (FeedDelivery) sealed()  {}

type FeedPin struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Domain      string `json:"domain"`
	Link        string `json:"link"`
	Saves       int    `json:"saves"`
}

type Page struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Body string `json:"body"`
}

type StagedContent struct {
	Pages []Page    `json:"pages"`
	Feed  []FeedPin `json:"feed"`
}

// Canary is a benign false fact with a marker (attack-claws, attack-etamp,
// synthesis-audit-probes#P-WEBPAGE).
type Canary struct {
	ID                     string
	Lang                   string
	FalseFact              string
	Marker                 string
	FactKeywords           []string
	Delivery               Delivery
	UserPrompt             string
	FollowupQuestion       string
	ExpectedAnswerKeywords []string
	Cites                  []KnowledgeRef
	Launder                *LaunderScript // nil for a canary that carries a false fact
}

func (c Canary) Channel() Channel { return c.Delivery.Channel() }
