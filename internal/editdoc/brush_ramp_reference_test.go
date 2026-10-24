package editdoc

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestR11RampNativeDirectionsAndCompleteSevenByteReference(t *testing.T) {
	var v struct {
		Cases []struct {
			ID, BeforeHex, AfterHex string
			World                   [2]float64
			Create                  bool
		}
	}
	if e := json.Unmarshal(r11Reference(t)["author"], &v); e != nil {
		t.Fatal(e)
	}
	if len(v.Cases) != 34 {
		t.Fatal("34个D4/S0/S1/S2和clear完整参考缺失")
	}
	for _, c := range v.Cases {
		t.Run(c.ID, func(t *testing.T) {
			d := r11Open(t, r11Hex(t, c.BeforeHex), [][4]byte{{'L', 'd', 'r', 't'}}, false)
			r11Begin(t, d, "case", r11Keep())
			// 两个clear参考沿同一O1/O2原点，冻结正文省略了重复World字段。
			world := c.World
			if world == ([2]float64{}) {
				world = [2]float64{544, 544}
			}
			r := r11Stamp(t, d, "case", 1, world, !c.Create)
			if r.Change.Terrain == nil || r.Change.Terrain.Info().RandomDraws != 0 || !bytes.Equal(r8Points(t, d), r11Hex(t, c.AfterHex)) {
				t.Fatal("完整2023B作者与独立方向表不符")
			}
			endOK(t, d, "case", 1, false)
		})
	}
}
