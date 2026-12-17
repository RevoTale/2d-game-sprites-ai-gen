package generate_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/generate"
	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/provider"
	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/targets"
	"github.com/RevoTale/2d-game-sprites-ai-gen/internal/testkit"
	"github.com/stretchr/testify/require"
)

type countedDraft struct {
	provider.Provider
	calls int
}

func (d *countedDraft) Generate(ctx context.Context, req provider.Request) (provider.Result, error) {
	d.calls++
	return d.Provider.Generate(ctx, req)
}

func TestDraftResumeLocalFailure(t *testing.T) {
	for _, test := range []struct {
		id, stage string
		pack      func(*testing.T) string
		gen       provider.Provider
		expected  int
	}{
		{"grass", "targets/grass", testkit.WritePack, provider.Fake{}, 1},
		{"fortification", "static-sets/fortification", testkit.WriteStaticSetPack, &testkit.StaticSetProvider{}, 1},
		{"relic-knight", "intermediates/relic-knight/animations/attack", testkit.WriteFullUnitPack, provider.Fake{}, 3},
	} {
		t.Run(test.id, func(t *testing.T) {
			dir := test.pack(t)
			p, all := testkit.LoadTargets(t, dir)
			opts := generate.Options{RunID: "resume", OutputDir: filepath.Join(dir, p.OutputDir), DeployDir: filepath.Join(dir, p.DeployDir), Filter: targets.Filter{Object: test.id}}
			draft := &countedDraft{Provider: test.gen}
			checkInterruptedDraft(t, all, draft, opts, test.stage)
			m, err := generate.Load(opts.OutputDir, opts.RunID)
			require.NoError(t, err)
			selected := targets.FilterTargets(all, opts.Filter)
			require.Zero(t, generate.ProviderCallsRemaining(m, selected))
			_, err = generate.Run(context.Background(), all, draft, opts)
			require.NoError(t, err)
			checkLostOutput(t, opts, all, draft, selected[0].ID)
			require.Equal(t, test.expected, draft.calls, "a local failure must never bill another candidate")
			if test.id != "grass" {
				checkContinuity(t, opts, test.id)
			}
		})
	}
}

// Block only the metrics write. The provider has already returned a valid PNG.
func checkInterruptedDraft(t *testing.T, all []targets.Target, draft *countedDraft, opts generate.Options, stage string) string {
	t.Helper()
	path := filepath.Join(opts.OutputDir, "runs", opts.RunID, stage, "attempts", "001", "candidates", "01")
	blocker := filepath.Join(path, "metrics.json")
	require.NoError(t, os.MkdirAll(blocker, 0755))
	_, err := generate.Run(context.Background(), all, draft, opts)
	require.ErrorContains(t, err, "metrics.json")
	require.NoError(t, os.Remove(blocker))
	raw := filepath.Join(path, "raw-candidate.png")
	require.FileExists(t, raw)
	return raw
}

func TestDraftCorruptionNeverSpendsAgain(t *testing.T) {
	dir := testkit.WritePack(t)
	p, all := testkit.LoadTargets(t, dir)
	opts := generate.Options{RunID: "damaged", OutputDir: filepath.Join(dir, p.OutputDir), DeployDir: filepath.Join(dir, p.DeployDir), Filter: targets.Filter{Object: "grass"}}
	draft := &countedDraft{Provider: provider.Fake{}}
	raw := checkInterruptedDraft(t, all, draft, opts, "targets/grass")
	require.NoError(t, os.WriteFile(raw, []byte("truncated"), 0644))
	_, err := generate.Run(context.Background(), all, draft, opts)
	require.ErrorContains(t, err, "raw candidate")
	require.Equal(t, 1, draft.calls)
}

func checkContinuity(t *testing.T, opts generate.Options, id string) {
	t.Helper()
	m, err := generate.Load(opts.OutputDir, opts.RunID)
	require.NoError(t, err)
	var ids []string
	var qa string
	if u := m.Units["unit:"+id]; u != nil {
		ids, qa = u.TargetIDs, u.Artifacts.QAPath
	} else {
		set := m.Intermediates["static-set:"+id]
		require.NotNil(t, set)
		ids, qa = set.TargetIDs, set.Artifacts.QAPath
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(qa), "review", "continuity.json"))
	require.NoError(t, err)
	var rows []struct {
		TargetID              string
		VisiblePixels, Colors int
	}
	require.NoError(t, json.Unmarshal(data, &rows))
	require.Len(t, rows, len(ids))
	require.NotEmpty(t, ids)
	for i, row := range rows {
		require.Equal(t, ids[i], row.TargetID)
		require.Positive(t, row.VisiblePixels)
		require.Positive(t, row.Colors)
	}
}

func TestDraftOrphanBlocksProvider(t *testing.T) {
	dir := testkit.WritePack(t)
	p, all := testkit.LoadTargets(t, dir)
	opts := generate.Options{RunID: "orphan", OutputDir: filepath.Join(dir, p.OutputDir), DeployDir: filepath.Join(dir, p.DeployDir), Filter: targets.Filter{Object: "grass"}}
	draft := &countedDraft{Provider: provider.Fake{}}
	path := filepath.Join(opts.OutputDir, "runs", opts.RunID, "targets/grass/attempts/001/candidates/01/raw-candidate.png")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0755))
	require.NoError(t, os.WriteFile(path, []byte("unrecorded"), 0644))
	_, err := generate.Run(context.Background(), all, draft, opts)
	require.ErrorContains(t, err, "unrecorded raw candidate")
	require.Zero(t, draft.calls)
}

func checkLostOutput(t *testing.T, opts generate.Options, all []targets.Target, draft *countedDraft, id string) {
	t.Helper()
	m, err := generate.Load(opts.OutputDir, opts.RunID)
	require.NoError(t, err)
	path := m.Targets[id].NormalizedPath
	original, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.Remove(path))
	_, err = generate.Run(context.Background(), all, draft, opts)
	require.NoError(t, err)
	restored, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, original, restored)
}
