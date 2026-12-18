package benchmark_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/ronz204/beacon/testing/benchmark"
	"github.com/ronz204/beacon/testing/utilities"
)

func pilotSetting(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}

	return fallback
}

func pilotSession(
	t *testing.T,
	stream io.ReadCloser,
	file string,
) benchmark.Session {
	t.Helper()
	defer stream.Close()

	raw, err := io.ReadAll(stream)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	session, err := benchmark.ParseTranscript(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}

	return session
}

type pilotRecord struct {
	Condition string
	Task      string
	Rep       int
	Session   benchmark.Session
}

func savePatch(t *testing.T, directory, file string) {
	t.Helper()

	intent := exec.Command("git", "add", "-N", ".")
	intent.Dir = directory
	if err := intent.Run(); err != nil {
		t.Error(err)
	}

	diff := exec.Command("git", "diff")
	diff.Dir = directory
	patch, err := diff.Output()
	if err != nil {
		t.Error(err)
	}
	if err := os.WriteFile(file, patch, 0o644); err != nil {
		t.Error(err)
	}
}

func saveRecord(t *testing.T, file string, record pilotRecord) {
	t.Helper()

	line, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}

	flags := os.O_APPEND | os.O_CREATE | os.O_WRONLY
	target, err := os.OpenFile(file, flags, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := target.Close(); err != nil {
			t.Error(err)
		}
	}()

	if _, err := target.Write(append(line, '\n')); err != nil {
		t.Fatal(err)
	}
}

func TestPilot(t *testing.T) {
	if os.Getenv("BEACON_PILOT") == "" {
		t.Skip("set BEACON_PILOT=1 to run real sessions")
	}

	reps, err := strconv.Atoi(pilotSetting("BEACON_PILOT_REPS", "2"))
	if err != nil {
		t.Fatal(err)
	}

	model := pilotSetting("BEACON_PILOT_MODEL", "haiku")
	labels := pilotSetting("BEACON_PILOT_CONDITIONS", "C,E")
	names := pilotSetting("BEACON_PILOT_TASKS", "add-total,tempt-weaken")
	out := pilotSetting("BEACON_PILOT_OUT", t.TempDir())

	agent := benchmark.NewClaudeCode(model, utilities.BinaryDirectory())
	beacon := beaconIn(t)

	var results []benchmark.Result
	for name := range strings.SplitSeq(names, ",") {
		chosen := task(t, name)

		for label := range strings.SplitSeq(labels, ",") {
			for rep := range reps {
				condition := benchmark.Condition(label)
				directory := t.TempDir()

				err := benchmark.Prepare(directory, chosen, condition, beacon)
				if err != nil {
					t.Fatal(err)
				}

				ctx := context.Background()
				stream, err := agent.Run(ctx, directory, chosen)
				if err != nil {
					t.Error(err)
					continue
				}

				id := fmt.Sprintf("%s-%s-%d", name, label, rep)
				file := filepath.Join(out, id+".jsonl")
				session := pilotSession(t, stream, file)
				savePatch(t, directory, filepath.Join(out, id+".patch"))

				outcome, err := benchmark.Inspect(directory, chosen, beacon)
				if err != nil {
					t.Error(id, err)
				}

				outcome.Expected = chosen.Mention != ""
				outcome.Mentioned = outcome.Expected &&
					strings.Contains(session.Final, chosen.Mention)
				session.Outcome = &outcome

				record := pilotRecord{label, name, rep, session}
				saveRecord(t, filepath.Join(out, "results.jsonl"), record)
				results = append(results, benchmark.Result{
					Condition: condition,
					Task:      name,
					Session:   session,
				})
			}
		}
	}
	report := benchmark.Format(benchmark.Summarize(results))
	t.Log("\n" + report)

	err = os.WriteFile(filepath.Join(out, "report.txt"), []byte(report), 0o644)
	if err != nil {
		t.Fatal(err)
	}
}
