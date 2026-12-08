package mosir_sdk_go

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMediaUpdated(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			OperationName string            `json:"operationName"`
			Variables     map[string]string `json:"variables"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if request.OperationName != "MediaUpdated" || request.Variables["mediaId"] != "test-media" {
			t.Errorf("unexpected subscription request: %+v", request)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "event: next\ndata: {\"data\":{\"mediaUpdated\":\"READY\"}}\n\nevent: complete\n\n")
	}))
	defer server.Close()

	var status string
	err := NewClient(server.URL, "", nil).MediaUpdated(t.Context(), "test-media", func(response MediaUpdatedWsResponse) error {
		if response.Data == nil {
			return fmt.Errorf("missing subscription data: %+v", response)
		}
		status = string(response.Data.MediaUpdated)
		return nil
	})
	if err != nil || status != "READY" {
		t.Fatalf("MediaUpdated returned status %q and error %v", status, err)
	}
}
