package mapping

import "testing"

func TestSoundTable(t *testing.T) {
	table := NewSoundTable("0 hit\n3 step\r\n")
	if err := table.Err(); err != nil || table.Len() != 4 {
		t.Fatalf("length %d, error %v", table.Len(), err)
	}
	if id, ok := table.ID("step"); !ok || id != 3 {
		t.Errorf("step is %d (%v), want 3", id, ok)
	}
	if name, ok := table.Name(3); !ok || name != "step" {
		t.Errorf("3 is %q (%v), want step", name, ok)
	}
	for _, id := range []uint32{1, 4, 1 << 31} {
		if name, ok := table.Name(id); ok {
			t.Errorf("%d is %q, want no sound", id, name)
		}
	}
}

func TestSoundTableRefusesWrongText(t *testing.T) {
	for _, text := range []string{"hit\n", "0\n", "0 \n", "1 hit\n0 step\n", "1 hit\n1 step\n", "0 hit\n1 hit\n", "0 hit\n\n1 step\n", "-1 hit\n", "4294967295 hit\n"} {
		table := NewSoundTable(text)
		if _, ok := table.Name(0); ok || table.Err() == nil {
			t.Errorf("%q is accepted", text)
		}
	}
}
