package scheduler

import (
	"reflect"
	"testing"
)

func TestReadyWaitsForEveryParent(t *testing.T) {
	graph := map[string][]string{"text": nil, "images": nil, "publish": {"text", "images"}}
	got, err := Ready(graph, map[string]bool{"text": true}, nil)
	if err != nil || !reflect.DeepEqual(got, []string{"images"}) {
		t.Fatalf("ready = %v, error = %v", got, err)
	}
	got, err = Ready(graph, map[string]bool{"text": true, "images": true}, nil)
	if err != nil || !reflect.DeepEqual(got, []string{"publish"}) {
		t.Fatalf("ready = %v, error = %v", got, err)
	}
}

func TestReadyRejectsInvalidGraph(t *testing.T) {
	for _, graph := range []map[string][]string{
		{"a": {"missing"}},
		{"a": {"b"}, "b": {"a"}},
	} {
		if _, err := Ready(graph, nil, nil); err == nil {
			t.Fatalf("accepted invalid graph: %v", graph)
		}
	}
}
