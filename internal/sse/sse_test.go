package sse

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"dandai/internal/domain"

	"github.com/stretchr/testify/assert"
)

func TestNewHub(t *testing.T) {
	hub := NewHub()
	assert.NotNil(t, hub, "NewHub should not return nil")
	assert.Equal(t, 0, len(hub.connections), "new hub should have no connections")
	assert.Nil(t, hub.snapshot, "new hub should have no snapshot")
	assert.False(t, hub.generating, "new hub should not be generating")
}

func TestRegisterUnregister(t *testing.T) {
	hub := NewHub()
	ch := make(chan Event, 1)

	hub.Register(ch)
	assert.Equal(t, 1, len(hub.connections), "should have one connection after Register")

	// Broadcast should deliver to the registered channel.
	hub.Broadcast(Event{Type: "test"})
	select {
	case evt := <-ch:
		assert.Equal(t, "test", evt.Type)
	default:
		t.Fatal("Broadcast did not deliver to registered channel")
	}

	hub.Unregister(ch)
	assert.Equal(t, 0, len(hub.connections), "should have no connections after Unregister")
}

func TestUnregisterClosesChannel(t *testing.T) {
	hub := NewHub()
	ch := make(chan Event, 1)
	hub.Register(ch)

	hub.Unregister(ch)

	// Reading from a closed channel returns zero value and false.
	_, ok := <-ch
	assert.False(t, ok, "unregistered channel should be closed")
}

func TestUpdateSnapshot_setsSnapshotAndBroadcasts(t *testing.T) {
	hub := NewHub()

	sess := &domain.GameSession{ID: "sess-1", Status: domain.StatusPlaying, Title: "Test Adventure"}

	// Register two connections.
	ch1 := make(chan Event, 4)
	ch2 := make(chan Event, 4)
	hub.Register(ch1)
	hub.Register(ch2)

	hub.UpdateSnapshot(sess)

	assert.Same(t, sess, hub.snapshot, "snapshot should be set")
	assert.False(t, hub.generating, "generating should be reset to false")

	// Both connections receive the snapshot event.
	var evt1, evt2 Event
	select {
	case evt1 = <-ch1:
	case <-time.After(time.Millisecond):
		t.Fatal("ch1 did not receive event")
	}
	select {
	case evt2 = <-ch2:
	case <-time.After(time.Millisecond):
		t.Fatal("ch2 did not receive event")
	}

	assert.Equal(t, "snapshot", evt1.Type)
	assert.Equal(t, "snapshot", evt2.Type)

	// Verify data decodes to the same session.
	var data1, data2 domain.GameSession
	err1 := json.Unmarshal(evt1.Data, &data1)
	err2 := json.Unmarshal(evt2.Data, &data2)
	assert.NoError(t, err1)
	assert.NoError(t, err2)
	assert.Equal(t, sess.ID, data1.ID)
	assert.Equal(t, sess.Title, data1.Title)
	assert.Equal(t, data1, data2)
}

func TestSetGenerating_broadcastsStatus(t *testing.T) {
	hub := NewHub()
	ch := make(chan Event, 4)
	hub.Register(ch)

	hub.SetGenerating(true)

	select {
	case evt := <-ch:
		assert.Equal(t, "status", evt.Type)
		var payload struct{ Generating bool }
		err := json.Unmarshal(evt.Data, &payload)
		assert.NoError(t, err)
		assert.True(t, payload.Generating)
	default:
		t.Fatal("Broadcast did not deliver status event")
	}

	assert.True(t, hub.Generating())

	hub.SetGenerating(false)
	assert.False(t, hub.Generating())
}

func TestGenerating_returnsValue(t *testing.T) {
	hub := NewHub()
	assert.False(t, hub.Generating())

	hub.SetGenerating(true)
	assert.True(t, hub.Generating())
}

func TestBroadcast_sendsToAllConnections(t *testing.T) {
	hub := NewHub()
	ch1 := make(chan Event, 4)
	ch2 := make(chan Event, 4)
	ch3 := make(chan Event, 4)
	hub.Register(ch1)
	hub.Register(ch2)
	hub.Register(ch3)

	msg := Event{Type: "custom", Data: json.RawMessage(`{"key":"value"}`)}
	hub.Broadcast(msg)

	var results []Event
	for _, ch := range []chan Event{ch1, ch2, ch3} {
		select {
		case evt := <-ch:
			results = append(results, evt)
		default:
			t.Fatal("connection did not receive broadcast")
		}
	}

	assert.Len(t, results, 3, "all connections should receive the message")
	for _, evt := range results {
		assert.Equal(t, "custom", evt.Type)
	}
}

func TestHandleSSE_setsContentHeaders(t *testing.T) {
	hub := NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	go hub.HandleSSE(rec, req)

	// Give it a moment to set headers.
	time.Sleep(50 * time.Millisecond)

	assert.Equal(t, "text/event-stream", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-cache", rec.Header().Get("Cache-Control"))
}

func TestHandleSSE_implementsFlusher(t *testing.T) {
	hub := NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	req := httptest.NewRequest(http.MethodGet, "/sse", nil).WithContext(ctx)
	rec := httptest.NewRecorder()

	flushTracker := &flushTrackingResponseWriter{ResponseRecorder: rec}

	go hub.HandleSSE(flushTracker, req)

	// Give it a moment.
	time.Sleep(50 * time.Millisecond)

	// Should not have flushed yet (tick is 15s).
	assert.False(t, flushTracker.flushed, "should not have flushed before receiving events")
}

func TestMarshalData_valid(t *testing.T) {
	data := marshalData(map[string]string{"a": "b"})
	assert.Equal(t, `{"a":"b"}`, string(data))
}

func TestMarshalData_invalid(t *testing.T) {
	// Unmarshalable type (function).
	result := marshalData(func() {})
	assert.Equal(t, json.RawMessage("{}"), result)
}

func TestHub_heartbeatStopsOnContextCancel(t *testing.T) {
	hub := NewHub()

	ctx, cancelCtx := context.WithCancel(context.Background())
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "/sse", nil)

	rec := httptest.NewRecorder()
	flushTracker := &flushTrackingResponseWriter{ResponseRecorder: rec}

	done := make(chan struct{})
	go func() {
		hub.HandleSSE(flushTracker, req)
		close(done)
	}()

	// Allow the goroutine to start. Its tick interval is 15s, so heartbeat
	// won't fire within a brief wait window.
	time.Sleep(50 * time.Millisecond)
	assert.False(t, flushTracker.flushed, "heartbeat should not have fired yet")

	// Cancel the context to stop the HandleSSE goroutine's event loop and
	// its heartbeat ticker.
	cancelCtx()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("HandleSSE did not exit after context cancel")
	}
}

func TestEvent_JSONMarshaling(t *testing.T) {
	evt := Event{
		Type:    "snapshot",
		Session: "sess-123",
		Data:    json.RawMessage(`{"status":"playing"}`),
	}
	b, err := json.Marshal(evt)
	assert.NoError(t, err)

	var decoded Event
	err = json.Unmarshal(b, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "snapshot", decoded.Type)
	assert.Equal(t, "sess-123", decoded.Session)
	assert.Equal(t, `{"status":"playing"}`, string(decoded.Data))
}

func TestEvent_JSONMarshaling_noData(t *testing.T) {
	evt := Event{Type: "ping", Session: ""}
	b, err := json.Marshal(evt)
	assert.NoError(t, err)

	var decoded Event
	err = json.Unmarshal(b, &decoded)
	assert.NoError(t, err)
	assert.Equal(t, "ping", decoded.Type)
}

// flushTrackingResponseWriter wraps httptest.ResponseRecorder and tracks Flush calls.
type flushTrackingResponseWriter struct {
	*httptest.ResponseRecorder
	flushed bool
}

func (f *flushTrackingResponseWriter) Flush() {
	f.flushed = true
	f.ResponseRecorder.Flush()
}
