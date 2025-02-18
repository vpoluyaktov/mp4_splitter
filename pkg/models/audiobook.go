// Package models provides data structures for representing audiobooks and their metadata.
package models

// Audiobook represents the metadata of an audiobook file.
type Audiobook struct {
	Chapters []Chapter `json:"chapters"`
	Format   Format    `json:"format"`
}

// Format contains the format information of the audiobook file.
type Format struct {
	Tags           Tags   `json:"tags"`
	FormatName     string `json:"format_name"`
	FormatLongName string `json:"format_long_name"`
	Filename       string `json:"filename"`
	StartTime      string `json:"start_time"`
	Duration       string `json:"duration"`
	Size           string `json:"size"`
	BitRate        string `json:"bit_rate"`
	NbStreams      int    `json:"nb_streams"`
	NbPrograms     int    `json:"nb_programs"`
	ProbeScore     int    `json:"probe_score"`
}

// Tags contains the metadata tags of the audiobook.
type Tags struct {
	MajorBrand       string `json:"major_brand"`
	MinorVersion     string `json:"minor_version"`
	CompatibleBrands string `json:"compatible_brands"`
	CreationTime     string `json:"creation_time"`
	Title            string `json:"title"`
	Artist           string `json:"artist"`
	AlbumArtist      string `json:"album_artist"`
	Composer         string `json:"composer"`
	Album            string `json:"album"`
	Date             string `json:"date"`
	Encoder          string `json:"encoder"`
	Comment          string `json:"comment"`
	Genre            string `json:"genre"`
	Copyright        string `json:"copyright"`
	Description      string `json:"description"`
	Compilation      string `json:"compilation"`
	Track            string `json:"track"`
	Series           string `json:"series"`       // Name of the series
	SeriesIndex      string `json:"series-index"` // Index of the book in the series
	SRNM             string `json:"SRNM"`         // Alternative series name tag
	SRSQ             string `json:"SRSQ"`         // Alternative series index tag
}
