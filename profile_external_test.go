package mosir_sdk_go_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	mosir "github.com/mosir-social/mosir_sdk_go"
)

func TestProfileExternalTwitchDetails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":{"getCurrentProfile":{"external":{"edges":[{"edge":{"detail":{
			"__typename":"ProfileExternalLinkTwitchDetail",
			"handle":"example",
			"streamStatus":{"isLive":true}
		}}}]}}}}`)
	}))
	defer server.Close()

	client := mosir.NewClient(server.URL, "", nil)
	profile, err := client.GetCurrentProfile(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	edges := profile.GetCurrentProfile.External.Edges
	if len(edges) != 1 {
		t.Fatalf("expected one external profile link, got %d", len(edges))
	}
	detail, ok := edges[0].Edge.Detail.(*mosir.ProfileExternalLinkTwitchDetail)
	if !ok || detail.Handle != "example" || !detail.StreamStatus.IsLive {
		t.Fatalf("unexpected Twitch profile details: %+v", edges[0].Edge.Detail)
	}
}
