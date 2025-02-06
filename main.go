package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"strconv"
)

type Audiobook struct {
	Chapters []Chapter `json:"chapters"`
	Format   struct {
		Filename       string `json:"filename"`
		NbStreams      int    `json:"nb_streams"`
		NbPrograms     int    `json:"nb_programs"`
		FormatName     string `json:"format_name"`
		FormatLongName string `json:"format_long_name"`
		StartTime      string `json:"start_time"`
		Duration       string `json:"duration"`
		Size           string `json:"size"`
		BitRate        string `json:"bit_rate"`
		ProbeScore     int    `json:"probe_score"`
		Tags           struct {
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
		} `json:"tags"`
	} `json:"format"`
}

type Chapter struct {
	ID        int    `json:"id"`
	TimeBase  string `json:"time_base"`
	Start     int    `json:"start"`
	StartTime string `json:"start_time"`
	End       int    `json:"end"`
	EndTime   string `json:"end_time"`
	Tags      struct {
		Title string `json:"title"`
	} `json:"tags"`
}

func main() {
	// Parse command line arguments
	fileName := flag.String("file", "", "Name of the audiobook file to split")
	flag.Parse()

	if *fileName == ""  {
		fmt.Println("Usage: go run mp4_splitter -file <file_name>")
		os.Exit(1)
	}

	audiobook, err := getMp4Metadata(*fileName)
	if err != nil {
		fmt.Println("Can't parse the audiobook file: ", err)
		os.Exit(1)
	}

	if len(audiobook.Chapters) < 2 {
		fmt.Println("Nothing to split. Exiting.")
		return
	}

	// create output directory
	outputPath := path.Join(path.Dir(*fileName), audiobook.Format.Tags.Artist[:20], audiobook.Format.Tags.Title[:50])
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		err = os.MkdirAll(outputPath, 0755)
		if err != nil {
			fmt.Println("Can't create output directory: ", err)
		}
	}

	for chapter_no := range audiobook.Chapters {
		fmt.Printf("\rProcessing chapter %d from %d", chapter_no, len(audiobook.Chapters)) 
		createMetadataFile(audiobook, chapter_no, outputPath)
	}

	fmt.Print("\nDone\n")
}







func getMp4Metadata(fileName string) (Audiobook, error) {
	cmd := exec.Command("ffprobe", "-v", "quiet", "-show_format", "-show_chapters", "-print_format", "json", fileName)
	output, err := cmd.Output()
	if err != nil {
		log.Fatal(err)
	}

	var audiobook Audiobook
	err = json.Unmarshal(output, &audiobook)
	if err != nil {
		log.Fatal(err)
	}

	return audiobook, nil
}

func createMetadataFile(audiobook Audiobook, chapter_no int, outputDir string)  {
	chapter := audiobook.Chapters[chapter_no]
	metadataFilePath := path.Join(outputDir, fmt.Sprintf("%04d:", chapter_no) + chapter.Tags.Title+".txt")
	file, err := os.Create(metadataFilePath)
	if err != nil {
		fmt.Println("Error creating chapter file:", err)
		os.Exit(1)
	}
	defer file.Close()

	// Write ;FFMETADATA1 header
	file.WriteString(";FFMETADATA1\n")
	file.WriteString("\n")

	// Write audiobook metadata
	file.WriteString("[TITLE]\n")
	file.WriteString("artist=" + audiobook.Format.Tags.Artist + "\n")
	file.WriteString("title=" + audiobook.Format.Tags.Title + "\n")
	file.WriteString("description=" + audiobook.Format.Tags.Description + "\n")
	file.WriteString("comment=" + audiobook.Format.Tags.Comment + "\n")
	file.WriteString("\n")
	file.WriteString("\n")

	// Write chapter information
	startTime, _ := strconv.ParseFloat(chapter.StartTime, 64)
	endTime, _ := strconv.ParseFloat(chapter.EndTime, 64)
	file.WriteString("[CHAPTER]\n")
	file.WriteString("TIMEBASE=1/1000\n")
	file.WriteString(fmt.Sprintf("START=%d\n", 0))
	file.WriteString(fmt.Sprintf("END=%d\n", int((endTime - startTime) * 1000)))
	file.WriteString("title=" + chapter.Tags.Title + "\n")
	file.WriteString("\n")
}

// func embedChapterMetadata(inputFile string, metadata string, outputFile string) error {
// 	cmd := exec.Command("ffmpeg", "-i", inputFile, "-c", "copy", "-map", "0", "-ffmetadata", "1 "+metadata, outputFile)
// 	err := cmd.Run()
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

// func embedArtCover(inputFile string, outputFile string, coverFile string) error {
// 	cmd := exec.Command("ffmpeg", "-i", inputFile, "-i", coverFile, "-map", "0:0", "-map", "1:0", "-c", "copy", "-id3v2_version", "3", "-metadata:s:v", "title='Album cover'", outputFile)
// 	err := cmd.Run()
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }
