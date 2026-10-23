package app

import "terrainstudiokaijuv3/internal/render"

// 水观察只携0/1普通类型小状态；Accepted/Prepared均不冒实际present。
type WaterSnapshot struct {
	Present           bool
	CatalogHash       render.AssetKey
	Deformation       render.WaterDeformationMode
	ReadySampleSerial uint64
	Types             []WaterTypeSnapshot
	Error             string
}
type WaterTypeSnapshot struct {
	TypeIndex          uint32
	RowID              string
	Accepted, Prepared render.WaterPhaseState
}
