package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Ptt-official-app/go-pttbbs/bbs"

	"github.com/Ptt-official-app/pttbbs-backend/schema"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTryLoadPttWebPopularBoards_fetchFailureKeepsPopularBoards(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "server error",
			handler: func(w http.ResponseWriter, r *http.Request) {
				http.Error(w, "boom", http.StatusInternalServerError)
			},
		},
		{
			name: "page without boards",
			handler: func(w http.ResponseWriter, r *http.Request) {
				_, _ = w.Write([]byte("<html><body>maintenance</body></html>"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setupTest()
			defer teardownTest()

			defer schema.Board_c.Drop()

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			origURL := types.PTTWEB_HOTBOARD_URL
			types.PTTWEB_HOTBOARD_URL = server.URL
			defer func() { types.PTTWEB_HOTBOARD_URL = origURL }()

			now := types.NowNanoTS()
			board, err := schema.NewBoardSummaryFromPttWeb("test1", "title", "◎", "class", 1, 1, 1, false, now, now)
			require.NoError(t, err)
			err = schema.UpdateBoardSummaries([]*schema.BoardSummary{board}, now)
			require.NoError(t, err)

			_, err = TryLoadPttWebPopularBoards(nil)
			require.Error(t, err)

			got, err := schema.GetPopularBoardSummaries()
			require.NoError(t, err)
			assert.Len(t, got, 1)
		})
	}
}

// The HTML below is trimmed from the pttweb pages in docs/examples/static/ptt_cc_websites.
const (
	testPttWebHotBoardsHTML = `<html><body><div class="b-list-container">
<div class="b-ent"><a class="board" href="/bbs/Gossiping/index.html">
	<div class="board-name">Gossiping</div>
	<div class="board-nuser"><span class="hl f1">4140</span></div>
	<div class="board-class">綜合</div>
	<div class="board-title">◎[老八] 八卦文學獎</div>
</a></div>
<div class="b-ent"><a class="board" href="/bbs/C_Chat/index.html">
	<div class="board-name">C_Chat</div>
	<div class="board-nuser"><span class="hl">1192</span></div>
	<div class="board-class">閒談</div>
	<div class="board-title">◎如出一轍的女兒</div>
</a></div>
<div class="b-ent"><a class="board" href="/bbs/HatePolitics/index.html">
	<div class="board-name">HatePolitics</div>
	<div class="board-nuser"><span class="hl">900</span></div>
	<div class="board-class">政治</div>
	<div class="board-title">◎[黑特] 政治</div>
</a></div>
</div></body></html>`

	// a class page lists other boards of the class; the white list only takes the named one.
	testPttWebClass5HTML = `<html><body><div class="b-list-container">
<div class="b-ent"><a class="board" href="/bbs/Gossiping/index.html">
	<div class="board-name">Gossiping</div>
	<div class="board-nuser"><span class="hl f1">4140</span></div>
	<div class="board-class">綜合</div>
	<div class="board-title">◎[老八] 八卦文學獎</div>
</a></div>
<div class="b-ent"><a class="board" href="/bbs/Baseball/index.html">
	<div class="board-name">Baseball</div>
	<div class="board-nuser"><span class="hl">800</span></div>
	<div class="board-class">棒球</div>
	<div class="board-title">◎[棒球] 野球</div>
</a></div>
<div class="b-ent"><a class="board" href="/bbs/Stock/index.html">
	<div class="board-name">Stock</div>
	<div class="board-nuser"><span class="hl">700</span></div>
	<div class="board-class">學術</div>
	<div class="board-title">◎[股票] 股票板</div>
</a></div>
</div></body></html>`

	testPttWebOver18IndexHTML = `<html><head><script>
(() => {
    if (document.cookie.indexOf('over18=1') === -1) {
	location = 'https://www.ptt.cc/ask/over18?from=' + encodeURIComponent(location.pathname);
    }
})();
</script></head><body></body></html>`

	testPttWebNormalIndexHTML = `<html><head><script>
(() => { console.log('index'); })();
</script></head><body></body></html>`
)

// startFakePttWeb replaces pttweb with fixed pages; unknown paths return 404.
func startFakePttWeb(t *testing.T, pages map[string]string) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(server.Close)

	origHotBoardURL, origBaseURL := types.PTTWEB_HOTBOARD_URL, types.PTTWEB_BASE_URL
	types.PTTWEB_HOTBOARD_URL = server.URL + "/bbs/HotBoards.html"
	types.PTTWEB_BASE_URL = server.URL
	t.Cleanup(func() {
		types.PTTWEB_HOTBOARD_URL, types.PTTWEB_BASE_URL = origHotBoardURL, origBaseURL
	})
}

func useBrdnameLists(t *testing.T, whiteList map[string]int, blackList map[string]bool) {
	origWhiteList, origBlackList := BRDNAME_WHITE_LIST_MAP.Load(), BRDNAME_BLACK_LIST_MAP.Load()
	BRDNAME_WHITE_LIST_MAP.Store(&whiteList)
	BRDNAME_BLACK_LIST_MAP.Store(&blackList)
	t.Cleanup(func() {
		BRDNAME_WHITE_LIST_MAP.Store(origWhiteList)
		BRDNAME_BLACK_LIST_MAP.Store(origBlackList)
	})
}

// seedKnownPttWebBoard stores a board with a fresh over18 cache and a Lemmy community,
// so loading it neither fetches the pttweb board index (which sleeps 10s) nor calls Lemmy.
func seedKnownPttWebBoard(t *testing.T, brdname string, isOver18 bool, lemmyID int, isPopular bool) {
	nowNanoTS := types.NowNanoTS()
	board := &schema.BoardSummary{
		BBoardID:             bbs.BBoardID(brdname),
		Brdname:              brdname,
		IsPopular:            isPopular,
		IsOver18:             isOver18,
		IsOver18UpdateNanoTS: nowNanoTS,
		LemmyID:              lemmyID,
		LemmyUpdateNS:        nowNanoTS,
		UpdateNanoTS:         nowNanoTS - 1000000000,
	}
	require.NoError(t, schema.UpdateBoardSummaries([]*schema.BoardSummary{board}, board.UpdateNanoTS))
}

func popularBrdnames(t *testing.T) []string {
	boards, err := schema.GetPopularBoardSummaries()
	require.NoError(t, err)
	names := make([]string, len(boards))
	for idx, each := range boards {
		names[idx] = each.Brdname
	}
	return names
}

func TestTryLoadPttWebPopularBoards_storesParsedHotBoards(t *testing.T) {
	setupTest()
	defer teardownTest()

	defer schema.Board_c.Drop()

	startFakePttWeb(t, map[string]string{"/bbs/HotBoards.html": testPttWebHotBoardsHTML})
	useBrdnameLists(t, map[string]int{}, map[string]bool{"HatePolitics": true})
	seedKnownPttWebBoard(t, "Gossiping", true, 101, false)
	seedKnownPttWebBoard(t, "C_Chat", false, 102, false)

	boards, err := TryLoadPttWebPopularBoards(nil)

	require.NoError(t, err)
	require.Len(t, boards, 2)
	gossiping, err := schema.GetBoardSummary("Gossiping")
	require.NoError(t, err)
	assert.Equal(t, "[老八] 八卦文學獎", gossiping.Title)
	assert.Equal(t, "綜合", gossiping.Category)
	assert.Equal(t, 4140, gossiping.NUser)
	assert.True(t, gossiping.IsPopular)
	assert.True(t, gossiping.IsOver18)
	lemmyInfo, err := schema.GetBoardLemmyInfo("Gossiping")
	require.NoError(t, err)
	assert.Equal(t, 101, lemmyInfo.LemmyID)
}

func TestTryLoadPttWebPopularBoards_skipsBlackListedBoard(t *testing.T) {
	setupTest()
	defer teardownTest()

	defer schema.Board_c.Drop()

	startFakePttWeb(t, map[string]string{"/bbs/HotBoards.html": testPttWebHotBoardsHTML})
	useBrdnameLists(t, map[string]int{}, map[string]bool{"HatePolitics": true})
	seedKnownPttWebBoard(t, "Gossiping", true, 101, false)
	seedKnownPttWebBoard(t, "C_Chat", false, 102, false)
	seedKnownPttWebBoard(t, "HatePolitics", false, 103, false)

	_, err := TryLoadPttWebPopularBoards(nil)

	require.NoError(t, err)
	assert.Equal(t, []string{"Gossiping", "C_Chat"}, popularBrdnames(t))
}

func TestTryLoadPttWebPopularBoards_unmarksBoardsNoLongerHot(t *testing.T) {
	setupTest()
	defer teardownTest()

	defer schema.Board_c.Drop()

	startFakePttWeb(t, map[string]string{"/bbs/HotBoards.html": testPttWebHotBoardsHTML})
	useBrdnameLists(t, map[string]int{}, map[string]bool{"HatePolitics": true})
	seedKnownPttWebBoard(t, "Gossiping", true, 101, false)
	seedKnownPttWebBoard(t, "C_Chat", false, 102, false)
	seedKnownPttWebBoard(t, "WasHot", false, 104, true)

	_, err := TryLoadPttWebPopularBoards(nil)

	require.NoError(t, err)
	assert.NotContains(t, popularBrdnames(t), "WasHot")
}

func TestTryLoadPttWebPopularBoards_addsWhiteListedBoardFromClassPage(t *testing.T) {
	setupTest()
	defer teardownTest()

	defer schema.Board_c.Drop()

	startFakePttWeb(t, map[string]string{
		"/bbs/HotBoards.html": testPttWebHotBoardsHTML,
		"/cls/5":              testPttWebClass5HTML,
	})
	// Gossiping is both a hot board and a white-listed board, and must appear only once.
	useBrdnameLists(t, map[string]int{"Stock": 5, "Gossiping": 5}, map[string]bool{"HatePolitics": true})
	seedKnownPttWebBoard(t, "Gossiping", true, 101, false)
	seedKnownPttWebBoard(t, "C_Chat", false, 102, false)
	seedKnownPttWebBoard(t, "Stock", false, 105, false)

	boards, err := TryLoadPttWebPopularBoards(nil)

	require.NoError(t, err)
	names := make([]string, len(boards))
	for idx, each := range boards {
		names[idx] = each.Brdname
	}
	assert.Equal(t, []string{"Gossiping", "C_Chat", "Stock"}, names)
	assert.Equal(t, []string{"Gossiping", "C_Chat", "Stock"}, popularBrdnames(t))
	stock, err := schema.GetBoardSummary("Stock")
	require.NoError(t, err)
	assert.Equal(t, "[股票] 股票板", stock.Title)
}
