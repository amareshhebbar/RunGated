package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/amareshhebbar/rungated/internal/config"
	"github.com/amareshhebbar/rungated/internal/detect"
	"github.com/amareshhebbar/rungated/internal/detect/cloud"
	"github.com/amareshhebbar/rungated/internal/detect/onnx"
	"github.com/amareshhebbar/rungated/internal/models"
)

const (
	localModelTimeout = 500 * time.Millisecond
	localModelPerKB   = 120 * time.Millisecond
)

func checkCloudModel(id string, kind models.Kind) error {
	if id == "" {
		return nil
	}
	m, ok := models.Find(id)
	if !ok {
		return fmt.Errorf("cloud: unknown model %q, see: rungated models list", id)
	}
	if m.Kind != kind {
		return fmt.Errorf("cloud: %s is a %s model, not %s", id, m.Kind, kind)
	}
	if !m.Hosted {
		return fmt.Errorf("cloud: %s is not offered hosted", id)
	}
	return nil
}

func embedPaths(cfg *config.Config) (string, string, models.Runtime, error) {
	var rt models.Runtime
	model, tok := cfg.Embed.ModelPath, cfg.Embed.TokenizerPath
	if model == "" && cfg.Embed.Model != "" {
		m, ok := models.Find(cfg.Embed.Model)
		if !ok || m.Kind != models.KindEmbed {
			return "", "", rt, fmt.Errorf("embed: %q is not an embedder, see: rungated models list", cfg.Embed.Model)
		}
		if !m.Local {
			return "", "", rt, fmt.Errorf("embed: %s is hosted only, use cloud.embedder: %s", m.ID, m.ID)
		}
		f, err := models.ModelFile("", m.ID)
		if err != nil {
			return "", "", rt, err
		}
		if man, err := models.Installed("", m.ID); err == nil {
			rt = man.Runtime
		}
		model = f
	}
	if model == "" {
		return "", "", rt, errors.New("embed: set embed.model or embed.model_path")
	}
	if tok == "" {
		tok = filepath.Join(filepath.Dir(model), "tokenizer.json")
	}
	return model, tok, rt, nil
}

func (a *App) similarity(e detect.Embedder, threshold float64) (*detect.Similarity, error) {
	if a.Cfg.Embed.Threshold > 0 {
		threshold = a.Cfg.Embed.Threshold
	}
	bank, err := detect.LoadBank(a.Cfg.Embed.BankPath)
	if err != nil {
		return nil, fmt.Errorf("embed bank: %w", err)
	}
	s := &detect.Similarity{Emb: e, Bank: bank, Threshold: threshold}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		if err := s.Prepare(ctx); err != nil {
			slog.Warn("similarity bank not ready yet, will retry on first use", "embedder", e.Name(), "err", err)
		}
	}()
	return s, nil
}

func combine(list []detect.Classifier) detect.Classifier {
	switch len(list) {
	case 0:
		return nil
	case 1:
		return list[0]
	}
	return &detect.MaxClassifier{List: list}
}

func (a *App) hold(l *lease, model any) {
	if l == nil {
		return
	}
	if c, ok := model.(interface{ Close() }); ok {
		l.close = c.Close
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.closers = append(a.closers, cancel)
	go l.watch(ctx, time.Hour)
}

func (a *App) unseal(cfg *config.Config, id string, man *models.Manifest, oc *onnx.Config) (*lease, error) {
	if man == nil || !man.Sealed {
		return nil, nil
	}
	if edition.Unseal == nil {
		return nil, fmt.Errorf("%s is locked and only opens in Rungated Enterprise", id)
	}
	o, err := edition.Unseal(cfg, models.Path("", id))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", id, err)
	}
	if oc.Data == nil {
		oc.Data = map[string][]byte{}
	}
	for k, v := range o.Files {
		oc.Data[k] = v
	}
	slog.Info("locked model opened in memory", "model", id, "licence_ends", o.Until.Format("2 January 2006"))
	return &lease{until: o.Until, check: o.Check, now: time.Now}, nil
}

func (a *App) setupModels(cfg *config.Config) error {
	var clsLease, nerLease *lease
	oc := onnx.Config{LibraryPath: cfg.Tier1.LibraryPath, PoolSize: cfg.Tier1.PoolSize, Threads: cfg.Tier1.Threads, MaxLen: cfg.Tier1.MaxLen, Stride: cfg.Tier1.Stride, MaxWindows: cfg.Tier1.MaxWindows, InjectionIndex: cfg.Tier1.InjectionIndex, NERThreshold: cfg.Tier1.NERThreshold, Temperature: cfg.Tier1.Temperature}
	var clsRuntime, embRuntime models.Runtime
	if cfg.Tier1.Enabled && cfg.Tier1.ClassifierPath == "" && cfg.Tier1.Model != "" {
		m, ok := models.Find(cfg.Tier1.Model)
		if !ok || m.Kind != models.KindClassifier || !m.Local {
			return fmt.Errorf("tier1: %q is not a downloadable classifier, see: rungated models list", cfg.Tier1.Model)
		}
		f, err := models.ModelFile("", m.ID)
		if err != nil {
			return err
		}
		cfg.Tier1.ClassifierPath = f
		if man, err := models.Installed("", m.ID); err == nil {
			if clsLease, err = a.unseal(cfg, m.ID, man, &oc); err != nil {
				slog.Error("the guard model is off, the rules and the rulebook still work", "reason", err)
				cfg.Tier1.ClassifierPath = ""
			}
			clsRuntime = man.Runtime
			if oc.MaxLen == 0 {
				oc.MaxLen = clsRuntime.MaxLen
			}
			if oc.Stride == 0 {
				oc.Stride = clsRuntime.Stride
			}
			if oc.MaxWindows == 0 {
				oc.MaxWindows = max(clsRuntime.MaxWindows, 128)
			}
		}
	}
	if cfg.Tier1.Enabled && cfg.Tier1.NERPath == "" && cfg.Tier1.NERModel != "" {
		m, ok := models.Find(cfg.Tier1.NERModel)
		if !ok || m.Kind != models.KindNER || !m.Local {
			return fmt.Errorf("tier1: %q is not a personal data model, see: rungated models list", cfg.Tier1.NERModel)
		}
		f, err := models.ModelFile("", m.ID)
		if err != nil {
			return err
		}
		cfg.Tier1.NERPath = f
		if cfg.Tier1.NERTokenizerPath == "" {
			cfg.Tier1.NERTokenizerPath = filepath.Join(filepath.Dir(f), "tokenizer.json")
		}
		if man, err := models.Installed("", m.ID); err == nil {
			if nerLease, err = a.unseal(cfg, m.ID, man, &oc); err != nil {
				slog.Error("the personal data model is off, the rules still work", "reason", err)
				cfg.Tier1.NERPath = ""
			}
			oc.NERMaxLen = man.Runtime.MaxLen
			if oc.NERThreshold == 0 {
				oc.NERThreshold = man.Runtime.Threshold
			}
		}
	}
	if cfg.Tier1.Enabled {
		oc.ClassifierPath, oc.NERPath, oc.NERLabelsPath = cfg.Tier1.ClassifierPath, cfg.Tier1.NERPath, cfg.Tier1.NERLabelsPath
		oc.TokenizerPath, oc.NERTokenizerPath = cfg.Tier1.TokenizerPath, cfg.Tier1.NERTokenizerPath
	}
	if cfg.Embed.Enabled {
		mp, tp, rt, err := embedPaths(cfg)
		if err != nil {
			return err
		}
		oc.EmbedPath, oc.EmbedTokenizerPath, oc.EmbedName = mp, tp, "onnx."+cfg.Embed.Model
		if cfg.Embed.Model == "" {
			oc.EmbedName = "onnx.embed"
		}
		embRuntime = rt
		oc.EmbedPrefix, oc.EmbedMaxLen = rt.Prefix, rt.MaxLen
		if cfg.Embed.MaxLen > 0 {
			oc.EmbedMaxLen = cfg.Embed.MaxLen
		}
	}
	var local []detect.Classifier
	var localNER detect.NER
	if oc.ClassifierPath != "" || oc.NERPath != "" || oc.EmbedPath != "" {
		m, err := onnx.Load(oc)
		if err != nil {
			return fmt.Errorf("local models: %w", err)
		}
		oc.Data = nil
		a.closers = append(a.closers, m.Close)
		a.hold(clsLease, m.Classifier)
		a.hold(nerLease, m.NER)
		if clsLease != nil && m.Classifier != nil {
			m.Classifier = &leasedClassifier{Classifier: m.Classifier, l: clsLease}
		}
		if nerLease != nil && m.NER != nil {
			m.NER = &leasedNER{NER: m.NER, l: nerLease}
		}
		if m.Classifier != nil {
			var c detect.Classifier = m.Classifier
			if cfg.Tier1.Threshold <= 0 && clsRuntime.Threshold > 0 {
				c = &detect.Calibrated{C: c, Threshold: clsRuntime.Threshold}
			}
			local = append(local, c)
		}
		if m.Embedder != nil {
			s, err := a.similarity(m.Embedder, embRuntime.Threshold)
			if err != nil {
				return err
			}
			local = append(local, s)
		}
		localNER = m.NER
		slog.Info("local models loaded", "classifier", oc.ClassifierPath, "ner", oc.NERPath, "embedder", oc.EmbedPath)
	}
	backup := combine(local)
	a.Detect.Classifier, a.Detect.NER = backup, localNER
	if cfg.Tier1.Threshold > 0 {
		a.Detect.ClassifierThreshold = cfg.Tier1.Threshold
	}
	if w := cfg.Tier1.UserWeight; w > 0 {
		a.Detect.UserWeight = min(w, 1)
	}
	if cfg.Tier1.Enabled || cfg.Embed.Enabled {
		a.Detect.Tier1Timeout = localModelTimeout
		a.Detect.Tier1PerKB = localModelPerKB
	}
	if cfg.Tier1.TimeoutMS > 0 {
		a.Detect.Tier1Timeout = time.Duration(cfg.Tier1.TimeoutMS) * time.Millisecond
	}
	if !cfg.Cloud.Enabled() {
		return nil
	}
	if cfg.Cloud.URL == "" {
		return errors.New("a cloud API key is set but cloud.url is empty, set RUNGATED_CLOUD_URL to your model server or remove the key")
	}
	if err := checkCloudModel(cfg.Cloud.Classifier, models.KindClassifier); err != nil {
		return err
	}
	if err := checkCloudModel(cfg.Cloud.NER, models.KindNER); err != nil {
		return err
	}
	if err := checkCloudModel(cfg.Cloud.Embedder, models.KindEmbed); err != nil {
		return err
	}
	timeout := time.Duration(cfg.Cloud.TimeoutMS) * time.Millisecond
	c := cloud.New(cfg.Cloud.URL, cfg.Cloud.APIKey, timeout)
	c.Version = a.Version
	var remote []detect.Classifier
	if cfg.Cloud.Classifier != "" {
		remote = append(remote, &cloud.Classifier{C: c, Model: cfg.Cloud.Classifier})
	}
	if cfg.Cloud.Embedder != "" {
		s, err := a.similarity(&cloud.Embedder{C: c, Model: cfg.Cloud.Embedder}, 0)
		if err != nil {
			return err
		}
		remote = append(remote, s)
	}
	ended := func(err error) bool { return errors.Is(err, cloud.ErrTrialEnded) }
	if p := combine(remote); p != nil {
		if backup == nil {
			p = &detect.QuietClassifier{C: p, Quiet: ended}
		}
		a.Detect.Classifier = &detect.FallbackClassifier{Primary: p, Backup: backup}
	}
	if cfg.Cloud.NER != "" {
		var n detect.NER = &cloud.NER{C: c, Model: cfg.Cloud.NER}
		if localNER == nil {
			n = &detect.QuietNER{N: n, Quiet: ended}
		}
		a.Detect.NER = &detect.FallbackNER{Primary: n, Backup: localNER}
	}
	if a.Detect.Tier1Timeout < timeout+50*time.Millisecond {
		a.Detect.Tier1Timeout = timeout + 50*time.Millisecond
	}
	slog.Info("hosted models enabled", "url", cfg.Cloud.URL, "classifier", cfg.Cloud.Classifier, "ner", cfg.Cloud.NER, "embedder", cfg.Cloud.Embedder)
	return nil
}
