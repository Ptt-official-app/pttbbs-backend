package dbcs

import (
	"math/rand/v2"
	"runtime"
	"strconv"
	"testing"

	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/stretchr/testify/assert"
)

// assertMonotoneAlignment checks that edInfos cover every new / orig comment exactly once in order,
// and that same only pairs equal MD5s. It returns the number of same.
func assertMonotoneAlignment(t *testing.T, edInfos []*EDInfo, newComments []*schema.Comment, origComments []*schema.CommentMD5) (nSame int) {
	t.Helper()

	idxNew, idxOrig := 0, 0
	for _, each := range edInfos {
		switch each.Op {
		case ED_OP_ADD:
			if !assert.Less(t, idxNew, len(newComments)) || !assert.Same(t, newComments[idxNew], each.NewComment) {
				return nSame
			}
			idxNew++
		case ED_OP_DELETE:
			if !assert.Less(t, idxOrig, len(origComments)) || !assert.Same(t, origComments[idxOrig], each.OrigComment) {
				return nSame
			}
			idxOrig++
		case ED_OP_SAME:
			if !assert.Less(t, idxNew, len(newComments)) || !assert.Less(t, idxOrig, len(origComments)) {
				return nSame
			}
			if !assert.Same(t, newComments[idxNew], each.NewComment) || !assert.Same(t, origComments[idxOrig], each.OrigComment) {
				return nSame
			}
			assert.Equal(t, each.NewComment.MD5, each.OrigComment.MD5)
			idxNew++
			idxOrig++
			nSame++
		}
	}
	assert.Equal(t, len(newComments), idxNew)
	assert.Equal(t, len(origComments), idxOrig)

	return nSame
}

// Test_calcEDInfos_largeEditedFirstComment: editing the first comment of a long thread must not allocate an O(N*M) matrix,
// and the rest of the comments must still be paired.
func Test_calcEDInfos_largeEditedFirstComment(t *testing.T) {
	const nComments = 10000

	newComments := make([]*schema.Comment, nComments)
	origComments := make([]*schema.CommentMD5, nComments)
	for idx := range origComments {
		md5 := strconv.Itoa(idx)
		newComments[idx] = &schema.Comment{MD5: md5}
		origComments[idx] = &schema.CommentMD5{MD5: md5, SortTime: 1}
	}
	newComments[0] = &schema.Comment{MD5: "edited"}

	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	edInfos := calcEDInfos(newComments, origComments)
	runtime.ReadMemStats(&after)

	// the full matrix would need about nComments*nComments*4 = 400MB.
	assert.Less(t, after.TotalAlloc-before.TotalAlloc, uint64(32<<20))
	assert.Equal(t, nComments-1, assertMonotoneAlignment(t, edInfos, newComments, origComments))
}

// Test_appendLinearSpaceEDInfos_sameEditDistanceAsFullDP: the linear-space path must find as many same as the full DP.
func Test_appendLinearSpaceEDInfos_sameEditDistanceAsFullDP(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 20000 {
		nNew, nOrig := 1+r.IntN(9), 1+r.IntN(9)
		nAlphabet := 1 + r.IntN(4) // a small alphabet: many ties and repeated MD5s.
		newComments := make([]*schema.Comment, nNew)
		origComments := make([]*schema.CommentMD5, nOrig)
		for idx := range newComments {
			newComments[idx] = &schema.Comment{MD5: strconv.Itoa(r.IntN(nAlphabet))}
		}
		for idx := range origComments {
			origComments[idx] = &schema.CommentMD5{MD5: strconv.Itoa(r.IntN(nAlphabet)), SortTime: 1}
		}

		scoreMat := calcEditDistance(newComments, origComments)
		expectedNSame := (nNew + nOrig - int(scoreMat[nNew][nOrig])) / 2

		got := appendLinearSpaceEDInfos(nil, newComments, origComments)

		if !assert.Equal(t, expectedNSame, assertMonotoneAlignment(t, got, newComments, origComments), "new: %v orig: %v", newComments, origComments) {
			return
		}
	}
}
