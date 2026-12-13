package main

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/Ptt-official-app/pttbbs-backend/api"
	"github.com/Ptt-official-app/pttbbs-backend/cron"
	"github.com/Ptt-official-app/pttbbs-backend/metrics"
	"github.com/Ptt-official-app/pttbbs-backend/oidcop"
	"github.com/Ptt-official-app/pttbbs-backend/queue"
	"github.com/Ptt-official-app/pttbbs-backend/types"
	"github.com/Ptt-official-app/pttbbs-backend/zk"
	"github.com/gin-contrib/cors"

	"github.com/appleboy/graceful"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

func withPrefix(path string) string {
	return types.API_PREFIX + path
}

func withV1Prefix(path string) string {
	return types.API_PREFIX + "/v1" + path
}

func withV1ZKPrefix(path string) string {
	return types.API_PREFIX + "/v1/zk" + path
}

func initGin() (*gin.Engine, error) {
	if types.IS_ALL_GUEST {
		return initGinAllGuest()
	}

	return initGinCore()
}

// newGinEngine creates the engine with an explicit trusted-proxy list.
// gin trusts every proxy by default, which lets any client choose its
// c.ClientIP() through X-Forwarded-For.
func newGinEngine() (*gin.Engine, error) {
	// same as gin.Default(), with metrics outside Recovery so that
	// recovered panics are counted as 500.
	router := gin.New()
	router.Use(gin.Logger(), metrics.GinMiddleware(), gin.Recovery(), securityHeaders)

	proxies := make([]string, 0, len(types.TRUSTED_PROXIES))
	for _, each := range types.TRUSTED_PROXIES {
		each = strings.TrimSpace(each)
		if each != "" {
			proxies = append(proxies, each)
		}
	}
	if err := router.SetTrustedProxies(proxies); err != nil {
		return nil, err
	}

	return router, nil
}

// securityHeaders keeps other sites from framing the pages (clickjacking on
// login / register / password pages) and browsers from sniffing content types.
func securityHeaders(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "SAMEORIGIN")
	c.Header("Content-Security-Policy", "frame-ancestors 'self'")
}

func initGinAllGuest() (*gin.Engine, error) {
	router, err := newGinEngine()
	if err != nil {
		return nil, err
	}

	initGinCORS(router)

	// options
	router.OPTIONS("/*path", api.OptionsWrapper)

	// index
	router.GET(withPrefix(api.INDEX_R), api.IndexWrapper)

	router.GET(withPrefix(api.GET_VERSION_R), api.GetVersionWrapper)

	// board
	router.GET(withPrefix(api.LOAD_POPULAR_BOARDS_R), api.LoadPopularBoardsAllGuestWrapper)
	router.GET(withPrefix(api.GET_BOARD_DETAIL_R), api.GetBoardDetailAllGuestWrapper)
	router.GET(withPrefix(api.GET_BOARD_SUMMARY_R), api.GetBoardSummaryAllGuestWrapper)

	router.GET(withPrefix(api.REFRESH_BRDNAME_WHITE_LIST_MAP_R), api.RefreshBrdnameWhiteListMapAllGuestWrapper)

	router.GET(withPrefix(api.REFRESH_BRDNAME_BLACK_LIST_MAP_R), api.RefreshBrdnameBlackListMapAllGuestWrapper)

	// article
	router.GET(withPrefix(api.LOAD_GENERAL_ARTICLES_R), api.LoadGeneralArticlesAllGuestWrapper)
	router.GET(withPrefix(api.LOAD_BOTTOM_ARTICLES_R), api.LoadBottomArticlesAllGuestWrapper)
	router.GET(withPrefix(api.GET_ARTICLE_R), api.GetArticleDetailAllGuestWrapper)
	router.GET(withPrefix(api.GET_ARTICLE_BLOCKS_R), api.GetArticleBlocksAllGuestWrapper)

	// comments
	router.GET(withPrefix(api.LOAD_ARTICLE_COMMENTS_R), api.LoadArticleCommentsAllGuestWrapper)

	// user
	router.GET(withPrefix(api.GET_USER_ID_R), api.GetUserIDAllGuestWrapper)

	// static
	initGinStatic(router)

	return router, nil
}

func initGinCore() (*gin.Engine, error) {
	zkProxy := zk.NewZKProxy()

	zkLinkVerifyProxy := zk.NewZKLinkVerifyProxy()

	router, err := newGinEngine()
	if err != nil {
		return nil, err
	}

	initGinCORS(router)

	err = oidcop.InitGinRouter(router)
	if err != nil {
		return nil, err
	}

	// options
	router.OPTIONS("/*path", api.OptionsWrapper)

	// index
	router.GET(withPrefix(api.INDEX_R), api.IndexWrapper)

	router.GET(withV1Prefix(api.INDEX_R), api.IndexWrapper)

	// router.GET(withPrefix(api.GET_USER_VISIT_COUNT_R), api.GetUserVisitCountWrapper)
	router.GET(withPrefix(api.GET_VERSION_R), api.GetVersionWrapper)

	router.GET(withV1Prefix(api.GET_VERSION_R), api.GetVersionWrapper)

	// register/login
	router.POST(withPrefix(api.REGISTER_CLIENT_R), api.RegisterClientWrapper)
	router.POST(withPrefix(api.ATTEMPT_REGISTER_USER_R), api.AuthRateLimitByIP, api.AttemptRegisterUserWrapper)
	router.GET(withPrefix(api.REGISTER_USER_R), api.AuthRateLimitByIP, api.RegisterUserWrapper)
	router.POST(withPrefix(api.ATTEMPT_LOGIN_R), api.AuthRateLimitByIP, api.AttemptLoginWrapper)
	router.POST(withPrefix(api.LOGIN_R), api.AuthRateLimitByIP, api.LoginWrapper)
	router.POST(withPrefix(api.LOGOUT_R), api.LogoutWrapper)
	router.POST(withPrefix(api.REFRESH_R), api.RefreshWrapper)

	router.POST(withV1Prefix(api.REGISTER_CLIENT_R), api.RegisterClientWrapper)
	router.POST(withV1Prefix(api.ATTEMPT_REGISTER_USER_R), api.AuthRateLimitByIP, api.AttemptRegisterUserWrapper)
	router.GET(withV1Prefix(api.REGISTER_USER_R), api.AuthRateLimitByIP, api.RegisterUserWrapper)
	router.POST(withV1Prefix(api.ATTEMPT_LOGIN_R), api.AuthRateLimitByIP, api.AttemptLoginWrapper)
	router.POST(withV1Prefix(api.LOGIN_R), api.AuthRateLimitByIP, api.LoginWrapper)
	router.POST(withV1Prefix(api.LOGOUT_R), api.LogoutWrapper)
	router.POST(withV1Prefix(api.REFRESH_R), api.RefreshWrapper)

	// board
	router.GET(withPrefix(api.LOAD_POPULAR_BOARDS_R), api.LoadPopularBoardsAllGuestWrapper)
	router.GET(withPrefix(api.GET_BOARD_DETAIL_R), api.GetBoardDetailAllGuestWrapper)
	router.GET(withPrefix(api.GET_BOARD_SUMMARY_R), api.GetBoardSummaryAllGuestWrapper)

	router.GET(withPrefix(api.REFRESH_BRDNAME_WHITE_LIST_MAP_R), api.RefreshBrdnameWhiteListMapAllGuestWrapper)

	router.GET(withPrefix(api.REFRESH_BRDNAME_BLACK_LIST_MAP_R), api.RefreshBrdnameBlackListMapAllGuestWrapper)

	router.GET(withPrefix(api.LOAD_GENERAL_BOARDS_R), api.LoadGeneralBoardsWrapper)
	// router.GET(withPrefix(api.GET_BOARD_DETAIL_R), api.GetBoardDetailWrapper)
	// router.GET(withPrefix(api.GET_BOARD_SUMMARY_R), api.GetBoardSummaryWrapper)
	// router.GET(withPrefix(api.LOAD_POPULAR_BOARDS_R), api.LoadPopularBoardsWrapper)
	// router.GET(withPrefix(api.LOAD_GENERAL_BOARDS_BY_CLASS_R), api.LoadGeneralBoardsByClassWrapper)
	router.GET(withPrefix(api.LOAD_AUTO_COMPLETE_BOARDS_R), api.LoadAutoCompleteBoardsWrapper)
	router.GET(withPrefix(api.LOAD_CLASS_BOARDS_R), api.LoadClassBoardsWrapper)

	router.POST(withPrefix(api.CREATE_BOARD_R), api.CreateBoardWrapper)

	router.GET(withV1Prefix(api.LOAD_POPULAR_BOARDS_R), api.LoadPopularBoardsAllGuestWrapper)
	router.GET(withV1Prefix(api.GET_BOARD_DETAIL_R), api.GetBoardDetailAllGuestWrapper)
	router.GET(withV1Prefix(api.GET_BOARD_SUMMARY_R), api.GetBoardSummaryAllGuestWrapper)

	router.GET(withV1Prefix(api.REFRESH_BRDNAME_WHITE_LIST_MAP_R), api.RefreshBrdnameWhiteListMapAllGuestWrapper)

	router.GET(withV1Prefix(api.REFRESH_BRDNAME_BLACK_LIST_MAP_R), api.RefreshBrdnameBlackListMapAllGuestWrapper)

	router.GET(withV1Prefix(api.LOAD_GENERAL_BOARDS_R), api.LoadGeneralBoardsWrapper)

	router.GET(withV1Prefix(api.LOAD_AUTO_COMPLETE_BOARDS_R), api.LoadAutoCompleteBoardsWrapper)
	router.GET(withV1Prefix(api.LOAD_CLASS_BOARDS_R), api.LoadClassBoardsWrapper)

	router.POST(withV1Prefix(api.CREATE_BOARD_R), api.CreateBoardWrapper)

	// article
	router.GET(withPrefix(api.LOAD_GENERAL_ARTICLES_R), api.LoadGeneralArticlesAllGuestWrapper)
	router.GET(withPrefix(api.LOAD_BOTTOM_ARTICLES_R), api.LoadBottomArticlesAllGuestWrapper)
	router.GET(withPrefix(api.GET_ARTICLE_R), api.GetArticleDetailAllGuestWrapper)
	router.GET(withPrefix(api.GET_ARTICLE_BLOCKS_R), api.GetArticleBlocksAllGuestWrapper)

	router.GET(withV1Prefix(api.LOAD_GENERAL_ARTICLES_R), api.LoadGeneralArticlesAllGuestWrapper)
	router.GET(withV1Prefix(api.LOAD_BOTTOM_ARTICLES_R), api.LoadBottomArticlesAllGuestWrapper)
	router.GET(withV1Prefix(api.GET_ARTICLE_R), api.GetArticleDetailAllGuestWrapper)
	router.GET(withV1Prefix(api.GET_ARTICLE_BLOCKS_R), api.GetArticleBlocksAllGuestWrapper)

	// router.GET(withPrefix(api.LOAD_GENERAL_ARTICLES_R), api.LoadGeneralArticlesWrapper)
	// router.GET(withPrefix(api.LOAD_BOTTOM_ARTICLES_R), api.LoadBottomArticlesWrapper)
	// router.GET(withPrefix(api.GET_ARTICLE_R), api.GetArticleDetailWrapper)
	// router.GET(withPrefix(api.GET_ARTICLE_BLOCKS_R), api.GetArticleBlocksWrapper)
	// router.GET(withPrefix(api.LOAD_POPULAR_ARTICLES_R), api.LoadPopularArticlesWrapper)
	// router.POST(withPrefix(api.CREATE_ARTICLE_R), api.CreateArticleWrapper)
	// router.GET(withPrefix(api.CROSS_POST_R), api.CrossPostWrapper)
	// router.POST(withPrefix(api.EDIT_ARTICLE_R), api.EditArticleDetailWrapper)
	// router.POST(withPrefix(api.REPLY_COMMENTS_R), api.ReplyCommentsWrapper)
	// router.POST(withPrefix(api.DELETE_COMMENTS_R), api.DeleteCommentsWrapper)
	// router.POST(withPrefix(api.DELETE_ARTICLES_R), api.DeleteArticlesWrapper)

	// comments
	router.GET(withPrefix(api.LOAD_ARTICLE_COMMENTS_R), api.LoadArticleCommentsAllGuestWrapper)

	router.GET(withV1Prefix(api.LOAD_ARTICLE_COMMENTS_R), api.LoadArticleCommentsAllGuestWrapper)

	// router.GET(withPrefix(api.LOAD_ARTICLE_COMMENTS_R), api.LoadArticleCommentsWrapper)
	// router.GET(withPrefix(api.LOAD_USER_COMMENTS_R), api.LoadUserCommentsWrapper)
	// router.POST(withPrefix(api.CREATE_COMMENT_R), api.CreateCommentWrapper)

	// manual
	// router.GET(withPrefix(api.LOAD_MAN_ARTICLES_R), api.LoadManArticlesWrapper)
	// router.GET(withPrefix(api.GET_MAN_ARTICLE_R), api.GetManArticleDetailWrapper)
	// router.GET(withPrefix(api.GET_MAN_ARTICLE_BLOCKS_R), api.GetManArticleBlocksWrapper)

	// user
	router.GET(withPrefix(api.GET_MY_USER_INFO_R), api.GetMyUserInfoWrapper)
	router.GET(withPrefix(api.GET_USER_INFO_R), api.GetUserInfoWrapper)
	// router.GET(withPrefix(api.LOAD_FAVORITE_BOARDS_R), api.LoadFavoriteBoardsWrapper)
	// router.GET(withPrefix(api.LOAD_USER_ARTICLES_R), api.LoadUserArticlesWrapper)
	// router.POST(withPrefix(api.CHANGE_PASSWD_R), api.ChangePasswdWrapper)
	// router.POST(withPrefix(api.ATTEMPT_CHANGE_EMAIL_R), api.AttemptChangeEmailWrapper)
	// router.POST(withPrefix(api.CHANGE_EMAIL_R), api.ChangeEmailWrapper)
	// router.POST(withPrefix(api.ATTEMPT_SET_ID_EMAIL_R), api.AttemptSetIDEmailWrapper)
	// router.POST(withPrefix(api.SET_ID_EMAIL_R), api.SetIDEmailWrapper)
	router.GET(withPrefix(api.GET_USERNAME_R), api.GetUsernameWrapper)

	router.GET(withV1Prefix(api.GET_MY_USER_INFO_R), api.GetMyUserInfoWrapper)
	router.GET(withV1Prefix(api.GET_USER_INFO_R), api.GetUserInfoWrapper)
	router.GET(withV1Prefix(api.GET_USERNAME_R), api.GetUsernameWrapper)

	// router.POST(withPrefix(api.ADD_FAVORITE_BOARD_R), api.AddFavoriteBoardWrapper)
	// router.POST(withPrefix(api.ADD_FAVORITE_FOLDER_R), api.AddFavoriteFolderWrapper)
	// router.POST(withPrefix(api.ADD_FAVORITE_LINE_R), api.AddFavoriteLineWrapper)
	// router.POST(withPrefix(api.DELETE_FAVORITE_R), api.DeleteFavoriteWrapper)

	// ranks
	// router.POST(withPrefix(api.CREATE_RANK_R), api.CreateRankWrapper)

	// zk
	router.POST(api.ZK_CREATE_CHALLENGE_R, api.ZKProxyWrapper(zkProxy))
	router.GET(api.ZK_GET_CHALLENGE_R, api.ZKProxyWrapper(zkProxy))
	router.GET(api.ZK_SMT_ROOT_STATUS_R, api.ZKProxyWrapper(zkProxy))
	router.GET(api.ZK_ISSUER_CERT_STATUS_R, api.ZKProxyWrapper(zkProxy))

	router.POST(api.ZK_LINK_VERIFY_R, api.ZKProxyWrapper(zkLinkVerifyProxy))

	router.POST(withV1ZKPrefix(api.ZK_CREATE_CHALLENGE_R), api.ZKProxyWrapper(zkProxy))
	router.GET(withV1ZKPrefix(api.ZK_GET_CHALLENGE_R), api.ZKProxyWrapper(zkProxy))
	router.GET(withV1ZKPrefix(api.ZK_SMT_ROOT_STATUS_R), api.ZKProxyWrapper(zkProxy))
	router.GET(withV1ZKPrefix(api.ZK_ISSUER_CERT_STATUS_R), api.ZKProxyWrapper(zkProxy))

	router.POST(withV1ZKPrefix(api.ZK_LINK_VERIFY_R), api.ZKProxyWrapper(zkLinkVerifyProxy))

	// static
	initGinStatic(router)

	return router, nil
}

func initGinCORS(router *gin.Engine) {
	// empty ALLOW_ORIGINS means allowing all origins, as documented in the config template.
	isAllowAllOrigins := len(types.ALLOW_ORIGINS) == 0 || (len(types.ALLOW_ORIGINS) == 1 && types.ALLOW_ORIGINS[0] == "*")
	var allowOrigins []string
	if !isAllowAllOrigins {
		allowOrigins = types.ALLOW_ORIGINS
	}
	router.Use(cors.New(cors.Config{
		AllowAllOrigins:  isAllowAllOrigins,
		AllowOrigins:     allowOrigins,
		AllowMethods:     []string{"GET", "POST", "OPTIONS"},
		AllowHeaders:     []string{"x-csrftoken", "Content-Type", "Authorization", "Content-Length", "Origin"},
		AllowCredentials: true,
		MaxAge:           24 * time.Hour,
	}))
}

func initGinStatic(router *gin.Engine) {
	// html
	router.GET(api.ROOT_HTML_R, api.IndexHTMLWrapper)
	router.GET(api.INDEX_HTML_R, api.IndexHTMLWrapper)

	router.GET(api.REGISTER_HTML_R, api.RegisterHTMLWrapper)
	router.GET(api.LOGIN_HTML_R, api.LoginHTMLWrapper)

	router.GET(api.USER_HTML_R, api.UserHTMLWrapper)
	router.GET(api.USER_CHANGE_PASSWD_HTML_R, api.UserChangePasswdHTMLWrapper)
	router.GET(api.USER_ATTEMPT_CHANGE_EMAIL_HTML_R, api.UserAttemptChangeEmailHTMLWrapper)
	router.GET(api.USER_CHANGE_EMAIL_HTML_R, api.UserChangeEmailHTMLWrapper)
	router.GET(api.USER_ATTEMPT_SET_ID_EMAIL_HTML_R, api.UserAttemptSetIDEmailHTMLWrapper)
	router.GET(api.USER_SET_ID_EMAIL_HTML_R, api.UserSetIDEmailHTMLWrapper)

	// static
	router.Static("/static", filepath.Join(types.STATIC_DIR, "static"))
	router.Static("/assets", filepath.Join(types.STATIC_DIR, "assets"))

	// static files
	staticFiles := []string{
		"asset-manifest.json",
		"favicon.ico",
		"logo192.png",
		"logo512.png",
		"manifest.json",
		"robots.txt",
	}

	for _, each := range staticFiles {
		router.StaticFile("/"+each, filepath.Join(types.STATIC_DIR, each))
	}

	router.NoRoute(api.AllHTMLWrapper)
}

func main() {
	err := initMain()
	if err != nil {
		logrus.Fatalf("unable to initMain: e: %v", err)
		return
	}

	if err := queue.Start(); err != nil {
		logrus.Fatal(err)
	}

	r, err := initGin()
	if err != nil {
		logrus.Fatal(err)
	}

	/*
		corsOptions := cors.New(cors.Options{
			AllowedOrigins:   []string{"https://staging.devptt.dev", "https://openac-staging.devptt.dev"},
			AllowedMethods:   []string{"GET", "POST", "OPTIONS"},
			AllowedHeaders:   []string{"x-csrftoken", "Content-Type", "Authorization", "Content-Length", "Origin"},
			AllowCredentials: true,
			MaxAge:           86400,
			Debug:            true,
		})
	*/

	s := &http.Server{
		Addr:              types.HTTP_HOST,
		Handler:           r,
		ReadHeaderTimeout: time.Duration(180 * time.Second),
		ReadTimeout:       time.Duration(180 * time.Second),
	}

	g := graceful.NewManager()
	httpStopped := make(chan struct{})
	g.AddShutdownJob(func() error {
		// Shutdown jobs run concurrently with running jobs. Let HTTP requests
		// finish submitting work before closing queue admission.
		<-httpStopped
		queue.Close()
		return nil
	})

	logrus.Infof("main: IS_ALL_GUEST: %v", types.IS_ALL_GUEST)
	if !types.IS_ALL_GUEST {
		// retry load general boards
		g.AddRunningJob(cron.RetryLoadGeneralBoards)
		// retry to calculate user visit count
		g.AddRunningJob(cron.RetryCalculateUserVisit)

		// retry load man articles
		g.AddRunningJob(cron.RetryLoadManArticles)

		// retry load man article details
		g.AddRunningJob(cron.RetryLoadManArticleDetails)

		// retry load popular boards
		g.AddRunningJob(cron.RetryLoadPopularBoards)
	} else {
		// retry load popular boards
		g.AddRunningJob(cron.RetryLoadPopularBoards)
	}

	// retry load general articles
	g.AddRunningJob(cron.RetryLoadGeneralArticles)

	// retry load article details
	g.AddRunningJob(cron.RetryLoadArticleDetails)

	g.AddRunningJob(func(ctx context.Context) error {
		defer close(httpStopped)
		<-ctx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.Shutdown(ctx)
	})

	g.AddRunningJob(func(ctx context.Context) error {
		if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// graceful only records a running-job error and keeps the other jobs
			// alive, which would leave a process that serves nothing.
			logrus.Fatalf("main: unable to ListenAndServe: addr: %s e: %v", s.Addr, err)
		}
		return nil
	})

	metrics.SetBuildInfo(types.VERSION, types.GIT_VERSION)
	if types.METRICS_HOST != "" {
		addMetricsServerJobs(g, types.METRICS_HOST)
	}

	<-g.Done()
}

// addMetricsServerJobs serves prometheus /metrics on addr (internal only,
// separate from the public API server) until shutdown.
func addMetricsServerJobs(g *graceful.Manager, addr string) {
	ms := metrics.NewServer(addr)

	g.AddRunningJob(func(ctx context.Context) error {
		<-ctx.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return ms.Shutdown(ctx)
	})

	g.AddRunningJob(func(ctx context.Context) error {
		logrus.Infof("main: serving metrics: addr: %s path: %s", addr, metrics.METRICS_R)
		if err := ms.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			// same as the API server: a misconfigured METRICS_HOST should fail loudly.
			logrus.Fatalf("main: unable to serve metrics: addr: %s e: %v", addr, err)
		}
		return nil
	})
}
