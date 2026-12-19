package translation

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"git.alwaldend.com/alwaldend/src/tools/books/internal/epub"
)

// bundle exports the pinned pairs, excluding working notes and unpublished drafts.
func (w *workflow) bundle(ctx context.Context) error {
	var archive, reader bytes.Buffer
	z := zip.NewWriter(&archive)
	count := 0
	for _, id := range w.ids {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("package %s: %w", id, err)
		}
		if w.pin(id, w.To) == "" {
			continue
		}
		for _, lang := range []string{w.From, w.To} {
			data, err := w.readPinned(id, lang)
			if err != nil {
				return fmt.Errorf("package %s: %w", id, err)
			}
			item, err := z.Create(id + "/" + lang + ".md")
			if err != nil {
				return fmt.Errorf("create archive entry %s: %w", id, err)
			}
			if _, err := item.Write(data); err != nil {
				return fmt.Errorf("archive %s: %w", id, err)
			}
			if lang == w.To && w.excluded[id] == "" {
				doc, err := parse(data)
				if err != nil {
					return fmt.Errorf("package translation %s: %w", id, err)
				}
				if count > 0 {
					reader.WriteByte('\n')
				}
				fmt.Fprintf(&reader, "# %s\n\n%s\n", doc.Title, epub.ReaderBody(doc.Title, doc.body))
			}
		}
		count++
	}
	if count == 0 {
		return fmt.Errorf("no published translations")
	}
	if err := z.Close(); err != nil {
		return fmt.Errorf("finish bilingual archive: %w", err)
	}
	dir := filepath.Join(w.Work, "result")
	if w.TargetEPUB != "" {
		data, err := w.verifyEdition(ctx, w.To, w.TargetEPUB)
		if err != nil {
			return err
		}
		if err := save(filepath.Join(dir, w.To+".epub"), data); err != nil {
			return fmt.Errorf("save verified EPUB: %w", err)
		}
	}
	if err := save(filepath.Join(dir, w.To+".md"), reader.Bytes()); err != nil {
		return fmt.Errorf("save reader copy: %w", err)
	}
	if err := save(filepath.Join(dir, "chapters.zip"), archive.Bytes()); err != nil {
		return fmt.Errorf("save bilingual archive: %w", err)
	}
	fmt.Fprintf(w.out, "Packaged %d entries in %s\n", count, dir)
	return nil
}

// verify checks every supplied edition against materialized pinned files.
func (w *workflow) verify(ctx context.Context) error {
	if w.SourceEPUB == "" && w.TargetEPUB == "" {
		return fmt.Errorf("specify --source-epub or --target-epub")
	}
	for _, lang := range []string{w.From, w.To} {
		path := w.SourceEPUB
		if lang == w.To {
			path = w.TargetEPUB
		}
		if path == "" {
			continue
		}
		if _, err := w.verifyEdition(ctx, lang, path); err != nil {
			return err
		}
	}
	return nil
}

// verifyEdition returns the exact bytes verified against the pinned edition.
func (w *workflow) verifyEdition(ctx context.Context, lang, path string) ([]byte, error) {
	var paths []string
	for _, id := range w.ids {
		if w.pin(id, lang) == "" {
			continue
		}
		if _, err := w.readPinned(id, lang); err != nil {
			return nil, fmt.Errorf("verify %s: %w", id, err)
		}
		if w.excluded[id] == "" {
			paths = append(paths, id+"/"+lang+".md")
		}
	}
	if len(paths) == 0 {
		return nil, fmt.Errorf("no published %s entries", lang)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	if err := epub.Verify(ctx, raw, os.DirFS(filepath.Join("bazel-bin", w.Book)), paths, lang); err != nil {
		return nil, fmt.Errorf("check %s: %w", path, err)
	}
	fmt.Fprintf(w.out, "Verified %s: %d entries\n", lang, len(paths))
	return raw, nil
}

// readExclusions applies only explicit editorial decisions to reading outputs.
func (w *workflow) readExclusions() error {
	if w.Duplicates == "" {
		return nil
	}
	data, err := os.ReadFile(w.Duplicates)
	if err != nil {
		return fmt.Errorf("read duplicates: %w", err)
	}
	if err := json.Unmarshal(data, &w.excluded); err != nil {
		return fmt.Errorf("decode duplicates: %w", err)
	}
	for id, keep := range w.excluded {
		if keep >= id || w.pin(id, w.From) == "" || w.pin(keep, w.From) == "" || w.excluded[keep] != "" || w.pin(id, w.To) != "" && w.pin(keep, w.To) == "" {
			return fmt.Errorf("invalid duplicate %q, require an earlier retained entry", id)
		}
	}
	return nil
}
