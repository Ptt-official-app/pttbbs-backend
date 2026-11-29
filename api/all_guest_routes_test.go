package api

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/Ptt-official-app/go-pttbbs/bbs"
	pttbbstypes "github.com/Ptt-official-app/go-pttbbs/types"
	"github.com/Ptt-official-app/pttbbs-backend/apitypes"
	"github.com/Ptt-official-app/pttbbs-backend/boardd"
	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// These tests send HTTP requests through the wrapper, binding, handler and processResult,
// with the IS_ALL_GUEST deployment settings (the read-only routes of initGinAllGuest()).
// The existing handler tests call the handlers directly and not in all-guest mode, so they cover neither.

// enableAllGuestMode makes board ids and the board gate match the all-guest deployment:
// go-pttbbs IS_ALL_GUEST makes BBoardID the board name (the form written by the pttweb loader),
// and the backend IS_ALL_GUEST makes toBoardID only allow popular / white-listed, non-black-listed boards.
func enableAllGuestMode(t *testing.T) {
	origIsAllGuest, origPttbbsIsAllGuest := types.IS_ALL_GUEST, pttbbstypes.IS_ALL_GUEST
	origWhiteList, origBlackList := BRDNAME_WHITE_LIST_MAP.Load(), BRDNAME_BLACK_LIST_MAP.Load()
	types.IS_ALL_GUEST, pttbbstypes.IS_ALL_GUEST = true, true
	BRDNAME_WHITE_LIST_MAP.Store(nil)
	BRDNAME_BLACK_LIST_MAP.Store(nil)
	t.Cleanup(func() {
		types.IS_ALL_GUEST, pttbbstypes.IS_ALL_GUEST = origIsAllGuest, origPttbbsIsAllGuest
		BRDNAME_WHITE_LIST_MAP.Store(origWhiteList)
		BRDNAME_BLACK_LIST_MAP.Store(origBlackList)
	})
}

// seedPttWebBoard stores a board in the form written by the pttweb loader.
func seedPttWebBoard(t *testing.T, brdname string, title string, nUser int, isPopular bool) {
	updateNanoTS := types.NowNanoTS()
	board, err := schema.NewBoardSummaryFromPttWeb(brdname, title, "◎", "嘰哩", nUser, 0, 0, false, updateNanoTS, updateNanoTS)
	require.NoError(t, err)
	board.IsPopular = isPopular
	require.NoError(t, schema.UpdateBoardSummaries([]*schema.BoardSummary{board}, updateNanoTS))
}

func seedWhoAmIPosts(t *testing.T) {
	req := &boardd.ListRequest{
		Ref:          &boardd.BoardRef{Ref: &boardd.BoardRef_Name{Name: "WhoAmI"}},
		IncludePosts: true,
		Length:       100 + 1,
	}
	resp, err := boardd.Cli.List(t.Context(), req)
	require.NoError(t, err)
	_, err = DeserializePBArticlesAndUpdateDB("WhoAmI", resp.Posts, types.NowNanoTS(), false)
	require.NoError(t, err)
}

func serveAllGuestGET(reqPath string, pattern string, params any, wrapper gin.HandlerFunc) *httptest.ResponseRecorder {
	w, c, r := testSetRequest(reqPath, pattern, params, "", "", nil, "GET", wrapper)
	r.ServeHTTP(w, c.Request)
	return w
}

// contentAsJSON returns content after a JSON round trip, i.e. what the client receives;
// some Rune fields are not serialized, so the fixture cannot be compared directly.
func contentAsJSON(t *testing.T, content [][]*types.Rune) (ret [][]*types.Rune) {
	raw, err := json.Marshal(content)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(raw, &ret))
	return ret
}

func TestIndexWrapper_echoesQueryParamsAsData(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	w := serveAllGuestGET(INDEX_R, INDEX_R, &IndexParams{In: 3}, IndexWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"data":{"in":3}}`, w.Body.String())
}

func TestGetUserIDAllGuestWrapper_returnsGuest(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	w := serveAllGuestGET(GET_USER_ID_R, GET_USER_ID_R, nil, GetUserIDAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	assert.JSONEq(t, `{"user_id":"guest","tokenuser":"guest"}`, w.Body.String())
}

func TestLoadPopularBoardsAllGuestWrapper_listsOnlyPopularBoardsByNUserDesc(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "Stock", "[股票] 股票板", 1176, true)
	seedPttWebBoard(t, "Gossiping", "[老八] 八卦", 4140, true)
	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 9999, false)

	w := serveAllGuestGET(LOAD_POPULAR_BOARDS_R, LOAD_POPULAR_BOARDS_R, nil, LoadPopularBoardsAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got LoadPopularBoardsResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got.List, 2)
	assert.Equal(t, apitypes.FBoardID("Gossiping"), got.List[0].FBoardID)
	assert.Equal(t, "/board/Gossiping/articles", got.List[0].URL)
	assert.Equal(t, apitypes.FBoardID("Stock"), got.List[1].FBoardID)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestGetBoardDetailAllGuestWrapper_returnsPopularBoard(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)

	w := serveAllGuestGET("/board/WhoAmI", GET_BOARD_DETAIL_R, &GetBoardDetailParams{}, GetBoardDetailAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got apitypes.BoardDetail
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, apitypes.FBoardID("WhoAmI"), got.FBoardID)
	assert.Equal(t, "呵呵，猜猜我是誰！", got.Title)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestGetBoardDetailAllGuestWrapper_fieldsQueryLimitsReturnedFields(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)

	w := serveAllGuestGET("/board/WhoAmI", GET_BOARD_DETAIL_R, struct {
		Fields string `url:"fields"`
	}{"title"}, GetBoardDetailAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got apitypes.BoardDetail
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, "呵呵，猜猜我是誰！", got.Title)
	assert.Empty(t, got.Brdname)
	assert.Zero(t, got.NUser)
}

func TestGetBoardDetailAllGuestWrapper_rejectsNonPopularBoard(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, false)

	w := serveAllGuestGET("/board/WhoAmI", GET_BOARD_DETAIL_R, &GetBoardDetailParams{}, GetBoardDetailAllGuestWrapper)

	require.Equal(t, 403, w.Code, w.Body.String())
	assert.JSONEq(t, `{"Msg":"`+ErrBoardNotPopular.Error()+`","tokenuser":""}`, w.Body.String())
}

func TestGetBoardDetailAllGuestWrapper_allowsWhiteListedNonPopularBoard(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, false)
	BRDNAME_WHITE_LIST_MAP.Store(&map[string]int{"WhoAmI": 5})

	w := serveAllGuestGET("/board/WhoAmI", GET_BOARD_DETAIL_R, &GetBoardDetailParams{}, GetBoardDetailAllGuestWrapper)

	assert.Equal(t, 200, w.Code, w.Body.String())
}

func TestGetBoardDetailAllGuestWrapper_rejectsBlackListedPopularBoard(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	BRDNAME_BLACK_LIST_MAP.Store(&map[string]bool{"WhoAmI": true})

	w := serveAllGuestGET("/board/WhoAmI", GET_BOARD_DETAIL_R, &GetBoardDetailParams{}, GetBoardDetailAllGuestWrapper)

	require.Equal(t, 403, w.Code, w.Body.String())
	assert.JSONEq(t, `{"Msg":"`+ErrBoardNotPopular.Error()+`","tokenuser":""}`, w.Body.String())
}

func TestGetBoardSummaryAllGuestWrapper_returnsPopularBoard(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)

	w := serveAllGuestGET("/board/WhoAmI/summary", GET_BOARD_SUMMARY_R, &GetBoardSummaryParams{}, GetBoardSummaryAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got apitypes.BoardSummary
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, apitypes.FBoardID("WhoAmI"), got.FBoardID)
	assert.Equal(t, "/board/WhoAmI/articles", got.URL)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestLoadGeneralArticlesAllGuestWrapper_appliesLimitAndOrderFromQuery(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)

	w := serveAllGuestGET("/board/WhoAmI/articles", LOAD_GENERAL_ARTICLES_R, &LoadGeneralArticlesParams{Max: 1, Descending: true}, LoadGeneralArticlesAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got LoadGeneralArticlesResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.Len(t, got.List, 1)
	assert.Equal(t, apitypes.FArticleID("M.1608388506.A.85D"), got.List[0].ArticleID)
	assert.False(t, got.List[0].Editable)
	assert.NotEmpty(t, got.NextIdx)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestLoadGeneralArticlesAllGuestWrapper_invalidQueryReturns400(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	w := serveAllGuestGET("/board/WhoAmI/articles", LOAD_GENERAL_ARTICLES_R, struct {
		Limit string `url:"limit"`
	}{"abc"}, LoadGeneralArticlesAllGuestWrapper)

	assert.Equal(t, 400, w.Code, w.Body.String())
}

func TestLoadBottomArticlesAllGuestWrapper_listsBottomArticles(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	req := &boardd.ListRequest{
		Ref:            &boardd.BoardRef{Ref: &boardd.BoardRef_Name{Name: "WhoAmI"}},
		Length:         100 + 1,
		IncludeBottoms: true,
	}
	resp, err := boardd.Cli.List(t.Context(), req)
	require.NoError(t, err)
	_, err = DeserializePBArticlesAndUpdateDB("WhoAmI", resp.Posts, types.NowNanoTS(), true)
	require.NoError(t, err)

	w := serveAllGuestGET("/board/WhoAmI/articles/bottom", LOAD_BOTTOM_ARTICLES_R, nil, LoadBottomArticlesAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got LoadBottomArticlesResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.NotEmpty(t, got.List)
	assert.Equal(t, apitypes.FArticleID("M.1234560000.A.081"), got.List[0].ArticleID)
	assert.False(t, got.List[0].Editable)
}

func TestGetArticleDetailAllGuestWrapper_returnsArticleContent(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	_, _ = DeserializeUserDetailAndUpdateDBForTest(testUserSYSOP_b, 123456890000000000)
	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)

	w := serveAllGuestGET("/board/WhoAmI/article/M.1608386280.A.BC9", GET_ARTICLE_R, &GetArticleDetailParams{}, GetArticleDetailAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got GetArticleDetailResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, apitypes.FArticleID("M.1608386280.A.BC9"), got.ArticleID)
	assert.Equal(t, "WhoAmI", got.Brdname)
	assert.Equal(t, contentAsJSON(t, testContent3Utf8[4:]), got.Content)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestGetArticleBlocksAllGuestWrapper_returnsArticleContent(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)

	w := serveAllGuestGET("/board/WhoAmI/articleblocks/M.1608386280.A.BC9", GET_ARTICLE_BLOCKS_R, NewGetArticleBlocksParams(), GetArticleBlocksAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got GetArticleBlocksResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	assert.Equal(t, "測試一下特殊字～", got.Title)
	assert.Equal(t, contentAsJSON(t, testContent3Utf8[4:]), got.Content)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}

func TestGetArticleBlocksAllGuestWrapper_followsNextIdxToNextPage(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)
	// the content of this article spans more than one block.
	path := "/board/WhoAmI/articleblocks/M.1607202240.A.30D"
	w := serveAllGuestGET(path, GET_ARTICLE_BLOCKS_R, &GetArticleBlocksParams{Max: 100}, GetArticleBlocksAllGuestWrapper)
	require.Equal(t, 200, w.Code, w.Body.String())
	var wholeArticle GetArticleBlocksResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &wholeArticle))

	w = serveAllGuestGET(path, GET_ARTICLE_BLOCKS_R, &GetArticleBlocksParams{Max: 1}, GetArticleBlocksAllGuestWrapper)
	require.Equal(t, 200, w.Code, w.Body.String())
	var firstPage GetArticleBlocksResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &firstPage))
	require.NotEmpty(t, firstPage.NextIdx)

	w = serveAllGuestGET(path, GET_ARTICLE_BLOCKS_R, &GetArticleBlocksParams{StartIdx: firstPage.NextIdx, Max: 100}, GetArticleBlocksAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var secondPage GetArticleBlocksResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &secondPage))
	assert.Empty(t, secondPage.NextIdx)
	assert.NotEmpty(t, secondPage.Content)
	assert.Equal(t, wholeArticle.Content, append(firstPage.Content, secondPage.Content...))
}

func TestGetArticleBlocksAllGuestWrapper_malformedStartIdxReturns400(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)

	w := serveAllGuestGET("/board/WhoAmI/articleblocks/M.1608386280.A.BC9", GET_ARTICLE_BLOCKS_R, &GetArticleBlocksParams{StartIdx: "not-an-idx", Max: 1}, GetArticleBlocksAllGuestWrapper)

	assert.Equal(t, 400, w.Code, w.Body.String())
}

func TestLoadArticleCommentsAllGuestWrapper_listsComments(t *testing.T) {
	setupTest()
	defer teardownTest()
	enableAllGuestMode(t)

	_, _ = DeserializeUserDetailAndUpdateDBForTest(testUserSYSOP_b, 123456890000000000)
	seedPttWebBoard(t, "WhoAmI", "呵呵，猜猜我是誰！", 10, true)
	seedWhoAmIPosts(t)
	// comments are parsed and stored when the article content is loaded.
	articlePath := &GetArticleDetailPath{FBoardID: "WhoAmI", FArticleID: "M.1607937174.A.081"}
	_, statusCode, err := GetArticleDetailAllGuest(testIP, &UserInfo{IsOver18: true}, &GetArticleDetailParams{}, articlePath, nil)
	require.NoError(t, err)
	require.Equal(t, 200, statusCode)

	w := serveAllGuestGET("/board/WhoAmI/article/M.1607937174.A.081/comments", LOAD_ARTICLE_COMMENTS_R, NewLoadArticleCommentsParams(), LoadArticleCommentsAllGuestWrapper)

	require.Equal(t, 200, w.Code, w.Body.String())
	var got LoadArticleCommentsResult
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &got))
	require.NotEmpty(t, got.List)
	assert.Equal(t, bbs.UUserID("chhsiao123"), got.List[0].Owner)
	assert.Equal(t, bbs.UUserID("guest"), got.TokenUser)
}
