package news

import (
	"testing"
	"time"
)

func TestInDateRange_WithinRange(t *testing.T) {
	article := Article{PublishedAt: time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if !InDateRange(article, from, to) {
		t.Error("expected article within date range to be kept")
	}
}

func TestInDateRange_BeforeRange(t *testing.T) {
	article := Article{PublishedAt: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if InDateRange(article, from, to) {
		t.Error("expected article before range to be filtered out")
	}
}

func TestInDateRange_AfterRange(t *testing.T) {
	article := Article{PublishedAt: time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if InDateRange(article, from, to) {
		t.Error("expected article after range to be filtered out")
	}
}

func TestInDateRange_ZeroDate(t *testing.T) {
	article := Article{}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if !InDateRange(article, from, to) {
		t.Error("expected article with zero date to be kept")
	}
}

func TestInDateRange_EqualFrom(t *testing.T) {
	article := Article{PublishedAt: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if !InDateRange(article, from, to) {
		t.Error("expected article with date equal to from to be kept")
	}
}

func TestInDateRange_EqualTo(t *testing.T) {
	article := Article{PublishedAt: time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)}
	from := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	if !InDateRange(article, from, to) {
		t.Error("expected article with date equal to to to be kept")
	}
}