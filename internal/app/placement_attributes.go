package app

import (
	"fmt"

	"terrainstudiokaijuv3/internal/editdoc"
	"terrainstudiokaijuv3/internal/sceneimport"
)

// 省略意图在作者指纹前消费；解析后的默认值与同值显式命令共用既有重放规则。
func resolvePlacementAdds(edit *editdoc.Edit, prepared *sceneimport.Prepared) error {
	for index := range edit.Add {
		value := &edit.Add[index]
		profile, ok := prepared.FindProfile(value.TypeID, value.Variation)
		if !ok || !profile.Editable {
			return fmt.Errorf("%s/%d不是已准备的可编辑普通模型", value.TypeID, value.Variation)
		}
		if value.UseDefaultFlags {
			value.Flags = profile.Flags
		}
		if value.UseDefaultLife {
			value.Life = profile.Life
		}
		value.UseDefaultFlags, value.UseDefaultLife = false, false
		if value.Flags > 7 {
			return fmt.Errorf("%w：新对象Flags只允许0..7", editdoc.ErrInvalidEdit)
		}
		if value.Life != profile.Life {
			return fmt.Errorf("%s/%d的新对象Life须等于已准备profile默认值", value.TypeID, value.Variation)
		}
	}
	return nil
}
