package mapping

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// SoundTable has the level sounds of a version that sends them as numbers. It is read from the
// version's sound_events.txt when it is first used. All methods may be called from any goroutine.
type SoundTable struct {
	// text is the content of the file.
	text string
	// once guards the reading of text into the fields below.
	once sync.Once
	// names has the sound of each number, empty for a number without one.
	names []string
	// ids has the number of each sound.
	ids map[string]uint32
	// err says why text could not be read. The table then has no sounds.
	err error
}

// NewSoundTable returns the table that text describes: one line per sound with its number, a space
// and its name, in the order of the numbers.
func NewSoundTable(text string) *SoundTable {
	return &SoundTable{text: text}
}

// ID returns the number of the sound called name, and false if the version does not have it.
func (t *SoundTable) ID(name string) (uint32, bool) {
	t.once.Do(t.load)
	id, ok := t.ids[name]
	return id, ok
}

// Name returns the sound with the number id, and false if the version has none.
func (t *SoundTable) Name(id uint32) (string, bool) {
	t.once.Do(t.load)
	if uint64(id) >= uint64(len(t.names)) || t.names[id] == "" {
		return "", false
	}
	return t.names[id], true
}

// Len returns one more than the greatest number of a sound.
func (t *SoundTable) Len() int {
	t.once.Do(t.load)
	return len(t.names)
}

// Err returns why the table could not be read, or nil.
func (t *SoundTable) Err() error {
	t.once.Do(t.load)
	return t.err
}

// load reads the text of the table and leaves the table empty if a line of it is wrong.
func (t *SoundTable) load() {
	lines := strings.Count(t.text, "\n")
	t.names, t.ids = make([]string, 0, lines), make(map[string]uint32, lines)
	for line := range strings.Lines(t.text) {
		if err := t.add(strings.TrimRight(line, "\r\n")); err != nil {
			t.names, t.ids, t.err = nil, nil, err
			return
		}
	}
}

// add adds the sound of one line. Its number must be greater than those before it, but close enough
// to them that a wrong one cannot ask for much memory, and its name must be new.
func (t *SoundTable) add(line string) error {
	number, name, _ := strings.Cut(line, " ")
	id, err := strconv.ParseUint(number, 10, 16)
	if err != nil {
		return fmt.Errorf("sound table: number of %q: %w", line, err)
	}
	if name == "" || int(id) < len(t.names) {
		return fmt.Errorf("sound table: %q has no name or is out of order", line)
	}
	if _, twice := t.ids[name]; twice {
		return fmt.Errorf("sound table: %q is there twice", name)
	}
	for len(t.names) < int(id) {
		t.names = append(t.names, "")
	}
	t.names, t.ids[name] = append(t.names, name), uint32(id)
	return nil
}
