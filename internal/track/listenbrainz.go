package track

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/twoscott/gobble-fm/lastfm"
)

type ListenPayload struct {
	ListenedAt    int64         `json:"listened_at"`
	TrackMetadata TrackMetadata `json:"track_metadata"`
}

type TrackMetadata struct {
	ArtistName     string          `json:"artist_name"`
	TrackName      string          `json:"track_name"`
	ReleaseName    string          `json:"release_name,omitempty"`
	AdditionalInfo *AdditionalInfo `json:"additional_info,omitempty"`
}

type AdditionalInfo struct {
	RecordingMBID string   `json:"recording_mbid,omitempty"`
	ReleaseMBID   string   `json:"release_mbid,omitempty"`
	ArtistMBIDs   []string `json:"artist_mbids,omitempty"`
	TrackNumber   int      `json:"tracknumber,omitempty"`
	Duration      int      `json:"duration,omitempty"`
	AlbumArtist   string   `json:"albumartist,omitempty"`
}

type SubmitListensRequest struct {
	ListenType string          `json:"listen_type"`
	Payload    []ListenPayload `json:"payload"`
}

// ScrobbleListenBrainz submits the tracks to ListenBrainz.
func ScrobbleListenBrainz(token string, tracks lastfm.ScrobbleMultiParams, colours *bool, batch *bool) (success, fail int) {
	if *batch {
		const batchSize = 100
		for i := 0; i < len(tracks); i += batchSize {
			batchTracks := tracks[i:min(i+batchSize, len(tracks))]
			err := submitListenBrainzBatch(token, batchTracks)
			if err != nil {
				fail += len(batchTracks)
				for _, scr := range batchTracks {
					PrintResult(false, colours, scr.Artist, scr.Track)
				}
				continue
			}
			success += len(batchTracks)
			for _, scr := range batchTracks {
				PrintResult(true, colours, scr.Artist, scr.Track)
			}
		}
	} else {
		for _, scr := range tracks {
			err := submitListenBrainzBatch(token, []lastfm.ScrobbleParams{scr})
			if err != nil {
				fail++
				PrintResult(false, colours, scr.Artist, scr.Track)
				continue
			}
			success++
			PrintResult(true, colours, scr.Artist, scr.Track)
		}
	}
	return
}

func submitListenBrainzBatch(token string, tracks []lastfm.ScrobbleParams) error {
	reqBody := buildListenBrainzPayload(tracks)

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", "https://api.listenbrainz.org/1/submit-listens", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Token "+token)
	req.Header.Set("User-Agent", "rb-scrobbler (https://github.com/jeselnik/rb-scrobbler)")

	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API request failed with status %d: %s", resp.StatusCode, string(respBody))
	}

	return nil
}

func buildListenBrainzPayload(tracks []lastfm.ScrobbleParams) SubmitListensRequest {
	payloads := make([]ListenPayload, 0, len(tracks))
	for _, scr := range tracks {
		info := &AdditionalInfo{
			TrackNumber: scr.TrackNumber,
			Duration:    int(time.Duration(scr.Duration) / time.Second),
		}
		if scr.MBID != "" {
			info.RecordingMBID = scr.MBID
		}
		if scr.AlbumArtist != "" {
			info.AlbumArtist = scr.AlbumArtist
		}

		payloads = append(payloads, ListenPayload{
			ListenedAt: scr.Time.Unix(),
			TrackMetadata: TrackMetadata{
				ArtistName:     scr.Artist,
				TrackName:      scr.Track,
				ReleaseName:    scr.Album,
				AdditionalInfo: info,
			},
		})
	}

	return SubmitListensRequest{
		ListenType: "import",
		Payload:    payloads,
	}
}

