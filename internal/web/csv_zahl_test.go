package web

import (
	"strings"
	"testing"
)

func TestParseCSVZahl(t *testing.T) {
	cases := []struct {
		raw     string
		want    float64
		wantErr bool
	}{
		{"12,50", 12.5, false},
		{"12.50", 12.5, false},
		{"2345,43", 2345.43, false},
		{"2345.43", 2345.43, false},
		{"-1,5", -1.5, false},
		{"+1,5", 1.5, false},
		{"0,125", 0.125, false},
		{"0", 0, false},
		{" 116,23 ", 116.23, false},
		{"1.234,50", 0, true},
		{"1,234.50", 0, true},
		{"1.2.3", 0, true},
		{"1,2,3", 0, true},
		{"1e3", 0, true},
		{"NaN", 0, true},
		{"Inf", 0, true},
		{"-Inf", 0, true},
		{"1 000", 0, true},
		{"- 1", 0, true},
		{"--1", 0, true},
		{"1_000", 0, true},
		{"0x10", 0, true},
		{",", 0, true},
		{"-", 0, true},
		{"", 0, true},
		{"abc", 0, true},
	}
	for _, c := range cases {
		got, err := parseCSVZahl(c.raw)
		if c.wantErr {
			if err == nil {
				t.Errorf("parseCSVZahl(%q): want error, got %v", c.raw, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("parseCSVZahl(%q): unexpected error: %v", c.raw, err)
		}
		if got != c.want {
			t.Errorf("parseCSVZahl(%q) = %v, want %v", c.raw, got, c.want)
		}
	}
}

func TestFormatCSVZahl(t *testing.T) {
	cases := []struct {
		x    float64
		want string
	}{
		{2345.43, "2345,43"},
		{1234567, "1234567"},
		{-1234.5, "-1234,5"},
		{0.7, "0,7"},
		{123.4567, "123,4567"}, // main water meter
		{1234.56789, "1234,56789"},
		{26520.69999999999, "26520,7"}, // float residue is no decimal
		{25.333333333333332, "25,333333"},
		{0, "0"},
	}
	for _, c := range cases {
		got := formatCSVZahl(c.x)
		if got != c.want {
			t.Errorf("formatCSVZahl(%v) = %q, want %q", c.x, got, c.want)
		}
		if strings.Contains(got, ".") {
			t.Errorf("formatCSVZahl(%v) = %q contains a dot", c.x, got)
		}
	}
}
