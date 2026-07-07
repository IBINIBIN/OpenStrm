package engine

import "strings"

type Filter struct{}

func NewFilter() *Filter {
	return &Filter{}
}

func (f *Filter) Apply(extensions []string, minSizeMB int64, in <-chan FileInfo) <-chan FileInfo {
	out := make(chan FileInfo)

	go func() {
		defer close(out)
		for fi := range in {
			ext := strings.ToLower(extractExt(fi.Name))
			matched := false
			for _, e := range extensions {
				if strings.ToLower(e) == ext {
					matched = true
					break
				}
			}

			if matched {
				if minSizeMB > 0 && fi.Size < minSizeMB*1<<20 {
					// too small, not a media file, but still forward
				} else {
					fi.IsMedia = true
				}
			}

			out <- fi
		}
	}()

	return out
}

func extractExt(name string) string {
	for i := len(name) - 1; i >= 0; i-- {
		if name[i] == '.' {
			return name[i:]
		}
	}
	return ""
}
