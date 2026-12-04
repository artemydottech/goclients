package app

import "testing"

func TestContractKeepExistingTagsAfterNullTagList(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, nil)
}

func TestContractKeepExistingTagsAfterScalarTagList(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, "vip")
}

func TestContractKeepExistingTagsAfterNumericTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{123})
}

func TestContractKeepExistingTagsAfterNullTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{nil})
}

func TestContractKeepExistingTagsAfterEmptyTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{""})
}

func TestContractKeepExistingTagsAfterUnicodeBlankTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{" "})
}

func TestContractKeepExistingTagsAfterNulInTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{"vip\u0000tag"})
}

func TestContractKeepExistingTagsAfterNewlineInTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{"vip\ntag"})
}

func TestContractKeepExistingTagsAfterTabInTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{"vip\ttag"})
}

func TestContractKeepExistingTagsAfterDelInTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{"viptag"})
}

func TestContractKeepExistingTagsAfterOversizedEmojiTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{contractText("😀", 33)})
}

func TestContractKeepExistingTagsAfterOversizedCyrillicTag(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{contractText("я", 33)})
}

func TestContractKeepExistingTagsAfterExcessiveTagCount(t *testing.T) {
	t.Parallel()
	assertTagsRejected(t, []any{"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15", "16", "17", "18", "19", "20"})
}
