package gitx

import "fmt"

func ProposalRef(id string) string  { return "refs/acn/proposals/" + id }
func ArtifactRef(id string) string  { return "refs/acn/artifacts/" + id }
func RejectedRef(id string) string  { return "refs/acn/rejected/" + id }
func HeadTag(height int64) string   { return fmt.Sprintf("acn-head-%d", height) }
