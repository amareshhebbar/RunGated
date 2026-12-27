//go:build onnx

package onnx

import (
	"testing"
)

func TestSpreadKeepsBothEnds(t *testing.T) {
	all := make([]window, 50)
	for i := range all {
		all[i].byteOff = i
	}
	got := spread(all, 10)
	if len(got) != 10 || got[0].byteOff != 0 || got[9].byteOff != 49 {
		t.Fatalf("%+v", got)
	}
	if len(spread(all, 0)) != 50 || len(spread(all, 50)) != 50 || len(spread(all, 1)) != 1 {
		t.Fatal("limits")
	}
	for i := 1; i < len(got); i++ {
		if got[i].byteOff <= got[i-1].byteOff {
			t.Fatal("repeated window")
		}
	}
}

func TestScoreCacheForgetsOldText(t *testing.T) {
	c := scoreCache{size: 4}
	for i := byte(0); i < 20; i++ {
		c.put([32]byte{i}, float64(i))
		if i > 0 {
			if _, ok := c.get([32]byte{0}); !ok && i < 4 {
				t.Fatal("forgot too early")
			}
		}
	}
	if len(c.now)+len(c.old) > 8 {
		t.Fatal("cache grows")
	}
	if p, ok := c.get([32]byte{19}); !ok || p != 19 {
		t.Fatal("lost the newest")
	}
}
