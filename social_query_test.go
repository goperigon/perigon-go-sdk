package perigon

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestSocialQueryValueSingleAndMultiRoundTrip(t *testing.T) {
	var single SocialQueryValue
	if err := single.FromSocialQueryValue0("solar"); err != nil {
		t.Fatal(err)
	}
	xSingle := SignalXQuery{
		Version:    SignalXQueryVersionV1,
		Query:      &single,
		SearchType: SignalXQuerySearchTypeLATEST,
	}
	rawSingle, err := json.Marshal(xSingle)
	if err != nil {
		t.Fatal(err)
	}
	var decodedSingle SignalXQuery
	if err := json.Unmarshal(rawSingle, &decodedSingle); err != nil {
		t.Fatal(err)
	}
	if decodedSingle.Query == nil {
		t.Fatal("decoded single query is nil")
	}
	gotSingle, err := decodedSingle.Query.AsSocialQueryValue0()
	if err != nil {
		t.Fatal(err)
	}
	if gotSingle != "solar" {
		t.Fatalf("got %q, want %q", gotSingle, "solar")
	}

	var multi SocialQueryValue
	wantMulti := []string{"solar", "wind"}
	if err := multi.FromSocialQueryValue1(wantMulti); err != nil {
		t.Fatal(err)
	}
	xMulti := SignalXQuery{
		Version:    SignalXQueryVersionV1,
		Query:      &multi,
		SearchType: SignalXQuerySearchTypeTOP,
	}
	rawMulti, err := json.Marshal(xMulti)
	if err != nil {
		t.Fatal(err)
	}
	var decodedMulti SignalXQuery
	if err := json.Unmarshal(rawMulti, &decodedMulti); err != nil {
		t.Fatal(err)
	}
	if decodedMulti.Query == nil {
		t.Fatal("decoded multi query is nil")
	}
	gotMulti, err := decodedMulti.Query.AsSocialQueryValue1()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotMulti, wantMulti) {
		t.Fatalf("got %#v, want %#v", gotMulti, wantMulti)
	}
}

func TestSocialQueryModelsUnmarshalWirePayloads(t *testing.T) {
	var reddit SignalRedditQuery
	if err := json.Unmarshal([]byte(`{"version":"V1","query":["gpu","tpu"],"subreddit":"hardware"}`), &reddit); err != nil {
		t.Fatal(err)
	}
	gotReddit, err := reddit.Query.AsSocialQueryValue1()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotReddit, []string{"gpu", "tpu"}) {
		t.Fatalf("reddit query = %#v", gotReddit)
	}

	var linkedIn SignalLinkedInQuery
	if err := json.Unmarshal([]byte(`{"version":"V1","keyword":["OpenAI","Anthropic"]}`), &linkedIn); err != nil {
		t.Fatal(err)
	}
	gotLinkedIn, err := linkedIn.Keyword.AsSocialQueryValue1()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotLinkedIn, []string{"OpenAI", "Anthropic"}) {
		t.Fatalf("linkedin keyword = %#v", gotLinkedIn)
	}

	var linkedInNull SignalLinkedInQuery
	if err := json.Unmarshal([]byte(`{"version":"V1","keyword":null}`), &linkedInNull); err != nil {
		t.Fatal(err)
	}
	if linkedInNull.Keyword != nil {
		t.Fatalf("expected nil keyword, got %#v", linkedInNull.Keyword)
	}

	var podcast SignalPodcastQuery
	if err := json.Unmarshal([]byte(`{"version":"V1","query":["ai chips","gpu supply"]}`), &podcast); err != nil {
		t.Fatal(err)
	}
	gotPodcast, err := podcast.Query.AsSocialQueryValue1()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotPodcast, []string{"ai chips", "gpu supply"}) {
		t.Fatalf("podcast query = %#v", gotPodcast)
	}

	var youtube SignalYoutubeQuery
	if err := json.Unmarshal([]byte(`{"version":"V1","query":"battery tech","channelHandles":["mkbhd"]}`), &youtube); err != nil {
		t.Fatal(err)
	}
	gotYouTube, err := youtube.Query.AsSocialQueryValue0()
	if err != nil {
		t.Fatal(err)
	}
	if gotYouTube != "battery tech" {
		t.Fatalf("youtube query = %q", gotYouTube)
	}
}
