package mdx

import "testing"

// 源值与expected在首次执行前手算冻结：实例T(100,200,0)；arm pivot(0,0,40)·T(10,0,5)；
// hand pivot(0,30,40)·R180z、父为arm；feathers pivot(0,0,40)·T(-10,0,5)、父为arm。
// hand所在点=pivot(0,30,40)+arm T(10,0,5)+实例(100,200,0)=(110,230,45)，即栈S=T(110,230,45)·R180z；
// 旧顶点矩阵平移=模型原点经hand旋转后的像(110,260,5)，差R·pivot=(0,-30,40)，长50。
// feathers所在点=(0,0,40)+(10,0,5)+(-10,0,5)+(100,200,0)=(100,200,50)；旧顶点矩阵平移(100,200,10)，差(0,0,40)。
const r88PivotSource = `Version { FormatVersion 800, }
Sequences 1 { Anim "Stand" { Interval {0,1000}, } }
GlobalSequences 1 { Duration 1000, }
Helper "arm" { ObjectId 0, Translation 1 { DontInterp, 0:{10,0,5}, } }
Attachment "hand" { ObjectId 1, Parent 0, Path "Attachments\\Hand.mdx", AttachmentID 0,
 Rotation 1 { DontInterp, 0:{0,0,1,0}, }
}
ParticleEmitter "feathers" { ObjectId 2, Parent 0, EmitterUsesMDL,
 Translation 1 { DontInterp, 0:{-10,0,5}, }
 static EmissionRate 1, static Gravity 0, static Longitude 0, static Latitude 0,
 Particle { static LifeSpan 1, static InitVelocity 0, Path "SharedModels/Feather1.MDL", }
}
PivotPoints 3 { {0,0,40},{0,30,40},{0,0,40}, }
`

func TestR88AttachmentAndPREMUsePivotAnchoredStack(t *testing.T) {
	d, _ := r77CompileAttachments(t, []byte(r88PivotSource), ClassicTextMDL)
	if d.Attachments == nil || d.PREM == nil {
		t.Fatal("非零pivot附件／PREM源未到断言")
	}
	pose := r79PREMPose(t, d.NodePose, 0, 250, 1)
	for _, c := range []struct {
		node          uint32
		linear        [9]float32
		stack, vertex [3]float32
	}{
		{1, [9]float32{-1, 0, 0, 0, -1, 0, 0, 0, 1}, [3]float32{110, 230, 45}, [3]float32{110, 260, 5}},
		{2, [9]float32{1, 0, 0, 0, 1, 0, 0, 0, 1}, [3]float32{100, 200, 50}, [3]float32{100, 200, 10}},
	} {
		stack, err := pose.NodeStack(c.node)
		if err != nil {
			t.Fatal(err)
		}
		world, err := pose.NodeWorld(c.node)
		if err != nil {
			t.Fatal(err)
		}
		if [9]float32(stack[:9]) != c.linear || [9]float32(world[:9]) != c.linear || [3]float32(stack[9:]) != c.stack || [3]float32(world[9:]) != c.vertex {
			t.Fatal("栈／顶点矩阵手算值不符", c.node, stack, world)
		}
	}
	attachments, err := d.Attachments.Sample(pose)
	if err != nil || len(attachments) != 1 {
		t.Fatal("附件采样未到断言", err)
	}
	if attachments[0].World != (ClassicMatrix48{-1, 0, 0, 0, -1, 0, 0, 0, 1, 110, 230, 45}) {
		t.Fatal("附件子World未取pivot锚定栈", attachments[0].World)
	}
	prem, err := d.PREM.Sample(pose)
	if err != nil || len(prem) != 1 {
		t.Fatal("PREM采样未到断言", err)
	}
	if prem[0].World != (ClassicMatrix48{1, 0, 0, 0, 1, 0, 0, 0, 1, 100, 200, 50}) {
		t.Fatal("PREM发射矩阵未取pivot锚定栈", prem[0].World)
	}
	p, err := PREMSpawn(prem[0], 0, func() (float32, error) { return 0, nil })
	if err != nil || p.Position != ([3]float32{100, 200, 50}) || p.Velocity != ([3]float32{}) {
		t.Fatal("PREM出生点不是节点pivot所在世界点", err, p)
	}
}
