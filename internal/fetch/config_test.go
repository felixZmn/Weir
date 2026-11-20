package fetch

import (
	"testing"
	"time"
)

func TestDefaults(t *testing.T) {
	d := Defaults()
	if d.Floor != 15*time.Minute || d.Ceiling != 24*time.Hour || d.DefaultInterval != 15*time.Minute {
		t.Fatalf("limits %+v", d)
	}
	if d.PerHostInterval != 10*time.Second || d.MaxConcurrent != 8 {
		t.Fatalf("pace %+v", d)
	}
	if _, err := Normalize(d); err != nil {
		t.Fatal(err)
	}
}

func TestNormalizeRejectsTheWholeSet(t *testing.T) {
	cases := []func(*Config){
		func(c *Config) { c.Floor = 30 * time.Second },
		func(c *Config) { c.Ceiling = 8 * 24 * time.Hour },
		func(c *Config) { c.Ceiling = c.Floor },
		func(c *Config) { c.DefaultInterval = time.Minute },
		func(c *Config) { c.DefaultInterval = 8 * 24 * time.Hour },
		func(c *Config) { c.PerHostInterval = 500 * time.Millisecond },
		func(c *Config) { c.PerHostInterval = 2 * time.Hour },
		func(c *Config) { c.MaxConcurrent = 0 },
		func(c *Config) { c.MaxConcurrent = 65 },
	}
	want := Defaults()
	for i, fn := range cases {
		c := Defaults()
		c.FetchTimeout = time.Second
		c.MaxConcurrent = 3
		fn(&c)
		got, err := Normalize(c)
		if err == nil {
			t.Fatalf("case %d accepted", i)
		}
		if got.Floor != want.Floor || got.Ceiling != want.Ceiling || got.DefaultInterval != want.DefaultInterval ||
			got.PerHostInterval != want.PerHostInterval || got.MaxConcurrent != want.MaxConcurrent ||
			got.FetchTimeout != want.FetchTimeout {
			t.Fatalf("case %d mixed a bad value into %+v", i, got)
		}
	}
}
