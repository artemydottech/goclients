package app

import "testing"

func TestContractKeepExistingTagsAfterNullTagList(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, nil)
}
