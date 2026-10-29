package mdx

import (
	"fmt"
	"math"
)

// NativeNodeRootState 保留原实例矩阵的列基和正列长，不拟合 TRS 或消除剪切、镜像。
type NativeNodeRootState struct {
	World       [16]float64
	Basis       [16]float64
	Scale       [3]float32
	Translation [3]float32
}

// NativeNodeContext 使用 WC3 世界 XYZ，矩阵为列主序。相机参数不经实例矩阵逆变换。
// CameraTarget 留给调用方保存完整帧身份；本叶消费原朝向和实际世界 CameraPosition。
type NativeNodeContext struct {
	Root            NativeNodeRootState
	CameraDirection [3]float64
	CameraPosition  *[3]float64
	CameraTarget    *[3]float64
}

type nativeNodeMatrix [16]float32

func nativeNodeAdd(a, b float32) float32 { return float32(a + b) }
func nativeNodeSub(a, b float32) float32 { return float32(a - b) }
func nativeNodeMul(a, b float32) float32 { return float32(a * b) }

func nativeNodeIdentity() nativeNodeMatrix {
	return nativeNodeMatrix{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
}

func nativeNodeLength(v [3]float32) float32 {
	square := nativeNodeAdd(nativeNodeAdd(nativeNodeMul(v[0], v[0]), nativeNodeMul(v[1], v[1])), nativeNodeMul(v[2], v[2]))
	return float32(math.Sqrt(float64(square)))
}

func nativeNodeFinite(values ...float32) bool {
	for _, value := range values {
		if math.IsNaN(float64(value)) || math.IsInf(float64(value), 0) {
			return false
		}
	}
	return true
}

func nativeNodeReadMatrix(source [16]float64) (nativeNodeMatrix, error) {
	var result nativeNodeMatrix
	for i, value := range source {
		result[i] = float32(value)
	}
	if !nativeNodeFinite(result[:]...) {
		return result, fmt.Errorf("节点矩阵超过有限 float32 范围")
	}
	if result[3] != 0 || result[7] != 0 || result[11] != 0 || result[15] != 1 {
		return result, fmt.Errorf("节点矩阵不是仿射矩阵")
	}
	return result, nil
}

func nativeNodeExport(matrix nativeNodeMatrix) [16]float64 {
	var result [16]float64
	for i, value := range matrix {
		result[i] = float64(value)
	}
	return result
}

func nativeNodeMultiply(a, b nativeNodeMatrix) nativeNodeMatrix {
	result := nativeNodeIdentity()
	for column := 0; column < 4; column++ {
		for row := 0; row < 3; row++ {
			value := nativeNodeAdd(nativeNodeAdd(nativeNodeMul(a[row], b[column*4]), nativeNodeMul(a[4+row], b[column*4+1])), nativeNodeMul(a[8+row], b[column*4+2]))
			if column == 3 {
				value = nativeNodeAdd(value, a[12+row])
			}
			result[column*4+row] = value
		}
	}
	return result
}

func nativeNodeTranslate(matrix *nativeNodeMatrix, vector [3]float32) {
	for row := 0; row < 3; row++ {
		matrix[12+row] = nativeNodeAdd(nativeNodeAdd(nativeNodeAdd(nativeNodeMul(matrix[row], vector[0]), nativeNodeMul(matrix[4+row], vector[1])), nativeNodeMul(matrix[8+row], vector[2])), matrix[12+row])
	}
}

func nativeNodeScale(matrix *nativeNodeMatrix, vector [3]float32) {
	for column := 0; column < 3; column++ {
		for row := 0; row < 3; row++ {
			matrix[column*4+row] = nativeNodeMul(matrix[column*4+row], vector[column])
		}
	}
}

func nativeNodeReset(matrix *nativeNodeMatrix, flags uint32, domain ClassicNodeDomain) error {
	kind := flags & 6
	if kind == 6 {
		for column := 0; column < 3; column++ {
			for row := 0; row < 3; row++ {
				matrix[column*4+row] = 0
				if column == row {
					matrix[column*4+row] = 1
				}
			}
		}
	} else if kind != 0 {
		for column := 0; column < 3; column++ {
			offset := column * 4
			length := nativeNodeLength([3]float32{matrix[offset], matrix[offset+1], matrix[offset+2]})
			if kind == 2 {
				if length == 0 && domain != ClassicNodeGameArithmetic {
					return fmt.Errorf("原 DontInheritScale 列长为零，查看器不能安全归一")
				}
				reciprocal := float32(1 / length)
				for row := 0; row < 3; row++ {
					matrix[offset+row] = nativeNodeMul(matrix[offset+row], reciprocal)
				}
			} else {
				for row := 0; row < 3; row++ {
					matrix[offset+row] = 0
					if row == column {
						matrix[offset+row] = length
					}
				}
			}
		}
	}
	if flags&1 != 0 {
		matrix[12], matrix[13], matrix[14] = 0, 0, 0
	}
	return nil
}

// NativeNodeRoot 对应原列基抽取，零长列仅在后续需要归一时报告查看器安全诊断。
func NativeNodeRoot(world [16]float64) (NativeNodeRootState, error) {
	root, err := nativeNodePrepareRoot(world)
	if err != nil {
		return NativeNodeRootState{}, err
	}
	return NativeNodeRootState{World: nativeNodeExport(root.world), Basis: nativeNodeExport(root.basis), Scale: root.scale, Translation: root.translation}, nil
}

// 私有层级执行器只保原生float32列基，公开入口仍返回原float64载体。
type nativeNodePreparedRoot struct {
	world, basis       nativeNodeMatrix
	scale, translation [3]float32
}

func nativeNodePrepareRoot(world [16]float64) (nativeNodePreparedRoot, error) {
	matrix, err := nativeNodeReadMatrix(world)
	if err != nil {
		return nativeNodePreparedRoot{}, err
	}
	basis := nativeNodeIdentity()
	result := nativeNodePreparedRoot{world: matrix}
	for column := 0; column < 3; column++ {
		offset := column * 4
		length := nativeNodeLength([3]float32{matrix[offset], matrix[offset+1], matrix[offset+2]})
		if !nativeNodeFinite(length) {
			return nativeNodePreparedRoot{}, fmt.Errorf("节点根列长超过有限 float32 范围")
		}
		result.scale[column] = length
		for row := 0; row < 3; row++ {
			basis[offset+row] = matrix[offset+row]
			if length != 0 {
				basis[offset+row] = float32(matrix[offset+row] / length)
			}
		}
		result.translation[column] = matrix[12+column]
	}
	result.basis = basis
	return result, nil
}

func nativeNodeRestore(matrix nativeNodeMatrix, root NativeNodeRootState, kind uint32) (nativeNodeMatrix, error) {
	return nativeNodeRestorePrepared(matrix, root, kind, nil, ClassicNodeLegacy)
}

func nativeNodeRestorePrepared(matrix nativeNodeMatrix, root NativeNodeRootState, kind uint32, preparedBasis *nativeNodeMatrix, domain ClassicNodeDomain) (nativeNodeMatrix, error) {
	if err := nativeNodeReset(&matrix, kind, domain); err != nil {
		return matrix, err
	}
	if kind&2 != 0 {
		nativeNodeScale(&matrix, root.Scale)
	}
	if kind&4 != 0 {
		var basis nativeNodeMatrix
		if preparedBasis != nil {
			basis = *preparedBasis
		} else {
			var err error
			basis, err = nativeNodeReadMatrix(root.Basis)
			if err != nil {
				return matrix, err
			}
		}
		matrix = nativeNodeMultiply(matrix, basis)
	}
	return matrix, nil
}

func nativeNodeQuaternion(q [4]float32) nativeNodeMatrix {
	x, y, z, w := q[0], q[1], q[2], q[3]
	matrix := nativeNodeIdentity()
	matrix[0] = nativeNodeSub(1, nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(y, y), nativeNodeMul(z, z))))
	matrix[1] = nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(x, y), nativeNodeMul(w, z)))
	matrix[2] = nativeNodeMul(2, nativeNodeSub(nativeNodeMul(x, z), nativeNodeMul(w, y)))
	matrix[4] = nativeNodeMul(2, nativeNodeSub(nativeNodeMul(x, y), nativeNodeMul(w, z)))
	matrix[5] = nativeNodeSub(1, nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(x, x), nativeNodeMul(z, z))))
	matrix[6] = nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(y, z), nativeNodeMul(w, x)))
	matrix[8] = nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(x, z), nativeNodeMul(w, y)))
	matrix[9] = nativeNodeMul(2, nativeNodeSub(nativeNodeMul(y, z), nativeNodeMul(w, x)))
	matrix[10] = nativeNodeSub(1, nativeNodeMul(2, nativeNodeAdd(nativeNodeMul(x, x), nativeNodeMul(y, y))))
	return matrix
}

func nativeNodeUnit(vector [3]float32, domain ClassicNodeDomain) ([3]float32, error) {
	length := nativeNodeLength(vector)
	if length == 0 && domain != ClassicNodeGameArithmetic {
		return vector, fmt.Errorf("原公告板朝向或锁定列为零，查看器不能安全归一")
	}
	reciprocal := float32(1 / length)
	for i := range vector {
		vector[i] = nativeNodeMul(vector[i], reciprocal)
	}
	return vector, nil
}

func nativeNodeCross(a, b [3]float32) [3]float32 {
	return [3]float32{
		nativeNodeSub(nativeNodeMul(a[1], b[2]), nativeNodeMul(a[2], b[1])),
		nativeNodeSub(nativeNodeMul(a[2], b[0]), nativeNodeMul(a[0], b[2])),
		nativeNodeSub(nativeNodeMul(a[0], b[1]), nativeNodeMul(a[1], b[0])),
	}
}

func nativeNodeBillboard(oriented nativeNodeMatrix, flags uint32, direction [3]float64, domain ClassicNodeDomain) (nativeNodeMatrix, error) {
	if domain == ClassicNodeGameArithmetic && billboardKind(flags) == 0x40 {
		// 77EA10的两组零长归一与780070实参形成两NaN列及001列；不承诺原机payload。
		basis := nativeNodeIdentity()
		nan := float32(math.NaN())
		for row := 0; row < 3; row++ {
			basis[row], basis[4+row] = nan, nan
		}
		_ = nativeNodeReset(&oriented, 4, domain)
		return nativeNodeMultiply(oriented, basis), nil
	}
	facing := [3]float32{-float32(direction[0]), -float32(direction[1]), -float32(direction[2])}
	var err error
	if domain != ClassicNodeGameArithmetic {
		facing, err = nativeNodeUnit(facing, domain)
		if err != nil {
			return oriented, err
		}
	}
	var x, y, z [3]float32
	if flags&8 != 0 {
		x = facing
		if domain == ClassicNodeGameArithmetic {
			// C9D0只归一垂轴xy，z先写0且不参加乘回；首轴直接复制负ref。
			perp := [3]float32{-x[1], x[0], 0}
			reciprocal := float32(1 / nativeNodeLength(perp))
			y = [3]float32{nativeNodeMul(perp[0], reciprocal), nativeNodeMul(perp[1], reciprocal), 0}
		} else {
			y, err = nativeNodeUnit([3]float32{-x[1], x[0], 0}, domain)
		}
		z = nativeNodeCross(x, y)
	} else if flags&0x30 != 0 {
		offset := 4
		if flags&0x10 != 0 {
			offset = 0
		}
		u, unitErr := nativeNodeUnit([3]float32{oriented[offset], oriented[offset+1], oriented[offset+2]}, domain)
		if unitErr != nil {
			return oriented, unitErr
		}
		v, unitErr := nativeNodeUnit(nativeNodeCross(facing, u), domain)
		if unitErr != nil {
			return oriented, unitErr
		}
		w := nativeNodeCross(u, v)
		x, y, z = w, u, v
		if offset == 0 {
			x, y = u, w
		}
	} else {
		x, err = nativeNodeUnit([3]float32{facing[0], facing[1], 0}, domain)
		y, z = [3]float32{-x[1], x[0], 0}, [3]float32{0, 0, 1}
	}
	if err != nil {
		return oriented, err
	}
	basis := nativeNodeIdentity()
	for row := 0; row < 3; row++ {
		basis[row], basis[4+row], basis[8+row] = x[row], y[row], z[row]
	}
	if err := nativeNodeReset(&oriented, 4, domain); err != nil {
		return oriented, err
	}
	return nativeNodeMultiply(oriented, basis), nil
}

func nativeNodeCameraAnchored(parent nativeNodeMatrix, pivot, parentPivot [3]float32, context NativeNodeContext) (nativeNodeMatrix, error) {
	return nativeNodeCameraAnchoredPrepared(parent, pivot, parentPivot, context, nil)
}

func nativeNodeCameraAnchoredPrepared(parent nativeNodeMatrix, pivot, parentPivot [3]float32, context NativeNodeContext, preparedBasis *nativeNodeMatrix) (nativeNodeMatrix, error) {
	if context.CameraPosition == nil {
		return parent, fmt.Errorf("CameraAnchored 缺少实际相机位置")
	}
	var delta, radial [3]float32
	for i := range delta {
		delta[i] = nativeNodeSub(float32(context.CameraPosition[i]), parentPivot[i])
		radial[i] = nativeNodeSub(parentPivot[i], pivot[i])
	}
	distance, radius := nativeNodeLength(delta), nativeNodeLength(radial)
	if distance == 0 {
		return parent, fmt.Errorf("CameraAnchored 相机与父 pivot 重合，查看器不能安全归一")
	}
	reciprocal := float32(1 / distance)
	var shift [3]float32
	for i := range shift {
		anchor := nativeNodeAdd(nativeNodeMul(nativeNodeMul(delta[i], reciprocal), radius), parentPivot[i])
		shift[i] = nativeNodeSub(anchor, pivot[i])
	}
	matrix, err := nativeNodeRestorePrepared(parent, context.Root, 6, preparedBasis, ClassicNodeLegacy)
	if err == nil {
		nativeNodeTranslate(&matrix, shift)
	}
	return matrix, err
}

// NativeResetNodeMatrix 提供原 reset 的独立数值入口，不修改调用方矩阵。
func NativeResetNodeMatrix(source [16]float64, flags uint32) ([16]float64, error) {
	matrix, err := nativeNodeReadMatrix(source)
	if err == nil {
		err = nativeNodeReset(&matrix, flags, ClassicNodeLegacy)
	}
	if err == nil && !nativeNodeFinite(matrix[:]...) {
		err = fmt.Errorf("原节点 reset 超过有限 float32 范围")
	}
	if err != nil {
		return [16]float64{}, err
	}
	return nativeNodeExport(matrix), err
}

// NativeCameraAnchoredStack 提供原相机准备阶段；完整节点仍由 NativeNodeTransform 接后续 TRS。
func NativeCameraAnchoredStack(parent [16]float64, pivot, parentPivot [3]float32, context NativeNodeContext) ([16]float64, error) {
	matrix, err := nativeNodeReadMatrix(parent)
	if err == nil {
		matrix, err = nativeNodeCameraAnchored(matrix, pivot, parentPivot, context)
	}
	if err == nil && !nativeNodeFinite(matrix[:]...) {
		err = fmt.Errorf("原相机准备矩阵超过有限 float32 范围")
	}
	if err != nil {
		return [16]float64{}, err
	}
	return nativeNodeExport(matrix), err
}

// NativeNodeTransform 保留三个原调用阶段的 float32 舍入和公告板优先序。
// stack 含 pivot，world 在相同列基下追加 -pivot；调用方不得再乘一次实例矩阵。
func NativeNodeTransform(parent [16]float64, pivot, parentPivot, translation, scaling [3]float32, rotation [4]float32, flags uint32, context NativeNodeContext) (stack, world [16]float64, err error) {
	matrix, err := nativeNodeReadMatrix(parent)
	if err != nil {
		return stack, world, err
	}
	preparedStack, preparedWorld, err := nativeNodeTransformPrepared(matrix, pivot, parentPivot, translation, scaling, rotation, flags, context, nil, nil)
	if err != nil {
		return stack, world, err
	}
	return nativeNodeExport(preparedStack), nativeNodeExport(preparedWorld), nil
}

// 内部父矩阵来自已验证根或上一节点的有限仿射输出，不反复导出并重新解析。
// 原输入/CameraAnchored/reset/旋转/公告板/缩放/末尾有限诊断顺序保持。
func nativeNodeTransformPrepared(matrix nativeNodeMatrix, pivot, parentPivot, translation, scaling [3]float32, rotation [4]float32, flags uint32, context NativeNodeContext, preparedBasis, preparedRotation *nativeNodeMatrix) (stack, world nativeNodeMatrix, err error) {
	return nativeNodeTransformPreparedForNodeDomain(matrix, pivot, parentPivot, translation, scaling, rotation, flags, context, preparedBasis, preparedRotation, ClassicNodeLegacy, true)
}

func nativeNodeTransformPreparedForNodeDomain(matrix nativeNodeMatrix, pivot, parentPivot, translation, scaling [3]float32, rotation [4]float32, flags uint32, context NativeNodeContext, preparedBasis, preparedRotation *nativeNodeMatrix, domain ClassicNodeDomain, rotationWrite bool) (stack, world nativeNodeMatrix, err error) {
	for ordinal, values := range [][]float32{pivot[:], parentPivot[:], translation[:], scaling[:], rotation[:], context.Root.Scale[:], context.Root.Translation[:]} {
		if domain == ClassicNodeGameArithmetic && (ordinal == 2 || ordinal == 3 || ordinal == 4) {
			continue
		}
		if !nativeNodeFinite(values...) {
			return stack, world, fmt.Errorf("节点变换输入超过有限 float32 范围")
		}
	}
	if flags&0x80 != 0 {
		matrix, err = nativeNodeCameraAnchoredPrepared(matrix, pivot, parentPivot, context, preparedBasis)
		if err != nil {
			return stack, world, err
		}
	}
	var shift [3]float32
	for i := range shift {
		shift[i] = nativeNodeAdd(nativeNodeSub(pivot[i], parentPivot[i]), translation[i])
	}
	if flags&1 != 0 {
		_ = nativeNodeReset(&matrix, 1, domain)
		nativeNodeTranslate(&matrix, context.Root.Translation)
		kind := flags & 6
		if kind != 0 {
			matrix, err = nativeNodeRestorePrepared(matrix, context.Root, kind, preparedBasis, domain)
			if err != nil {
				return stack, world, err
			}
		}
		for i := range shift {
			shift[i] = nativeNodeAdd(pivot[i], translation[i])
		}
	}
	nativeNodeTranslate(&matrix, shift)
	rotate := func() error {
		if flags&7 == 4 {
			var restoreErr error
			matrix, restoreErr = nativeNodeRestorePrepared(matrix, context.Root, 4, preparedBasis, domain)
			if restoreErr != nil {
				return restoreErr
			}
		}
		// 77B560先独立restore，再由77AE30的本次返回门决定是否调用1AAC70。
		if domain == ClassicNodeGameArithmetic && !rotationWrite {
			return nil
		}
		rotationMatrix := nativeNodeMatrix{}
		if preparedRotation != nil {
			rotationMatrix = *preparedRotation
		} else {
			rotationMatrix = nativeNodeQuaternion(rotation)
		}
		// 三条内部caller的Game KGRT来自已编译finite键；公开薄入口仍为Legacy。
		matrix = nativeNodeMultiply(matrix, rotationMatrix)
		return nil
	}
	if flags&8 != 0 {
		matrix, err = nativeNodeBillboard(matrix, flags, context.CameraDirection, domain)
		if err == nil {
			err = rotate()
		}
	} else {
		err = rotate()
		if err == nil && flags&0x70 != 0 {
			matrix, err = nativeNodeBillboard(matrix, flags, context.CameraDirection, domain)
		}
	}
	if err != nil {
		return stack, world, err
	}
	if flags&3 == 2 {
		kind := uint32(2)
		if flags&4 != 0 {
			kind = 6
		}
		matrix, err = nativeNodeRestorePrepared(matrix, context.Root, kind, preparedBasis, domain)
		if err != nil {
			return stack, world, err
		}
	}
	if domain == ClassicNodeGameArithmetic {
		for column := 0; column < 3; column++ {
			for row := 0; row < 3; row++ {
				i := column*4 + row
				if column == 1 && row > 0 {
					matrix[i] = nativeNodeMul(scaling[column], matrix[i])
				} else {
					matrix[i] = nativeNodeMul(matrix[i], scaling[column])
				}
			}
		}
	} else {
		nativeNodeScale(&matrix, scaling)
	}
	worldMatrix := matrix
	nativeNodeTranslate(&worldMatrix, [3]float32{-pivot[0], -pivot[1], -pivot[2]})
	if domain != ClassicNodeGameArithmetic && (!nativeNodeFinite(matrix[:]...) || !nativeNodeFinite(worldMatrix[:]...)) {
		return stack, world, fmt.Errorf("原节点变换超过有限 float32 范围")
	}
	return matrix, worldMatrix, nil
}
