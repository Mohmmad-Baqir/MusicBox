package spotify

import (
	"MusicBox/internal/ytdlp"
	"context"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func video(id string, seconds float64, title, channel string) ytdlp.Video {
	return ytdlp.Video{ID: id, Title: title, Channel: channel, Duration: seconds}
}

// The videos are real search results, in YouTube's order.
func TestRank(t *testing.T) {
	forever := []ytdlp.Video{
		video("official", 204, "Rick Astley - Together Forever (Official Video) [4K Remaster]", "Rick Astley"),
		video("lyrics", 204, "Together Forever - Rick Astley ( Lyrics )", "Aurora"),
		video("2022", 206, "Together Forever (2022 - Remaster)", "Rick Astley"),
		video("live", 195, "Rick Astley - Together Forever (1987 live HD)", "80s Rec."),
	}
	for _, tc := range []struct {
		title, artist string
		seconds       int
		videos        []ytdlp.Video
		want          string // empty if nothing should match
	}{
		{"You Are So Beautiful", "Zucchero", 176, []ytdlp.Video{
			video("live", 298, `Zucchero performs "You Are So Beautiful" at Mandela Day 2009 from Radio City Music Hall`, "Mandeladay"),
			video("studio", 177, "You Are So Beautiful", "Zucchero"),
		}, "studio"},
		{"Together Forever", "Rick Astley", 205, forever, "official"},
		{"Together Forever - 2022 Remaster", "Rick Astley", 206, forever, "2022"},
		{"All I Want (Live at Madison Square Garden)", "LCD Soundsystem", 355, []ytdlp.Video{
			video("studio", 402, "All I Want", "LCD Soundsystem"),
			video("live", 355, "all i want (live at madison square garden)", "LCD Soundsystem"),
		}, "live"},
		{"Halo", "Beyoncé", 261, []ytdlp.Video{
			video("cover", 261, "Halo (cover)", "Someone"),
			video("official", 262, "Beyonce - Halo", "BeyonceVEVO"),
		}, "official"},
		{"Endpoints", "Glenn Horiuchi", 359, []ytdlp.Video{
			video("other", 359, "Mind Probe", "Glenn Horiuchi Trio - Topic"),
			video("wrong", 712, "Mercy", "Glenn Horiuchi Trio - Topic"),
		}, ""},
		{"Rain", "Sleepy", 180, []ytdlp.Video{video("10 hours", 36000, "Rain", "Sleepy")}, ""},
		{"Hello", "Obscure Band", 200, []ytdlp.Video{video("namesake", 220, "Adele - Hello", "AdeleVEVO")}, ""},
		{"Hello", "Obscure Band", 200, []ytdlp.Video{video("reupload", 201, "Hello", "Some Channel")}, "reupload"},
		{"???", "XXXTENTACION", 120, []ytdlp.Video{
			video("other", 120, "XXXTENTACION - SAD!", "XXXTENTACION"),
			video("symbols", 121, "XXXTENTACION - ???", "XXXTENTACION"),
		}, "symbols"},
		{"Idol", "YOASOBI", 213, []ytdlp.Video{
			video("other", 240, "YOASOBI「夜に駆ける」 Official Music Video", "Ayase / YOASOBI"),
			video("translated", 213, "YOASOBI「アイドル」 Official Music Video", "Ayase / YOASOBI"),
		}, "translated"},
	} {
		track := TrackInfo{Title: tc.title, Artist: tc.artist, Duration: time.Duration(tc.seconds) * time.Second}
		got := ""
		if ranked := rank(track, tc.videos); len(ranked) > 0 {
			got = ranked[0].ID
		}
		if got != tc.want {
			t.Errorf("%s: got %q, want %q", tc.title, got, tc.want)
		}
	}
}

func TestFileNames(t *testing.T) {
	got := fileNames([]TrackInfo{
		{Title: "11:59", Artist: "AC/DC"},
		{Title: "Song", Artist: "Band"},
		{Title: "song", Artist: "Band"},
		{Title: "What?..", Artist: ""},
		{Title: strings.Repeat("椅", 300), Artist: "A"},
	})
	want := []string{"AC_DC - 11_59", "Band - Song", "Band - song (2)", "What_"}
	if !slices.Equal(got[:4], want) {
		t.Errorf("got %q", got[:4])
	}
	if len(got[4]) > 210 || !strings.HasSuffix(got[4], "椅") {
		t.Errorf("long name cut badly: %d bytes", len(got[4]))
	}
}

func TestFolderName(t *testing.T) {
	for _, tc := range [][3]string{
		{"Rock", "abcdefgh", "Rock [abcdef]"},
		{"Rock", "xyz12345", "Rock [xyz123]"},
		{"../..", "abcdefgh", "_ [abcdef]"},
		{"", "abcdefgh", "[abcdef]"},
	} {
		if got := folderName(tc[0], tc[1]); got != tc[2] {
			t.Errorf("%q: got %q, want %q", tc[0], got, tc[2])
		}
	}
}

func TestWriteTags(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg is not installed")
	}
	dir := t.TempDir()
	source, cover, target := filepath.Join(dir, "a.mp3"), filepath.Join(dir, "c.jpg"), filepath.Join(dir, "out.mp3")
	for _, args := range [][]string{
		{"-f", "lavfi", "-i", "sine=duration=1", "-metadata", "comment=from YouTube", source},
		{"-f", "lavfi", "-i", "color=red:size=64x64", "-frames:v", "1", "-update", "1", cover},
	} {
		if out, err := exec.Command("ffmpeg", args...).CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
	}
	track := TrackInfo{Title: "椅子 = \"x\"", Artists: []string{"One", "Two"}, Album: "LP", TrackNumber: 3}
	if err := writeTags(context.Background(), track, source, cover, target); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("ffprobe", "-v", "error", "-show_entries", "format_tags:stream=codec_type", "-of", "default", target).Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"title=椅子 = \"x\"", "artist=One, Two", "album=LP", "track=3", "codec_type=video"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Contains(string(out), "from YouTube") {
		t.Errorf("kept a tag from YouTube:\n%s", out)
	}
}
