package render_test

import (
	"fmt"
	"testing"

	"kaijuengine.com/rendering"
	v3 "terrainstudiokaijuv3/internal/render"
)

func TestR86wGroundActualVulkanFirstUse(t *testing.T) {
	for _, test := range []struct {
		mip  int
		want [4]int
	}{
		{mip: 0, want: [4]int{255, 255, 255, 255}},
		{mip: 1, want: [4]int{0, 0, 0, 255}},
	} {
		t.Run(fmt.Sprintf("原级%d", test.mip), func(t *testing.T) {
			input := gpuScene()
			input.Models, input.Objects = nil, nil
			asset, ground := v3.R86wTestGroundAsset(t, test.mip, input.GroundProfile)
			ground.TileID = input.Ground[0].TileID
			input.Textures = []v3.TextureAsset{asset}
			input.Ground = []v3.GroundTexture{ground}
			input = v3.TakeSceneModelTextures(input)
			h := startGPUScene(t, input)
			observer := &r3GPUObserver{h: h, frames: make(map[rendering.SceneFrameIdentity]*r3GPUObserved), packets: make(map[rendering.SceneFrameIdentity]rendering.SceneFramePacket)}
			h.host.SetSceneFrameSource(observer)
			count := len(h.device.LogicalDevice.SwapChain.Images)
			slots := make(map[uint32]bool, count)
			var epoch uint64
			for i := 0; i < count*2+2; i++ {
				id := fmt.Sprintf("R86w原级%d第%d帧", test.mip, i)
				capture := h.capture(t, id)
				observer.verify(t, capture)
				slots[capture.Receipt.FlightSlot] = true
				if epoch == 0 {
					epoch = capture.Receipt.DeviceEpoch
				}
				if capture.Receipt.DeviceEpoch != epoch || capture.Receipt.FlightCount != uint32(count) {
					t.Fatal("地表控例的设备代或实际flight数发生变化")
				}
				gpuR3AssertColor(t, id, gpuR3Interior(capture, 0, -24), test.want, 1)
			}
			if len(slots) != count {
				t.Fatal("地表首用未覆盖所有实际flight", slots, count)
			}
		})
	}
}
