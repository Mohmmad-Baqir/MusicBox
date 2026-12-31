package spotify

import (
	"MusicBox/internal/ytdlp"
	"math"
	"slices"
	"strings"
	"unicode"
)

const (
	// minScore rejects videos that share little with the track.
	minScore = 50

	// closeLength is how many seconds a video may differ from the track when
	// the title or artist does not match and length has to make up for it.
	closeLength = 3
)

// versionWords mark a recording that differs from the plain studio one.
var versionWords = []string{
	"live", "cover", "remix", "karaoke", "instrumental", "acoustic", "slowed",
	"reverb", "nightcore", "sped", "8d", "432hz", "demo", "reaction", "tutorial",
	"unplugged", "performs", "performance", "concert", "session", "sessions",
	"extended", "boosted", "loop", "pitch",
}

// rank returns the videos that could be the track, best first.
func rank(track TrackInfo, videos []ytdlp.Video) []ytdlp.Video {
	type scored struct {
		video ytdlp.Video
		score float64
	}
	var matches []scored
	for i, v := range videos {
		// YouTube's own order settles near ties.
		if s := score(track, v) - float64(i); s >= minScore {
			matches = append(matches, scored{v, s})
		}
	}
	slices.SortStableFunc(matches, func(a, b scored) int {
		switch {
		case a.score > b.score:
			return -1
		case a.score < b.score:
			return 1
		}
		return 0
	})
	ranked := make([]ytdlp.Video, len(matches))
	for i, m := range matches {
		ranked[i] = m.video
	}
	return ranked
}

func score(track TrackInfo, v ytdlp.Video) float64 {
	title := normalize(v.Title)
	channel := normalize(v.Channel)
	artist := normalize(track.Artist)
	fullTitle := normalize(track.Title)

	reject := math.Inf(-1)

	off := 0.0
	if length := track.Duration.Seconds(); length > 0 {
		off = math.Abs(v.Duration - length)
		// Music videos can have an intro, but nothing near a 10 hour loop.
		if v.Duration == 0 || off > max(30, length/10) {
			return reject
		}
	}
	artistMatch := coverage(artist, title+" "+channel)
	if artistMatch < 0.5 && off > closeLength {
		return reject // probably someone else's song with the same title
	}
	titleMatch := titleCoverage(track.Title, v.Title)
	if titleMatch < 0.5 {
		// "Idol" may be listed as "アイドル". Only believe that if all else fits.
		translated := hasNonLatin(track.Title) != hasNonLatin(v.Title)
		if !translated || artistMatch < 1 || track.Duration == 0 || off > closeLength {
			return reject
		}
		titleMatch = 0.5
	}
	total := 40*titleMatch +
		15*coverage(fullTitle, title) + // tells "Song" from "Song - 2022 Remaster"
		30*artistMatch
	if artist != "" && (channel == artist || channel == artist+" topic") {
		total += 10
	}

	if track.Duration > 0 {
		total += max(40-2*off, -40)
	}

	// The artist counts as expected so that a band called "Live" is no problem.
	expected := fullTitle + " " + artist
	for _, w := range versionWords {
		if hasWord(title, w) != hasWord(fullTitle, w) && !(hasWord(title, w) && hasWord(expected, w)) {
			total -= 30
		}
	}
	return total
}

// coreTitle drops additions such as "(feat. X)" and " - Remastered 2009".
func coreTitle(title string) string {
	core, _, _ := strings.Cut(title, " - ")
	if i := strings.IndexAny(core, "(["); i > 0 {
		core = core[:i]
	}
	return core
}

// titleCoverage is the share of the track's title found in the video's title.
func titleCoverage(track, video string) float64 {
	core := coreTitle(track)
	if words := normalize(core); words != "" {
		return coverage(words, normalize(video))
	}
	// Nothing but symbols, such as "???".
	if core = strings.TrimSpace(core); core != "" && strings.Contains(video, core) {
		return 1
	}
	return 0
}

func hasNonLatin(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return unicode.IsLetter(r) && !unicode.Is(unicode.Latin, r) }) >= 0
}

// coverage is the share of the words in want that also appear in text.
func coverage(want, text string) float64 {
	words := strings.Fields(want)
	if len(words) == 0 {
		return 0
	}
	found := 0
	for _, w := range words {
		if hasWord(text, w) {
			found++
		}
	}
	return float64(found) / float64(len(words))
}

func hasWord(text, word string) bool {
	if strings.Contains(" "+text+" ", " "+word+" ") {
		return true
	}
	// Japanese, Chinese and others do not put spaces between words.
	return strings.IndexFunc(word, func(r rune) bool { return r > unicode.MaxASCII }) >= 0 && strings.Contains(text, word)
}

var plainLetters = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ä", "a", "ã", "a", "å", "a", "ç", "c",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "í", "i", "ì", "i", "î", "i", "ï", "i",
	"ñ", "n", "ó", "o", "ò", "o", "ô", "o", "ö", "o", "õ", "o", "ø", "o",
	"ú", "u", "ù", "u", "û", "u", "ü", "u", "ý", "y", "ÿ", "y",
	"'", "", "’", "", "&", " and ",
)

// normalize lowercases text, strips common accents and turns punctuation into
// single spaces.
func normalize(s string) string {
	return strings.Join(strings.FieldsFunc(plainLetters.Replace(strings.ToLower(s)), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	}), " ")
}
