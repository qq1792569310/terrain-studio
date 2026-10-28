package mdx

import (
	"fmt"
	"maps"
	"reflect"
)

// 解析字段或原生轨道编译合同改变时必须更新；缓存不能只凭正文SHA复用旧解释。
const SourceAssetParseABI uint32 = 2

// SourceAsset只保解析完成的私有图；公开方法不返回缓存内的Model、切片或轨道指针。
type SourceAsset struct {
	model       *Model
	bytes       int64
	sourceBytes int64
}

// 分派来自实际读取器，不能按文件魔数或请求扩展名重新猜测MDX/MDL。
func ParseSourceAsset(data []byte, format string) (*SourceAsset, error) {
	var model *Model
	var err error
	switch format {
	case "MDX":
		model, err = ParseSource(data)
	case "MDL":
		model, err = ParseMDLSource(data)
	default:
		return nil, fmt.Errorf("mdx: 不可变源资产分派无效：%s", format)
	}
	if err != nil {
		return nil, err
	}
	// 文本词法得到的不可变字符串可能引用较大的源字符串；额外计入完整源长避免少计。
	charge := int64(len(data))
	return &SourceAsset{model: model, bytes: charge + sourceAssetRetainedBytes(reflect.ValueOf(model), make(map[sourceAssetVisit]bool)), sourceBytes: charge}, nil
}

// RetainedBytes是有界缓存的保守计费，不是进程WorkingSet或物理显存。
func (asset *SourceAsset) RetainedBytes() int64 {
	if asset == nil {
		return 0
	}
	return asset.bytes
}

// Snapshot仅供已有可写消费者；编辑快路应继续复用不可变派生数据，不能全图调用此方法。
// 返回的逻辑图字节与缓存保留字节分域计量；不可变字符串/错误值继续保原标识。
func (asset *SourceAsset) Snapshot() (*Model, int64) {
	if asset == nil || asset.model == nil {
		return nil, 0
	}
	copy := (&sourceAssetCloner{seen: make(map[sourceAssetVisit]reflect.Value)}).clone(reflect.ValueOf(asset.model)).Interface().(*Model)
	return copy, asset.sourceBytes + sourceAssetRetainedBytes(reflect.ValueOf(copy), make(map[sourceAssetVisit]bool))
}

type sourceAssetVisit struct {
	typeOf  reflect.Type
	address uintptr
	length  int
}

type sourceAssetCloner struct {
	seen map[sourceAssetVisit]reflect.Value
}

func sourceAssetFlat(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Float32, reflect.Float64:
		return true
	case reflect.Array:
		return sourceAssetFlat(t.Elem())
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if !sourceAssetFlat(t.Field(i).Type) {
				return false
			}
		}
		return true
	}
	return false
}

func (c *sourceAssetCloner) clone(source reflect.Value) reflect.Value {
	switch source.Kind() {
	case reflect.Pointer:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		key := sourceAssetVisit{typeOf: source.Type(), address: source.Pointer()}
		if existing, ok := c.seen[key]; ok {
			return existing
		}
		result := reflect.New(source.Type().Elem())
		c.seen[key] = result
		result.Elem().Set(c.clone(source.Elem()))
		if source.Type() == reflect.TypeFor[*Track]() {
			from, to := source.Interface().(*Track), result.Interface().(*Track)
			to.nativeWindows = c.clone(reflect.ValueOf(from.nativeWindows)).Interface().([]TrackWindow)
			to.nativeKeys = c.clone(reflect.ValueOf(from.nativeKeys)).Interface().([]TrackKey)
		}
		if source.Type() == reflect.TypeFor[*Model]() {
			from, to := source.Interface().(*Model), result.Interface().(*Model)
			to.legacyEffectDeclared = maps.Clone(from.legacyEffectDeclared)
			to.legacyEffectErrors = maps.Clone(from.legacyEffectErrors)
		}
		return result
	case reflect.Slice:
		if source.IsNil() {
			return reflect.Zero(source.Type())
		}
		key := sourceAssetVisit{typeOf: source.Type(), address: source.Pointer(), length: source.Len()}
		if existing, ok := c.seen[key]; ok {
			return existing
		}
		result := reflect.MakeSlice(source.Type(), source.Len(), source.Len())
		c.seen[key] = result
		if sourceAssetFlat(source.Type().Elem()) {
			reflect.Copy(result, source)
		} else {
			for i := 0; i < source.Len(); i++ {
				result.Index(i).Set(c.clone(source.Index(i)))
			}
		}
		return result
	case reflect.Struct:
		result := reflect.New(source.Type()).Elem()
		result.Set(source)
		for i := 0; i < source.NumField(); i++ {
			// 非导出的可变图只有Model的声明map和Track的编译切片，在上方显式复制。
			if source.Type().Field(i).PkgPath == "" {
				result.Field(i).Set(c.clone(source.Field(i)))
			}
		}
		return result
	case reflect.Array:
		if sourceAssetFlat(source.Type()) {
			return source
		}
		result := reflect.New(source.Type()).Elem()
		for i := 0; i < source.Len(); i++ {
			result.Index(i).Set(c.clone(source.Index(i)))
		}
		return result
	default:
		return source
	}
}

func sourceAssetRetainedBytes(value reflect.Value, seen map[sourceAssetVisit]bool) int64 {
	if !value.IsValid() {
		return 0
	}
	switch value.Kind() {
	case reflect.Pointer:
		if value.IsNil() {
			return 0
		}
		key := sourceAssetVisit{typeOf: value.Type(), address: value.Pointer()}
		if seen[key] {
			return 0
		}
		seen[key] = true
		return int64(value.Type().Elem().Size()) + sourceAssetRetainedBytes(value.Elem(), seen)
	case reflect.Slice:
		if value.IsNil() {
			return 0
		}
		key := sourceAssetVisit{typeOf: value.Type(), address: value.Pointer(), length: value.Cap()}
		if seen[key] {
			return 0
		}
		seen[key] = true
		charge := int64(value.Cap()) * int64(value.Type().Elem().Size())
		if !sourceAssetFlat(value.Type().Elem()) {
			for i := 0; i < value.Len(); i++ {
				charge += sourceAssetRetainedBytes(value.Index(i), seen)
			}
		}
		return charge
	case reflect.Struct, reflect.Array:
		var charge int64
		count := value.Len
		at := value.Index
		if value.Kind() == reflect.Struct {
			count, at = value.NumField, value.Field
		}
		for i := 0; i < count(); i++ {
			charge += sourceAssetRetainedBytes(at(i), seen)
		}
		return charge
	case reflect.String:
		return int64(value.Len())
	case reflect.Map:
		if value.IsNil() {
			return 0
		}
		// 私有声明表很小；含桶/接口及错误文本的保守上界，避免只计payload漏掉常驻表头。
		charge := int64(64 + value.Len()*128)
		it := value.MapRange()
		for it.Next() {
			charge += sourceAssetRetainedBytes(it.Key(), seen) + sourceAssetRetainedBytes(it.Value(), seen)
		}
		return charge
	case reflect.Interface:
		if value.IsNil() {
			return 0
		}
		return sourceAssetRetainedBytes(value.Elem(), seen)
	}
	return 0
}
