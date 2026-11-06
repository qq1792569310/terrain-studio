package special

func (d *Definition) checkMutation() error {
	if d == nil || d.universe == nil {
		return fail(MissingResource, "mutation", 0, "缺运行universe")
	}
	return nil
}
