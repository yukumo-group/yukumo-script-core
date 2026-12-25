package domain

// SubtitleType defines type for subtitle
type SubtitleType string

const (
	// SRT defines type srt
	SRT SubtitleType = "srt"
	// STL defines type stl
	STL SubtitleType = "stl"
	// SSAASS defines type ssa/ass
	SSAASS SubtitleType = "ssa/ass"
	// WEBVTT defines type webvtt
	WEBVTT SubtitleType = "vtt"
	// TTML defines type ttml
	TTML SubtitleType = "ttml"
)

// GetAllSubtitleTypes gets all the available subtitles
func GetAllSubtitleTypes() []SubtitleType {
	return []SubtitleType{
		SRT,
		STL,
		SSAASS,
		WEBVTT,
		TTML,
	}
}
