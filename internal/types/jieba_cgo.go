//go:build cgo

package types

import (
	"os"
	"path/filepath"

	"github.com/yanyiwu/gojieba"
)

// Jieba is a global instance of Chinese text segmentation tool.
var Jieba = newJieba()

// newJieba resolves dictionary paths in this order:
//  1. JIEBA_DICT_DIR environment variable
//  2. <exe dir>/dict  (portable layout, double-click friendly)
//  3. gojieba compile-time default (CI module cache path, missing on user machines)
func newJieba() *gojieba.Jieba {
	dictDir := os.Getenv("JIEBA_DICT_DIR")
	if dictDir == "" {
		if exe, err := os.Executable(); err == nil {
			cand := filepath.Join(filepath.Dir(exe), "dict")
			if _, statErr := os.Stat(filepath.Join(cand, "jieba.dict.utf8")); statErr == nil {
				dictDir = cand
			}
		}
	}
	if dictDir == "" {
		return gojieba.NewJieba()
	}

	return gojieba.NewJieba(
		filepath.Join(dictDir, "jieba.dict.utf8"),
		filepath.Join(dictDir, "hmm_model.utf8"),
		filepath.Join(dictDir, "user.dict.utf8"),
		filepath.Join(dictDir, "idf.utf8"),
		filepath.Join(dictDir, "stop_words.utf8"),
	)
}
