package main

import (
	"strings"
	"testing"
	"time"
)

func TestWritePointsCSV(t *testing.T) {
	at := float64(time.Date(2026, 12, 17, 6, 30, 0, 0, time.Local).UnixMilli())
	var b strings.Builder
	err := writePointsCSV(&b, []Point{
		{ptr(at), ptr(0.0), ptr(760.0), ptr(760.0)},
		{ptr(at + 60000), ptr(12.0), nil, ptr(-3.5)},
		{nil, ptr(1.0), ptr(1.0), ptr(1.0)}, // no time: skipped
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "time,production_w,consumption_w,net_w\n" +
		"2026-12-17 06:30:00,0,760,760\n" +
		"2026-12-17 06:31:00,12,,-3.5\n"
	if b.String() != want {
		t.Errorf("got\n%s\nwant\n%s", b.String(), want)
	}
}
