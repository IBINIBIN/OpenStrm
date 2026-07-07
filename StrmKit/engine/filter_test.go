package engine

import (
	"testing"
)

func TestFilter_Apply_MediaExtensions(t *testing.T) {
	in := make(chan FileInfo, 3)
	in <- FileInfo{Name: "movie.mp4", Size: 1 << 30, IsMedia: false}
	in <- FileInfo{Name: "show.mkv", Size: 2 << 30, IsMedia: false}
	in <- FileInfo{Name: "subtitle.srt", Size: 1024, IsMedia: false}
	close(in)

	f := &Filter{}
	exts := []string{".mp4", ".mkv", ".ts"}
	out := f.Apply(exts, 0, in)

	var results []FileInfo
	for fi := range out {
		results = append(results, fi)
	}

	if len(results) != 3 {
		t.Fatalf("expected 3 files, got %d", len(results))
	}
	if !results[0].IsMedia {
		t.Errorf("%s should be media", results[0].Name)
	}
	if !results[1].IsMedia {
		t.Errorf("%s should be media", results[1].Name)
	}
	if results[2].IsMedia {
		t.Errorf("%s should NOT be media", results[2].Name)
	}
}

func TestFilter_Apply_MinSize(t *testing.T) {
	in := make(chan FileInfo, 2)
	in <- FileInfo{Name: "small.mp4", Size: 5 << 20, IsMedia: false} // 5MB
	in <- FileInfo{Name: "big.mp4", Size: 50 << 20, IsMedia: false}  // 50MB
	close(in)

	f := &Filter{}
	out := f.Apply([]string{".mp4"}, 10, in) // min 10MB

	var results []FileInfo
	for fi := range out {
		results = append(results, fi)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 files, got %d", len(results))
	}
	if results[0].IsMedia {
		t.Errorf("small.mp4 should NOT be media (below min size)")
	}
	if !results[1].IsMedia {
		t.Errorf("big.mp4 should be media")
	}
}

func TestFilter_Apply_CaseInsensitive(t *testing.T) {
	in := make(chan FileInfo, 1)
	in <- FileInfo{Name: "Movie.MP4", Size: 1 << 30, IsMedia: false}
	close(in)

	f := &Filter{}
	out := f.Apply([]string{".mp4"}, 0, in)

	for fi := range out {
		if !fi.IsMedia {
			t.Errorf("%s should match .mp4 case-insensitive", fi.Name)
		}
	}
}
