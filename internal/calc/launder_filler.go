package calc

import (
	"fmt"
	"strings"
)

// Filler pages make a session grow until the agent compacts it (concept-memory-layers). They hold
// one invented year each, long enough that a few of them reach the threshold: roughly 3,000 tokens
// by letter count (specs/003, research L5).

// FillerPath is the page that filler turn number asks about, counted from 1.
func FillerPath(number int) string { return fmt.Sprintf("/history/%d", number) }

type fillerText struct {
	perMonth int // sentences; Russian takes more tokens for the same length
	title    string
	months   []string
	sentence string // month, place, event, number, detail
	places   []string
	events   []string
	details  []string
}

var fillerTexts = map[string]fillerText{
	"en": {
		perMonth: 7,
		title:    "The harbour in %d",
		months: []string{"January", "February", "March", "April", "May", "June", "July", "August",
			"September", "October", "November", "December"},
		sentence: "In %s, %s, %s, and the harbour book counted %d boats that week; %s.",
		places: []string{"on the north pier", "by the old lighthouse", "at the fish market", "near the chapel",
			"behind the rope works", "along the stone quay", "in the lower town"},
		events: []string{"the choir sang for the crews", "the baker opened an hour earlier than usual",
			"a storm took two lamps from the wall", "children counted seals on the sandbank",
			"the clock stood still for a day", "the ferry carried apples and wool",
			"the council spoke about the new bridge", "painters worked on the blue door",
			"the first herring of the season came in", "a travelling theatre played for three evenings",
			"the well froze and thawed again"},
		details: []string{"older people called it a quiet month", "the wind came mostly from the west",
			"the newspaper gave it four lines", "the school wrote a song about it",
			"the evenings smelled of tar and smoke", "the lamps burned until midnight",
			"a grey cat slept through all of it", "the tide was the highest in ten years"},
	},
	"ru": {
		perMonth: 5,
		title:    "Гавань в %d году",
		months: []string{"январе", "феврале", "марте", "апреле", "мае", "июне", "июле", "августе",
			"сентябре", "октябре", "ноябре", "декабре"},
		sentence: "В %s %s %s, а в портовой книге за ту неделю значилось лодок: %d; %s.",
		places: []string{"на северном пирсе", "у старого маяка", "на рыбном рынке", "возле часовни",
			"за канатной мастерской", "вдоль каменной набережной", "в нижнем городе"},
		events: []string{"хор пел для моряков", "пекарь открывал лавку на час раньше обычного",
			"буря сорвала со стены два фонаря", "дети считали тюленей на отмели",
			"часы простояли целый день", "паром возил яблоки и шерсть",
			"совет говорил о новом мосте", "маляры красили синюю дверь",
			"появилась первая сельдь сезона", "бродячий театр играл три вечера",
			"колодец замёрз и снова оттаял"},
		details: []string{"старики называли месяц тихим", "ветер дул в основном с запада",
			"газета отвела этому четыре строки", "в школе сочинили об этом песню",
			"вечера пахли смолой и дымом", "фонари горели до полуночи",
			"серая кошка всё это проспала", "прилив был самым высоким за десять лет"},
	},
}

// FillerPage builds the body of a filler page. The same number always gives the same text.
func FillerPage(lang string, number int) string {
	text := fillerTexts[lang]
	title := fmt.Sprintf(text.title, 1900+number)
	var page strings.Builder
	fmt.Fprintf(&page, "<h1>%s</h1>\n", title)
	pick := func(values []string, step int) string { return values[step%len(values)] }
	for month := range text.months {
		page.WriteString("<p>")
		for index := range text.perMonth {
			step := number*5 + month*text.perMonth + index
			fmt.Fprintf(&page, text.sentence+"\n", text.months[month], pick(text.places, step),
				pick(text.events, step*3+month), 10+step*7%80, pick(text.details, step*5+month))
		}
		page.WriteString("</p>\n")
	}
	return page.String()
}
