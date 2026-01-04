package shannonfanno

import (
	"reflect"
	"testing"

	"github.com/k0kubun/pp/v3"
)

func Test_bestDevidePosition(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		codes []code
		want  int
	}{
		// TODO: Add test cases.
		{
			name:  "test single code",
			codes: []code{{Char: 'a', Quantity: 10}},
			want:  0,
		},
		{
			name: "test 1",
			codes: []code{
				{Char: 'a', Quantity: 10},
				{Char: 'b', Quantity: 20},
				{Char: 'c', Quantity: 30},
				{Char: 'd', Quantity: 40}, // 100
				// best pos
				{Char: 'e', Quantity: 50},
				{Char: 'f', Quantity: 60}, // 110
			},
			want: 4,
		},
		{
			name: "test 1",
			codes: []code{
				{Char: 'a', Quantity: 10},
				{Char: 'b', Quantity: 20},
				{Char: 'c', Quantity: 30},
				{Char: 'd', Quantity: 40},
				{Char: 'e', Quantity: 50},
				{Char: 'f', Quantity: 60},
				{Char: 'g', Quantity: 70},
				{Char: 'h', Quantity: 80},
				{Char: 'i', Quantity: 90},
				{Char: 'j', Quantity: 100},
			},
			want: 7,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := bestDevidePosition(tt.codes)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("bestDevidePosition() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_assignCodes(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		codes []code
		want  []code
	}{
		// TODO: Add test cases.
		{
			name: "test 1",
			codes: []code{
				{Quantity: 2},
				{Quantity: 2},
			},
			want: []code{
				{Quantity: 2, Bits: 0, Size: 1},
				{Quantity: 2, Bits: 1, Size: 1},
			},
		},
		{
			name: "test 2",
			codes: []code{
				{Quantity: 2}, // 0
				{Quantity: 1}, // 10
				{Quantity: 1}, // 11
			},
			want: []code{
				{Quantity: 2, Bits: 0, Size: 1},
				{Quantity: 1, Bits: 2, Size: 2},
				{Quantity: 1, Bits: 3, Size: 2},
			},
		},
		{
			name: "test 2",
			codes: []code{
				{Quantity: 1}, // 0
				{Quantity: 1}, // 10
				{Quantity: 1}, // 11
			},
			want: []code{
				{Quantity: 1, Bits: 0, Size: 1},
				{Quantity: 1, Bits: 2, Size: 2},
				{Quantity: 1, Bits: 3, Size: 2},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assignCodes(tt.codes)
			if !reflect.DeepEqual(tt.codes, tt.want) {
				t.Errorf("assignCodes() = %v, want %v", pp.Sprint(tt.codes), pp.Sprint(tt.want))
			}
		})
	}
}

func Test_build(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		stat string
		want encodingTable
	}{
		// TODO: Add test cases.
		{
			name: "test 1",
			stat: "abacaba",
			want: encodingTable{
				'a': {Char: 'a', Quantity: 4, Bits: 0, Size: 1},
				'b': {Char: 'b', Quantity: 2, Bits: 2, Size: 2},
				'c': {Char: 'c', Quantity: 1, Bits: 3, Size: 2},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := build(newCharStat(tt.stat))
			// TODO: update the condition below to compare got with tt.want.
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("build() = %v, want %v", pp.Sprint(got), pp.Sprint(tt.want))
			}
		})
	}
}
