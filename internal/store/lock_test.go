// Copyright (C) 2026 SAUNAK-RAMIYA-SEBASAN
// SPDX-License-Identifier: GPL-3.0-only
// Additional term under section 7(b): see the file NOTICE.

package store

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/SAUNAK-RAMIYA-SEBASAN/slyde/internal/options"
)

// savesEach is how often each copy saves a best and an option in the tests below.
const savesEach = 80

// hammer saves bests and one option again and again, as copy number who of slyde. Before each
// save it checks that its last ones are still in the files, because the next save would
// repair a loss.
func hammer(dir string, who int) error {
	s, err := Open(dir)
	if err != nil {
		return err
	}
	o, err := s.LoadOptions()
	if err != nil {
		return err
	}
	mode, option := []string{"time", "words"}[who], []string{"volume", "max_width"}[who]
	for i := range savesEach + 1 {
		if i > 0 {
			if err := checkSaved(dir, Key(mode, 10+i-1, false, false), option, o.Get(option)); err != nil {
				return fmt.Errorf("copy %d after save %d: %w", who, i, err)
			}
		}
		if i == savesEach {
			break
		}
		if _, _, err := s.Submit(Key(mode, 10+i, false, false), Best{WPM: 50, At: noon}); err != nil {
			return err
		}
		if err := o.Set(option, strconv.Itoa(40+i%50)); err != nil {
			return err
		}
		if err := s.SaveOptions(o); err != nil {
			return err
		}
	}
	return nil
}

func checkSaved(dir, key, option, value string) error {
	defer (&Store{dir: dir}).lock()()
	b, err := readPatiently(filepath.Join(dir, bestsName))
	if err != nil {
		return err
	}
	bests, _, err := parseBests(b)
	if err != nil {
		return err
	}
	if _, ok := bests[key]; !ok {
		return errors.New("lost the best " + key)
	}
	o, _, err := readSettings(filepath.Join(dir, settingsName))
	if err != nil {
		return err
	}
	if got := o.Get(option); got != value {
		return fmt.Errorf("lost the option %s: %s, want %s", option, got, value)
	}
	return nil
}

func wantAllBests(t *testing.T, dir string) {
	t.Helper()
	if got := len(open(t, dir).Bests()); got != 2*savesEach {
		t.Errorf("%d bests in the end, want %d", got, 2*savesEach)
	}
	if left := listDir(dir); len(left) != 2 {
		t.Errorf("left behind: %v", left)
	}
}

func TestTwoStoresSavingAtOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var wg sync.WaitGroup
	for who := range 2 {
		wg.Go(func() {
			if err := hammer(dir, who); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	wantAllBests(t, dir)
}

// TestOtherProcess is not a test. The tests below start this program again to run it.
func TestOtherProcess(t *testing.T) {
	dir := os.Getenv("SLYDE_TEST_DIR")
	switch job := os.Getenv("SLYDE_TEST_JOB"); job {
	case "":
		t.Skip("only for the other tests")
	case "hold":
		if lockFile(filepath.Join(dir, lockName)) == nil {
			t.Fatal("no lock")
		}
		fmt.Println("holding")
		time.Sleep(time.Minute) // killed long before
	default:
		who, _ := strconv.Atoi(job)
		if err := hammer(dir, who); err != nil {
			t.Fatal(err)
		}
	}
}

func otherProcess(t *testing.T, dir, job string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestOtherProcess$")
	cmd.Env = append(os.Environ(), "SLYDE_TEST_JOB="+job, "SLYDE_TEST_DIR="+dir)
	return cmd
}

func TestTwoProcessesSavingAtOnce(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	var wg sync.WaitGroup
	for who := range 2 {
		cmd := otherProcess(t, dir, strconv.Itoa(who))
		wg.Go(func() {
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("%v: %s", err, out)
			}
		})
	}
	wg.Wait()
	wantAllBests(t, dir)
}

// Another copy hangs while it has the lock, and is then killed.
func TestHangingAndKilledProcess(t *testing.T) {
	dir := t.TempDir()
	cmd := otherProcess(t, dir, "hold")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	kill := sync.OnceFunc(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	defer kill()
	if line, _ := bufio.NewReader(out).ReadString('\n'); !strings.Contains(line, "holding") {
		t.Fatalf("the other process said %q", line)
	}

	s := &Store{dir: dir, bests: map[string]Best{}, known: options.Default()} // Open would wait too
	begin := time.Now()
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
		t.Error(err)
	}
	took := time.Since(begin)
	if took < lockWait || took > lockWait+5*time.Second {
		t.Errorf("waited %v", took)
	}
	o := options.Default()
	o.Volume = 9
	if err := s.SaveOptions(o); err != nil {
		t.Error(err)
	}

	kill()
	f := lockFile(filepath.Join(dir, lockName))
	if f == nil {
		t.Fatal("the lock is stuck after the kill")
	}
	_ = f.Close()
	next := open(t, dir)
	if got, err := next.LoadOptions(); err != nil || got.Volume != 9 {
		t.Errorf("the option was not saved: %v", err)
	}
	if b, _ := next.Best("time-30"); b.WPM != 50 {
		t.Error("the best was not saved")
	}
}

func TestLockFile(t *testing.T) {
	dir := t.TempDir()
	s := open(t, dir)
	for range 3 {
		if err := s.SaveOptions(options.Default()); err != nil {
			t.Fatal(err)
		}
	}
	if info, err := os.Stat(filepath.Join(dir, lockName)); err != nil || info.Size() != 0 {
		t.Errorf("the lock file must stay and be empty: %v, %v", info, err)
	}
}

// A folder with the name of the lock file is like a disk without locks: it never works.
func TestSavingWithoutALock(t *testing.T) {
	dir := t.TempDir()
	mkdir(t, filepath.Join(dir, lockName))
	begin := time.Now()
	s := open(t, dir)
	if err := s.SaveOptions(options.Default()); err != nil {
		t.Error(err)
	}
	if _, _, err := s.Submit("time-30", Best{WPM: 50, At: noon}); err != nil {
		t.Error(err)
	}
	if took := time.Since(begin); took > lockWait {
		t.Errorf("waited %v for a lock that can't exist", took)
	}
	if !exists(dir, settingsName) || !exists(dir, bestsName) {
		t.Error("not saved")
	}
}

func TestNoLockInMemory(t *testing.T) {
	t.Chdir(t.TempDir())
	s, _ := Open("")
	_ = s.SaveOptions(options.Default())
	_, _, _ = s.Submit("time-30", Best{WPM: 50, At: noon})
	if exists(".", lockName) {
		t.Error("made a lock file")
	}
}

// A copy that saves without a break must let another one in before that one gives up.
func TestWaitingCopyGetsItsTurn(t *testing.T) {
	dir := t.TempDir()
	busy := open(t, dir)
	stop, stopped := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(stopped)
		for {
			select {
			case <-stop:
				return
			default:
				unlock := busy.lock()
				time.Sleep(20 * time.Millisecond) // about one save
				unlock()
			}
		}
	}()
	for i := range 10 {
		f := lockFile(filepath.Join(dir, lockName))
		if f == nil {
			t.Errorf("try %d: no lock", i)
			continue
		}
		_ = f.Close()
		time.Sleep(5 * time.Millisecond) // let the busy one have it again
	}
	close(stop)
	<-stopped
}

// Another copy has the lock and writes at the last moment. Whoever does not wait for the
// lock misses that, so this fails every time a lock is missing, not only by luck.
func TestEveryStepWaitsForTheLock(t *testing.T) {
	const damaged = `{"version":1,`
	for name, c := range map[string]struct {
		file, before, after string
		do                  func(s *Store) error // nil means Open
	}{
		"SaveOptions": {settingsName, `{"version":1}`, `{"version":1,"time":77}`, func(s *Store) error {
			o := options.Default()
			o.Volume = 9
			return s.SaveOptions(o)
		}},
		"Submit": {bestsName, `{"version":1}`, `{"version":1,"bests":{"time-77":{"wpm":77}}}`, func(s *Store) error {
			_, _, err := s.Submit("time-9", Best{WPM: 9, At: noon})
			return err
		}},
		// These two must not rename a file that has just been repaired.
		"LoadOptions": {settingsName, damaged, `{"version":1,"time":77,"volume":9}`, func(s *Store) error {
			_, err := s.LoadOptions()
			return err
		}},
		"Open": {bestsName, damaged, `{"version":1,"bests":{"time-77":{"wpm":77},"time-9":{"wpm":9}}}`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write(t, dir, lockName, "")
			var s *Store
			if c.do != nil {
				s = open(t, dir)
			}
			write(t, dir, c.file, c.before)
			f := lockFile(filepath.Join(dir, lockName))
			if f == nil {
				t.Fatal("no lock")
			}
			done := make(chan error, 1)
			go func() {
				if c.do == nil {
					s, err := Open(dir)
					done <- errors.Join(err, s.bestsErr)
					return
				}
				done <- c.do(s)
			}()
			time.Sleep(lockWait / 4)
			write(t, dir, c.file, c.after)
			_ = f.Close()
			if err := <-done; err != nil {
				t.Error(err)
			}
			b, _ := os.ReadFile(filepath.Join(dir, c.file))
			if text := string(b); !strings.Contains(text, "77") || !strings.Contains(text, "9") || exists(dir, c.file+".bad") {
				t.Errorf("something was lost: %s", text)
			}
		})
	}
}
