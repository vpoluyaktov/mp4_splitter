package models

// Chapter represents a single chapter in the audiobook.
type Chapter struct {
	Tags      ChapterTags `json:"tags"`
	TimeBase  string      `json:"time_base"`
	StartTime string      `json:"start_time"`
	EndTime   string      `json:"end_time"`
	ID        int         `json:"id"`
	Start     int         `json:"start"`
	End       int         `json:"end"`
}

// ChapterTags contains the metadata tags for a chapter.
type ChapterTags struct {
	Title string `json:"title"`
}
