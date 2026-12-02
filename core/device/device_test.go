package device

import (
	"errors"
	"testing"
)

func TestErrorSourceReportOnce(t *testing.T) {
	var s ErrorSource

	var calls []error
	s.SetErrorHandler(func(err error) { calls = append(calls, err) })

	s.Report(nil)
	if len(calls) != 0 {
		t.Fatalf("Report(nil) called the handler %d times, want 0", len(calls))
	}

	s.Report(errors.New("first"))
	s.Report(errors.New("second"))
	if len(calls) != 1 {
		t.Fatalf("handler called %d times, want 1", len(calls))
	}
	if calls[0].Error() != "first" {
		t.Errorf("handler error = %q, want the first report", calls[0])
	}
}

func TestErrorSourceMarkClosed(t *testing.T) {
	var s ErrorSource

	var got error
	s.SetErrorHandler(func(err error) { got = err })

	s.MarkClosed()
	s.Report(errors.New("ignored after close"))
	if got != nil {
		t.Fatalf("Report() after MarkClosed = %v, want no report", got)
	}
}

func TestErrorSourceWithoutHandler(t *testing.T) {
	var s ErrorSource

	// Must fall back to logging instead of panicking.
	s.Report(errors.New("logged, not delivered"))
}
