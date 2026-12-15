package store

import (
	"reflect"
	"testing"
)

// paginationStores returns the in-process store implementations that share
// the List/Read pagination semantics: filter by prefix/suffix first, then
// skip Offset keys (in key order) and return at most Limit of them.
func paginationStores(t *testing.T) map[string]Store {
	t.Helper()
	return map[string]Store{
		"memory": NewMemoryStore(),
		"file":   newTestFileStore(t),
	}
}

func writeKeys(t *testing.T, s Store, keys ...string) {
	t.Helper()
	for _, k := range keys {
		if err := s.Write(&Record{Key: k, Value: []byte(k)}); err != nil {
			t.Fatalf("write %q: %v", k, err)
		}
	}
}

func TestListPagination(t *testing.T) {
	tests := []struct {
		name string
		opts []ListOption
		want []string
	}{
		{"limit", []ListOption{ListLimit(2)}, []string{"a0", "a1"}},
		{"limit and offset", []ListOption{ListLimit(2), ListOffset(2)}, []string{"a2", "a3"}},
		{"offset past limit", []ListOption{ListLimit(1), ListOffset(3)}, []string{"a3"}},
		{"offset only", []ListOption{ListOffset(4)}, []string{"b0", "b1", "b2"}},
		{"offset past end", []ListOption{ListOffset(10)}, []string{}},
		{"prefix and limit", []ListOption{ListPrefix("b"), ListLimit(2)}, []string{"b0", "b1"}},
		{"prefix, limit and offset", []ListOption{ListPrefix("b"), ListLimit(2), ListOffset(1)}, []string{"b1", "b2"}},
		{"suffix and limit", []ListOption{ListSuffix("1"), ListLimit(1), ListOffset(1)}, []string{"b1"}},
	}

	for name, s := range paginationStores(t) {
		writeKeys(t, s, "a0", "a1", "a2", "a3", "b0", "b1", "b2")
		for _, tt := range tests {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
				var got []string
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Fatalf("List panicked: %v", r)
						}
					}()
					var err error
					got, err = s.List(tt.opts...)
					if err != nil {
						t.Fatalf("List: %v", err)
					}
				}()
				if got == nil {
					got = []string{}
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("List() = %v, want %v", got, tt.want)
				}
			})
		}
	}
}

func TestReadPrefixPagination(t *testing.T) {
	tests := []struct {
		name string
		opts []ReadOption
		want []string
	}{
		{"limit", []ReadOption{ReadLimit(2)}, []string{"b0", "b1"}},
		{"limit and offset", []ReadOption{ReadLimit(2), ReadOffset(2)}, []string{"b2", "b3"}},
		{"offset only", []ReadOption{ReadOffset(3)}, []string{"b3"}},
		{"offset past end", []ReadOption{ReadOffset(10)}, []string{}},
	}

	for name, s := range paginationStores(t) {
		writeKeys(t, s, "a0", "a1", "a2", "a3", "b0", "b1", "b2", "b3")
		for _, tt := range tests {
			t.Run(name+"/"+tt.name, func(t *testing.T) {
				var recs []*Record
				func() {
					defer func() {
						if r := recover(); r != nil {
							t.Fatalf("Read panicked: %v", r)
						}
					}()
					var err error
					recs, err = s.Read("b", append([]ReadOption{ReadPrefix()}, tt.opts...)...)
					if err != nil {
						t.Fatalf("Read: %v", err)
					}
				}()
				got := []string{}
				for _, r := range recs {
					got = append(got, r.Key)
				}
				if !reflect.DeepEqual(got, tt.want) {
					t.Errorf("Read() keys = %v, want %v", got, tt.want)
				}
			})
		}
	}
}
