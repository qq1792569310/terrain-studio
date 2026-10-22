package pathidentity

// DirectoryContains 核实用户路径是否位于调用者自有的专用目录中。
// Windows跨命名域时只会有界读取该专用目录树；身份不明返回错误，不授予删除权限。
func DirectoryContains(root, target string) (bool, error) {
	canonicalRoot, err := Canonical(root)
	if err != nil {
		return false, err
	}
	canonicalTarget, err := Canonical(target)
	if err != nil {
		return false, err
	}
	return directoryContainsCanonical(canonicalRoot, canonicalTarget)
}
