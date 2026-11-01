package render

import "testing"

// R85c：天空是显示项。HideSky时本帧不提交天空run、状态记Hidden且无draw；关回后照常排在最前。
func TestR85cSkyToggle(t *testing.T) {
	r, _ := r85bSkyRenderer(t, false, 12)
	terrain := r.target.pipelines[pipelineKey{terrain: true, blend: BlendOpaque}]
	e := r.scene.environment
	e.Revision++
	e.HideSky = true
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	packet := testFrame(t, r)
	if s := r.Status().Sky; packet.Passes[0].Runs[0].Pipeline != terrain || !s.Hidden || s.Draws != 0 || s.BlobBytes != 0 || s.Path == "" {
		t.Fatal("关闭天空仍提交或状态未记Hidden", s)
	}
	e = r.scene.environment
	e.Revision++
	e.HideSky = false
	if err := r.SetEnvironment(e); err != nil {
		t.Fatal(err)
	}
	packet = testFrame(t, r)
	if s := r.Status().Sky; packet.Passes[0].Runs[0].Pipeline == terrain || s.Hidden || s.Draws != 1 {
		t.Fatal("重新打开天空后未排在最前", s)
	}
}
