package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// readerLinks (#193): off by default, on or off from the file and from -o,
// kept for the run when the reader's key l changes it, and saved only from
// the settings screen.
func TestReaderLinksSetting(t *testing.T) {
	setting := func(c *Config) Setting {
		for _, s := range c.Settings() {
			if s.Name == "readerLinks" {
				return s
			}
		}
		t.Fatal("readerLinks is not in the settings list")
		return Setting{}
	}

	dir := t.TempDir()
	conf, err := InitConfigIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	if conf.Links || setting(conf).Value != "off" || setting(conf).Default != "off" || setting(conf).Kind != KindOnOff {
		t.Errorf("default: Links %v, setting %+v", conf.Links, setting(conf))
	}
	if !strings.Contains(setting(conf).Help, "[text](address)") {
		t.Errorf("help %q does not say how a link is shown", setting(conf).Help)
	}

	for value, want := range map[string]bool{"1": true, "on": true, "true": true, "0": false, "off": false, "false": false} {
		if err := conf.SetOption("readerLinks=" + value); err != nil || conf.Links != want {
			t.Errorf("-o readerLinks=%s: Links %v, error %v", value, conf.Links, err)
		}
	}
	if err := conf.SetOption("readerLinks=maybe"); err == nil {
		t.Error("-o readerLinks=maybe is taken")
	}

	// kept for the run, as the key l keeps it: nothing written
	run, err := conf.WithChanges([]Change{{Name: "readerLinks", Value: "on"}}, false)
	if err != nil || !run.Links || setting(run).Source != SourceThisRun {
		t.Fatalf("kept for the run: %+v, %v", setting(run), err)
	}
	if _, err := os.Stat(filepath.Join(dir, "termreader.conf")); err == nil {
		t.Error("a change kept for the run wrote the settings file")
	}

	// saved from the settings screen, and read back
	path, _, err := conf.SaveSettings([]Change{{Name: "readerLinks", Value: "on"}})
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), "\nreaderLinks = 1\n") {
		t.Fatalf("saved file lacks readerLinks = 1 (%v):\n%s", err, data)
	}
	again, err := InitConfigIn(dir)
	if err != nil || !again.Links || setting(again).Source != SourceFile {
		t.Errorf("read back: Links %v, setting %+v, error %v", again.Links, setting(again), err)
	}

	if err := os.WriteFile(path, []byte("readerLinks = maybe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	bad, err := InitConfigIn(dir)
	if err != nil || bad.Links || len(bad.Problems()) != 1 {
		t.Errorf("a bad value: Links %v, problems %v, error %v", bad.Links, bad.Problems(), err)
	}
}
