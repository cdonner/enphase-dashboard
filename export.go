package main

import (
	"encoding/csv"
	"io"
	"strconv"
	"time"
)

// dayPoints returns a day's stored chart points (1-minute gateway readings, 15-minute
// cloud points where the dashboard wasn't running), or false when none are stored.
func (s *Server) dayPoints(date string) ([]Point, bool) {
	s.mu.Lock()
	if date == dayKey(time.Now()) {
		s.rollDay(date)
		pts := append([]Point(nil), s.today.Points...)
		s.mu.Unlock()
		return pts, len(pts) > 0
	}
	s.mu.Unlock()
	var pts []Point
	ok := s.readJSON("history/"+date+".json", &pts)
	return pts, ok && len(pts) > 0
}

// writePointsCSV writes points as "time,production_w,consumption_w,net_w" rows,
// time in the server's local time zone; a missing reading is an empty cell.
func writePointsCSV(w io.Writer, pts []Point) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"time", "production_w", "consumption_w", "net_w"})
	for _, p := range pts {
		if p[0] == nil {
			continue
		}
		row := []string{time.UnixMilli(int64(*p[0])).Local().Format("2006-01-02 15:04:05")}
		for _, v := range p[1:] {
			cell := ""
			if v != nil {
				cell = strconv.FormatFloat(*v, 'f', -1, 64)
			}
			row = append(row, cell)
		}
		cw.Write(row)
	}
	cw.Flush()
	return cw.Error()
}
