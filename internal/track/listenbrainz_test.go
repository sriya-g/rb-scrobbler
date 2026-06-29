package track

import (
	"testing"
	"time"

	"github.com/twoscott/gobble-fm/lastfm"
)

func TestBuildListenBrainzPayload(t *testing.T) {
	tracks := []lastfm.ScrobbleParams{
		{
			Artist:      "Artist A",
			Track:       "Track A",
			Album:       "Album A",
			Time:        time.Unix(1625097600, 0),
			TrackNumber: 3,
			Duration:    lastfm.DurationSeconds(200),
			MBID:        "recording-mbid-123",
			AlbumArtist: "Album Artist A",
		},
	}

	payload := buildListenBrainzPayload(tracks)

	if payload.ListenType != "import" {
		t.Errorf("Expected listen_type to be 'import', got %q", payload.ListenType)
	}

	if len(payload.Payload) != 1 {
		t.Fatalf("Expected 1 payload, got %d", len(payload.Payload))
	}

	p := payload.Payload[0]
	if p.ListenedAt != 1625097600 {
		t.Errorf("Expected listened_at to be 1625097600, got %d", p.ListenedAt)
	}

	if p.TrackMetadata.ArtistName != "Artist A" {
		t.Errorf("Expected artist_name to be 'Artist A', got %q", p.TrackMetadata.ArtistName)
	}

	if p.TrackMetadata.TrackName != "Track A" {
		t.Errorf("Expected track_name to be 'Track A', got %q", p.TrackMetadata.TrackName)
	}

	if p.TrackMetadata.ReleaseName != "Album A" {
		t.Errorf("Expected release_name to be 'Album A', got %q", p.TrackMetadata.ReleaseName)
	}

	if p.TrackMetadata.AdditionalInfo == nil {
		t.Fatal("Expected additional_info to be populated, got nil")
	}

	info := p.TrackMetadata.AdditionalInfo
	if info.TrackNumber != 3 {
		t.Errorf("Expected tracknumber to be 3, got %d", info.TrackNumber)
	}

	if info.Duration != 200 {
		t.Errorf("Expected duration to be 200, got %d", info.Duration)
	}

	if info.RecordingMBID != "recording-mbid-123" {
		t.Errorf("Expected recording_mbid to be 'recording-mbid-123', got %q", info.RecordingMBID)
	}

	if info.AlbumArtist != "Album Artist A" {
		t.Errorf("Expected albumartist to be 'Album Artist A', got %q", info.AlbumArtist)
	}
}
