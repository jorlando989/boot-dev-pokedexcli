package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://pokeapi.co/api/v2/location-area",
			val: []byte(`canalave-city-area\n
						eterna-city-area\n
						pastoria-city-area\n
						sunyshore-city-area\n
						sinnoh-pokemon-league-area\n
						oreburgh-mine-1f\n
						oreburgh-mine-b1f\n
						valley-windworks-area\n
						eterna-forest-area\n
						fuego-ironworks-area\n
						mt-coronet-1f-route-207\n
						mt-coronet-2f\n
						mt-coronet-3f\n
						mt-coronet-exterior-snowfall\n
						mt-coronet-exterior-blizzard\n
						mt-coronet-4f\n
						mt-coronet-4f-small-room\n
						mt-coronet-5f\n
						mt-coronet-6f\n
						mt-coronet-1f-from-exterior`),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Test case %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			val, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("expected to find key")
				return
			}
			if string(val) != string(c.val) {
				t.Errorf("expected to find value")
				return
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const baseTime = 5 * time.Millisecond
	const waitTime = baseTime + 5*time.Millisecond
	cache := NewCache(baseTime)
	cache.Add("https://pokeapi.co/api/v2/location-area", []byte(`canalave-city-area\n
						eterna-city-area\n
						pastoria-city-area\n
						sunyshore-city-area\n
						sinnoh-pokemon-league-area\n
						oreburgh-mine-1f\n
						oreburgh-mine-b1f\n
						valley-windworks-area\n
						eterna-forest-area\n
						fuego-ironworks-area\n
						mt-coronet-1f-route-207\n
						mt-coronet-2f\n
						mt-coronet-3f\n
						mt-coronet-exterior-snowfall\n
						mt-coronet-exterior-blizzard\n
						mt-coronet-4f\n
						mt-coronet-4f-small-room\n
						mt-coronet-5f\n
						mt-coronet-6f\n
						mt-coronet-1f-from-exterior`))

	_, ok := cache.Get("https://pokeapi.co/api/v2/location-area")
	if !ok {
		t.Errorf("expected to find key")
		return
	}

	time.Sleep(waitTime)

	_, ok = cache.Get("https://pokeapi.co/api/v2/location-area")
	if ok {
		t.Errorf("expected to not find key")
		return
	}
}
