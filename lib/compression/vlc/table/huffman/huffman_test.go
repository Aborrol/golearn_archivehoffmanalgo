package huffman

import "testing"

func Test_findMins(t *testing.T) {
	tests := []struct {
		name     string
		nodes    []*node
		wantIdx  int // ожидаемый индекс первого минимума
		want2Idx int // ожидаемый индекс второго минимума
		wantErr  bool
	}{
		{
			name:     "empty slice should return error",
			nodes:    []*node{},
			wantIdx:  0,
			want2Idx: 0,
			wantErr:  true,
		},
		{
			name: "single node should return error",
			nodes: []*node{
				{char: 'a', frequency: 5},
			},
			wantIdx:  0,
			want2Idx: 0,
			wantErr:  true,
		},
		{
			name: "two nodes should return both",
			nodes: []*node{
				{char: 'a', frequency: 5},
				{char: 'b', frequency: 3},
			},
			wantIdx:  1, // 'b' с частотой 3 - минимальный
			want2Idx: 0, // 'a' с частотой 5 - второй минимальный
			wantErr:  false,
		},
		{
			name: "multiple nodes - minimums not at start",
			nodes: []*node{
				{char: 'a', frequency: 10},
				{char: 'b', frequency: 5},
				{char: 'c', frequency: 2},
				{char: 'd', frequency: 8},
				{char: 'e', frequency: 1},
			},
			wantIdx:  4, // 'e' с частотой 1 - минимальный
			want2Idx: 2, // 'c' с частотой 2 - второй минимальный
			wantErr:  false,
		},
		{
			name: "nodes with equal frequencies",
			nodes: []*node{
				{char: 'a', frequency: 5},
				{char: 'b', frequency: 5},
				{char: 'c', frequency: 10},
			},
			wantIdx:  0, // 'a' с частотой 5 - минимальный (первый встреченный)
			want2Idx: 1, // 'b' с частотой 5 - второй минимальный
			wantErr:  false,
		},
		{
			name: "all nodes have same frequency",
			nodes: []*node{
				{char: 'a', frequency: 3},
				{char: 'b', frequency: 3},
				{char: 'c', frequency: 3},
			},
			wantIdx:  0, // 'a' - первый минимальный
			want2Idx: 1, // 'b' - второй минимальный
			wantErr:  false,
		},
		{
			name: "minimums are last in slice",
			nodes: []*node{
				{char: 'a', frequency: 10},
				{char: 'b', frequency: 8},
				{char: 'c', frequency: 2},
				{char: 'd', frequency: 1},
			},
			wantIdx:  3, // 'd' с частотой 1 - минимальный
			want2Idx: 2, // 'c' с частотой 2 - второй минимальный
			wantErr:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIdx, got2Idx, gotErr := findMins(tt.nodes)
			if gotErr != nil {
				if !tt.wantErr {
					t.Errorf("findMins() failed: %v", gotErr)
				}
				return
			}
			if tt.wantErr {
				t.Fatal("findMins() succeeded unexpectedly")
			}
			// Проверяем индексы
			if gotIdx != tt.wantIdx {
				t.Errorf("findMins() min1 index = %d, want %d (node: freq=%d, char=%c)",
					gotIdx, tt.wantIdx, tt.nodes[gotIdx].frequency, tt.nodes[gotIdx].char)
			}
			if got2Idx != tt.want2Idx {
				t.Errorf("findMins() min2 index = %d, want %d (node: freq=%d, char=%c)",
					got2Idx, tt.want2Idx, tt.nodes[got2Idx].frequency, tt.nodes[got2Idx].char)
			}
			// Дополнительная проверка: узлы по индексам должны быть правильными
			if tt.nodes[gotIdx].frequency > tt.nodes[got2Idx].frequency {
				t.Errorf("findMins() min1 frequency (%d) should be <= min2 frequency (%d)",
					tt.nodes[gotIdx].frequency, tt.nodes[got2Idx].frequency)
			}
		})
	}
}
