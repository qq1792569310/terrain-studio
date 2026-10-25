package special

import (
	"fmt"
	"terrainstudiokaijuv3/internal/war3/water"
)

type Key [32]byte
type FourCC [4]byte
type Identity struct {
	DocumentID         string
	W3ESHA, DOOTailSHA Key
	Width, Height      uint32
}
type HeightInput struct {
	Value     float32
	SourceKey Key
}
type HeightInfo struct {
	Key, SourceKey Key
	ValueBits      uint32
	MaxLayer       int32
}
type HeightDefinition struct {
	info   HeightInfo
	ground *water.GroundDefinition
}
type RawRecord struct {
	TypeID    FourCC
	DiskValue uint32
	X, Y      int32
}
type FootprintKind uint8

const (
	PathTexNone FootprintKind = iota + 1
	PathTexImage
)

type FootprintInput struct {
	Kind                       FootprintKind
	FieldSourceKey             Key
	ImageSourceKey, EncodedSHA Key
	Width, Height              uint32
	RGBA                       []byte
}
type Limits struct{ MaxRecords, MaxImagePixels, MaxValidationPoints, MaxOwnedBytes uint64 }
type Input struct {
	Identity         Identity
	CapturedRevision uint64
	Points           [][7]byte
	Height           *HeightDefinition
	Records          []RawRecord
	Footprints       []FootprintInput
	Limits           Limits
	Native           *water.NativePointView
	validationOnly   bool
}
type Cost struct{ OwnedBytes, ImagePixels, ValidationPoints uint64 }
type RawState uint8

const (
	NoRuntimePathTexNone RawState = iota + 1
	NoRuntimeBounds
	NoRuntimeHeight
	RuntimeActive
)

type Range struct{ X0, Y0, X1, Y1 int32 }
type RawInfo struct {
	Ordinal                                    uint32
	Record                                     RawRecord
	State                                      RawState
	FootprintKind                              FootprintKind
	Width, Height                              uint32
	FieldSourceKey, ImageSourceKey, EncodedSHA Key
	Range                                      Range
	HasOriginLayer                             bool
	OriginLayer                                uint8
	RuntimeIndex                               uint32
	DiagnosticCount                            uint32
}
type RuntimeInfo struct {
	Index, RawOrdinal uint32
	TypeID            FourCC
	Variation         uint32
	X, Y              int32
	Width, Height     uint32
	Range             Range
	OriginLayer       uint8
}
type Diagnostic struct {
	RawOrdinal    uint32
	X, Y          int32
	Alpha         uint8
	ReturnedDelta int32
}
type Info struct {
	Key                                     Key
	Identity                                Identity
	Height                                  HeightInfo
	CapturedRevision                        uint64
	RawCount, RuntimeCount, DiagnosticCount uint32
	Cost                                    Cost
}
type ErrorCode uint8

const (
	InvalidInput ErrorCode = iota + 1
	IdentityMismatch
	MissingResource
	MalformedResource
	CapacityExceeded
)

type Error struct {
	Code       ErrorCode
	Stage      string
	RawOrdinal uint32
	Cause      error
}

func (e *Error) Error() string {
	if e == nil {
		return "special: 空错误"
	}
	return fmt.Sprintf("special %s/%d（原序%d）: %v", e.Stage, e.Code, e.RawOrdinal, e.Cause)
}
func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}
func fail(code ErrorCode, stage string, ordinal uint32, message string) error {
	return &Error{Code: code, Stage: stage, RawOrdinal: ordinal, Cause: fmt.Errorf("%s", message)}
}

type imageIdentity struct {
	encoded       Key
	width, height uint32
}
type imagePage struct {
	identity imageIdentity
	rgba     []byte
}
type Definition struct {
	info              Info
	height            *HeightDefinition
	raw               []RawInfo
	runtime           []RuntimeInfo
	diagnostics       []Diagnostic
	images            []imagePage
	runtimeImage      []uint32
	coverage          map[uint64]uint32
	types             []FourCC
	universe          *ResourceUniverse
	handles           []Handle
	nextHandle        uint32
	authorKey         Key
	candidateUniverse *ResourceUniverse
	inactiveRawCount  uint32
	provenance        *Definition
}

// Handle与runtime下标、原raw ordinal分域；swap不改变逻辑身份。
type Handle struct{ Slot, Generation uint32 }
type ModelRule struct {
	TypeID                         FourCC
	File                           string
	NumVar                         int32
	FileSourceKey, NumVarSourceKey Key
}

func (d *Definition) Info() Info {
	if d == nil {
		return Info{}
	}
	return d.info
}
func (d *Definition) ValidateBinding(id Identity) error {
	if d == nil || d.info.Identity != id {
		return fail(IdentityMismatch, "binding", 0, "文档、原W3E/DOO尾或尺寸不符")
	}
	return nil
}
func (d *Definition) Raw(n uint32) (RawInfo, error) {
	if d == nil || uint64(n) >= uint64(len(d.raw)) {
		return RawInfo{}, fail(InvalidInput, "raw", n, "原序越界")
	}
	return d.raw[n], nil
}
func (d *Definition) Runtime(n uint32) (RuntimeInfo, error) {
	if d == nil || uint64(n) >= uint64(len(d.runtime)) {
		return RuntimeInfo{}, fail(InvalidInput, "runtime", n, "runtime索引越界")
	}
	return d.runtime[n], nil
}
func (d *Definition) Diagnostic(n uint32) (Diagnostic, error) {
	if d == nil || uint64(n) >= uint64(len(d.diagnostics)) {
		return Diagnostic{}, fail(InvalidInput, "diagnostic", n, "诊断索引越界")
	}
	return d.diagnostics[n], nil
}
func (d *Definition) ActiveTypes() []FourCC {
	if d == nil {
		return nil
	}
	return append([]FourCC(nil), d.types...)
}
