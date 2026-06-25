package memory

import (
	"caching_proxy/internal/domain"
	"caching_proxy/internal/testutil"
	"reflect"
	"testing"
	"time"
)

func GetResponseSnapshot(identity string) domain.ResponseSnapshot {
	return domain.ResponseSnapshot{
		URL:     identity,
		Body:    []byte{},
		Headers: make(map[string][]string),
	}
}

func TestGet(t *testing.T) {
	expiredTTL, notExpiredTTL := int64(0), time.Now().Add(24*time.Hour).Unix()

	tests := []struct {
		name  string
		key   string
		ttls  map[string]int64
		cache map[string]domain.ResponseSnapshot
		want  *domain.ResponseSnapshot
	}{
		{
			name: "valid",
			key:  "key42",
			ttls: map[string]int64{
				"key1":  notExpiredTTL,
				"key2":  notExpiredTTL,
				"key3":  notExpiredTTL,
				"key42": notExpiredTTL,
			},
			cache: map[string]domain.ResponseSnapshot{
				"key1":  GetResponseSnapshot("key1"),
				"key42": GetResponseSnapshot("key42"),
				"key3":  GetResponseSnapshot("key3"),
			},
			want: testutil.Ptr(GetResponseSnapshot("key42")),
		},
		{
			name: "expired ttl",
			key:  "key3",
			ttls: map[string]int64{
				"key1": notExpiredTTL,
				"key2": notExpiredTTL,
				"key3": expiredTTL,
			},
			cache: map[string]domain.ResponseSnapshot{
				"key1":  GetResponseSnapshot("key1"),
				"key42": GetResponseSnapshot("key42"),
				"key3":  GetResponseSnapshot("key3"),
			},
			want: nil,
		},
		{
			name: "without ttl",
			key:  "key42",
			ttls: map[string]int64{
				"key1": notExpiredTTL,
				"key2": notExpiredTTL,
				"key3": expiredTTL,
			},
			cache: map[string]domain.ResponseSnapshot{
				"key1":  GetResponseSnapshot("key1"),
				"key42": GetResponseSnapshot("key42"),
				"key3":  GetResponseSnapshot("key3"),
			},
			want: nil,
		},
		{
			name: "not found",
			key:  "key43",
			ttls: map[string]int64{
				"key1": notExpiredTTL,
				"key2": notExpiredTTL,
				"key3": expiredTTL,
			},
			cache: map[string]domain.ResponseSnapshot{
				"key1":  GetResponseSnapshot("key1"),
				"key42": GetResponseSnapshot("key42"),
				"key3":  GetResponseSnapshot("key3"),
			},
			want: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Repository{
				cache: tt.cache,
				ttls:  tt.ttls,
			}
			got, err := r.Get(tt.key)

			if err != nil {
				t.Fatalf("want nil err, got: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("want: %+v, got: %+v", tt.want, got)
			}
		})
	}
}

func TestSet(t *testing.T) {
	ttlDelta := int64(100)
	ttl := ttlDelta * 100
	r := New(int(ttl))
	key := "key42"
	snap := GetResponseSnapshot(key)

	startTime := time.Now().Unix()
	r.Set(key, snap)

	gotTTL, ok := r.ttls[key]

	if !ok {
		t.Fatal("not saving ttl")
	}

	if ttlLeft, ttlRight := ttl-ttlDelta+startTime, ttl+ttlDelta+startTime; gotTTL < ttlLeft || gotTTL > ttlRight {
		t.Fatalf("want ttl: [%v, %v], got: %v", ttlLeft, ttlRight, gotTTL)
	}

	got, ok := r.cache[key]

	if !ok {
		t.Fatal("not saving cache")
	}

	if !reflect.DeepEqual(snap, got) {
		t.Fatalf("set: %+v, setted: %+v", snap, got)
	}
}
