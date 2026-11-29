package api

import (
	"reflect"
	"testing"

	"github.com/Ptt-official-app/go-pttbbs/bbs"
	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_simplifyEachRunes(t *testing.T) {
	setupTest()
	defer teardownTest()

	runes0 := []*types.Rune{
		{Utf8: "這是測試0", Color0: types.DefaultColor, Color1: types.DefaultColor},
		{Utf8: "這是測試1", Color0: types.DefaultColor, Color1: types.DefaultColor},
		{Utf8: "這是測試2", Color0: types.Color{Foreground: types.COLOR_FOREGROUND_CYAN, Background: types.COLOR_BACKGROUND_BLACK}, Color1: types.DefaultColor},
	}

	ret0 := []*types.Rune{
		{Utf8: "這是測試0這是測試1", Color0: types.DefaultColor, Color1: types.DefaultColor},
		{Utf8: "這是測試2", Color0: types.Color{Foreground: types.COLOR_FOREGROUND_CYAN, Background: types.COLOR_BACKGROUND_BLACK}, Color1: types.DefaultColor},
	}

	type args struct {
		runes []*types.Rune
	}
	tests := []struct {
		name    string
		args    args
		wantRet []*types.Rune
	}{
		// TODO: Add test cases.
		{
			args:    args{runes: runes0},
			wantRet: ret0,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if gotRet := simplifyEachRunes(tt.args.runes); !reflect.DeepEqual(gotRet, tt.wantRet) {
				t.Errorf("simplifyEachRunes() = %v, want %v", gotRet, tt.wantRet)
			}
		})
	}
}

func TestTryGetArticleContentInfo_returnsStoredContentWhileArticleIsLocked(t *testing.T) {
	setupTest()
	defer teardownTest()

	_, _ = DeserializeUserDetailAndUpdateDBForTest(testUserSYSOP_b, 123456890000000000)
	_, _, _ = deserializeBoardsAndUpdateDB("SYSOP", []*bbs.BoardSummary{testBoardSummaryWhoAmI_b}, 123456890000000000)
	_, _, _ = deserializeArticlesAndUpdateDB("SYSOP", "10_WhoAmI", []*bbs.ArticleSummary{testArticleSummary1_b}, 123456892000000000, false)
	// another request is fetching the same article.
	lockKey := ArticleLockKey("10_WhoAmI", "1VrooM21")
	lockToken, err := schema.TryLock(lockKey, ARTICLE_LOCK_TS_DURATION)
	require.NoError(t, err)
	defer func() { _ = schema.Unlock(lockKey, lockToken) }()

	content, _, contentMD5, _, _, _, _, _, _, _, _, statusCode, err := TryGetArticleContentInfo("SYSOP", "10_WhoAmI", "1VrooM21", nil, false, false, true)

	require.NoError(t, err)
	assert.Equal(t, 200, statusCode)
	assert.Empty(t, content)
	assert.Empty(t, contentMD5)
	stored, err := schema.GetArticleDetailSummary("10_WhoAmI", "1VrooM21")
	require.NoError(t, err)
	assert.Empty(t, stored.ContentMD5)
}

func TestTryGetArticleContentInfo_fetchesContentWhenArticleIsNotLocked(t *testing.T) {
	setupTest()
	defer teardownTest()

	_, _ = DeserializeUserDetailAndUpdateDBForTest(testUserSYSOP_b, 123456890000000000)
	_, _, _ = deserializeBoardsAndUpdateDB("SYSOP", []*bbs.BoardSummary{testBoardSummaryWhoAmI_b}, 123456890000000000)
	_, _, _ = deserializeArticlesAndUpdateDB("SYSOP", "10_WhoAmI", []*bbs.ArticleSummary{testArticleSummary1_b}, 123456892000000000, false)

	content, _, contentMD5, _, _, _, _, _, _, _, _, statusCode, err := TryGetArticleContentInfo("SYSOP", "10_WhoAmI", "1VrooM21", nil, false, false, true)

	require.NoError(t, err)
	assert.Equal(t, 200, statusCode)
	assert.NotEmpty(t, content)
	assert.NotEmpty(t, contentMD5)
	stored, err := schema.GetArticleDetailSummary("10_WhoAmI", "1VrooM21")
	require.NoError(t, err)
	assert.Equal(t, contentMD5, stored.ContentMD5)
}
