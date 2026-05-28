package loader

import "testing"

func TestDefinitionFallsBackToBraille(t *testing.T) {
	fallback := Definition("missing")
	braille := Definition(Braille)
	if len(fallback.Frames) != len(braille.Frames) || fallback.Interval != braille.Interval {
		t.Fatalf("fallback = %+v, want braille %+v", fallback, braille)
	}
}

func TestNamedDefinitionsHaveFramesAndIntervals(t *testing.T) {
	for _, name := range Names() {
		def := Definition(name)
		if len(def.Frames) == 0 {
			t.Fatalf("%s has no frames", name)
		}

		if def.Interval <= 0 {
			t.Fatalf("%s has invalid interval %s", name, def.Interval)
		}
	}
}
