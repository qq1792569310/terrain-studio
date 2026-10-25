package app

import "terrainstudiokaijuv3/internal/sceneimport"

func EditorProfileIDs() []string { return sceneimport.EditorProfileIDs() }

func ValidEditorProfileID(id string) bool {
	for _, registered := range sceneimport.EditorProfileIDs() {
		if id == registered {
			return true
		}
	}
	return false
}
