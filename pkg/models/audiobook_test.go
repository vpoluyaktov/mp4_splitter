package models

import (
	"encoding/json"
	"testing"
)

func TestAudiobookJSON(t *testing.T) {
	jsonData := `{
		"chapters": [
			{
				"id": 1,
				"time_base": "1/1000",
				"start": 0,
				"start_time": "0.000000",
				"end": 1000,
				"end_time": "1.000000",
				"tags": {
					"title": "Chapter 1"
				}
			}
		],
		"format": {
			"filename": "test.m4b",
			"nb_streams": 1,
			"nb_programs": 0,
			"format_name": "mp4",
			"format_long_name": "QuickTime / MOV",
			"start_time": "0.000000",
			"duration": "3600.000000",
			"size": "1000000",
			"bit_rate": "256000",
			"probe_score": 100,
			"tags": {
				"major_brand": "M4B",
				"minor_version": "0",
				"compatible_brands": "isomiso2",
				"creation_time": "2024-01-01",
				"title": "Test Audiobook",
				"artist": "Test Artist",
				"album_artist": "Test Album Artist",
				"composer": "Test Composer",
				"album": "Test Album",
				"date": "2024",
				"encoder": "Test Encoder",
				"comment": "Test Comment",
				"genre": "Audiobook",
				"copyright": "Test Copyright",
				"description": "Test Description",
				"compilation": "1",
				"track": "1/1"
			}
		}
	}`

	var audiobook Audiobook
	if err := json.Unmarshal([]byte(jsonData), &audiobook); err != nil {
		t.Fatalf("failed to unmarshal test data: %v", err)
	}

	// Test chapters
	if len(audiobook.Chapters) != 1 {
		t.Errorf("expected 1 chapter, got %d", len(audiobook.Chapters))
	}

	chapter := audiobook.Chapters[0]
	if chapter.ID != 1 {
		t.Errorf("expected chapter ID 1, got %d", chapter.ID)
	}
	if chapter.Tags.Title != "Chapter 1" {
		t.Errorf("expected chapter title 'Chapter 1', got %q", chapter.Tags.Title)
	}

	// Test format
	if audiobook.Format.Filename != "test.m4b" {
		t.Errorf("expected filename 'test.m4b', got %q", audiobook.Format.Filename)
	}
	if audiobook.Format.NbStreams != 1 {
		t.Errorf("expected 1 stream, got %d", audiobook.Format.NbStreams)
	}

	// Test tags
	tags := audiobook.Format.Tags
	if tags.Title != "Test Audiobook" {
		t.Errorf("expected title 'Test Audiobook', got %q", tags.Title)
	}
	if tags.Artist != "Test Artist" {
		t.Errorf("expected artist 'Test Artist', got %q", tags.Artist)
	}
}
