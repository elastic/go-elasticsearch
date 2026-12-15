// Licensed to Elasticsearch B.V. under one or more contributor
// license agreements. See the NOTICE file distributed with
// this work for additional information regarding copyright
// ownership. Elasticsearch B.V. licenses this file to you under
// the Apache License, Version 2.0 (the "License"); you may
// not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package elasticsearch

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/trace"

	"github.com/elastic/go-elasticsearch/v9/typedapi"

	"github.com/elastic/go-elasticsearch/v9/esapi"
	"github.com/elastic/go-elasticsearch/v9/internal/version"

	"github.com/elastic/elastic-transport-go/v8/elastictransport"
	tpversion "github.com/elastic/elastic-transport-go/v8/elastictransport/version"
)

const (
	defaultURL = "http://localhost:9200"

	// Version returns the package version as a string.
	Version        = version.Client
	unknownProduct = "the client noticed that the server is not Elasticsearch and we do not support this unknown product"

	// HeaderClientMeta Key for the HTTP Header related to telemetry data sent with
	// each request to Elasticsearch.
	HeaderClientMeta = "x-elastic-client-meta"

	compatibilityHeader       = "application/vnd.elasticsearch+json;compatible-with=9"
	compatibilityHeaderNDJSON = "application/vnd.elasticsearch+x-ndjson;compatible-with=9"

	typedClientMetaFlag = "hl=1"
)

var (
	esCompatHeader = "ELASTIC_CLIENT_APIVERSIONING"
	userAgent      string
	reGoVersion    = regexp.MustCompile(`go(\d+\.\d+\..+)`)
	reMetaVersion  = regexp.MustCompile("([0-9.]+)(.*)")
)

var (
	// ErrClosed is returned when the client is closed.
	ErrClosed = errors.New("client is closed")

	// ErrAlreadyClosed is returned by the Close method when the client is already closed.
	ErrAlreadyClosed = errors.New("client is already closed")
)

func init() {
	userAgent = initUserAgent()
}

// Config represents the client configuration.
//
// Deprecated: Use [New] or [NewTyped] with [Option] values instead.
// Config and the legacy constructors remain fully functional for backwards
// compatibility.
type Config struct {
	Addresses []string // A list of Elasticsearch nodes to use.
	Username  string   // Username for HTTP Basic Authentication.
	Password  string   // Password for HTTP Basic Authentication.

	CloudID                string // Endpoint for the Elastic Service (https://elastic.co/cloud).
	APIKey                 string // Base64-encoded token for authorization; if set, overrides username/password and service token.
	ServiceToken           string // Service token for authorization; if set, overrides username/password.
	CertificateFingerprint string // SHA256 hex fingerprint given by Elasticsearch on first launch.

	Header http.Header // Global HTTP request header.

	// PEM-encoded certificate authorities.
	// When set, an empty certificate pool will be created, and the certificates will be appended to it.
	// The option is only valid when the transport is not specified, or when it's http.Transport.
	CACert []byte

	RetryOnStatus []int                           // List of status codes for retry. Default: 502, 503, 504.
	DisableRetry  bool                            // Default: false.
	MaxRetries    int                             // Default: 3.
	RetryOnError  func(*http.Request, error) bool // Optional function allowing to indicate which error should be retried. Default: nil.

	CompressRequestBody      bool // Default: false.
	CompressRequestBodyLevel int  // Default: gzip.DefaultCompression.
	PoolCompressor           bool // If true, a sync.Pool based gzip writer is used. Default: false.

	DiscoverNodesOnStart  bool          // Discover nodes when initializing the client. Default: false.
	DiscoverNodesInterval time.Duration // Discover nodes periodically. Default: disabled.

	EnableMetrics           bool // Enable the metrics collection.
	EnableDebugLogger       bool // Enable the debug logging.
	EnableCompatibilityMode bool // Enable sends compatibility header

	DisableMetaHeader bool // Disable the additional "X-Elastic-Client-Meta" HTTP header.

	// AutoDrainBody enables automatic draining of the response body on Close.
	// When enabled, calling Close on the response body will automatically read
	// and discard any remaining data before closing the underlying connection.
	// This allows HTTP connection reuse even if the full response body is not read.
	// Default: false.
	AutoDrainBody bool

	RetryBackoff func(attempt int) time.Duration // Optional backoff duration. Default: nil.

	Transport http.RoundTripper         // The HTTP transport object.
	Logger    elastictransport.Logger   // The logger object.
	Selector  elastictransport.Selector // The selector object.

	// Optional constructor function for a custom ConnectionPool. Default: nil.
	ConnectionPoolFunc func([]*elastictransport.Connection, elastictransport.Selector) elastictransport.ConnectionPool

	Instrumentation elastictransport.Instrumentation // Enable instrumentation throughout the client.

	// Interceptors is an array of functions that can mutate the *http.Request / *http.Response on each call to the http.RoundTripper.
	// These interceptors are applied left to right, meaning the leftmost interceptor will modify the *http.Request first in the chain
	// and the *http.Response last.
	// This array is used on instantiation of the transport only and cannot be mutated after transport creation.
	Interceptors []elastictransport.InterceptorFunc
}

// NewOpenTelemetryInstrumentation provides the OpenTelemetry integration for both low-level and TypedAPI.
// provider is optional, if nil is passed the integration will retrieve the provider set globally by otel.
// captureSearchBody allows to define if the search queries body should be included in the span.
// Search endpoints are:
//
//	search
//	async_search.submit
//	msearch
//	eql.search
//	terms_enum
//	search_template
//	msearch_template
//	render_search_template
func NewOpenTelemetryInstrumentation(provider trace.TracerProvider, captureSearchBody bool) elastictransport.Instrumentation {
	return elastictransport.NewOtelInstrumentation(provider, captureSearchBody, Version)
}

// BaseClient represents the Elasticsearch client.
type BaseClient struct {
	Transport           elastictransport.Interface
	metaHeader          string
	compatibilityHeader bool

	autoDrainBody       bool
	disableMetaHeader   bool
	productCheckMu      sync.RWMutex
	productCheckSuccess bool

	closeDone uint32
}

// Client represents the Functional Options API.
type Client struct {
	BaseClient
	*esapi.API
}

// TypedClient represents the Typed API.
type TypedClient struct {
	BaseClient
	*typedapi.MethodAPI
}

// NewBaseClient creates a new client free of any API.
//
// Deprecated: Use [NewBase] with [Option] values instead.
func NewBaseClient(cfg Config) (*BaseClient, error) {
	tp, err := newTransport(cfg)
	if err != nil {
		return nil, err
	}

	compatHeaderEnv := os.Getenv(esCompatHeader)
	compatibilityHeader, _ := strconv.ParseBool(compatHeaderEnv)

	client := &BaseClient{
		Transport:           tp,
		disableMetaHeader:   cfg.DisableMetaHeader,
		metaHeader:          initMetaHeader(tp),
		compatibilityHeader: cfg.EnableCompatibilityMode || compatibilityHeader,
		autoDrainBody:       cfg.AutoDrainBody,
	}

	if cfg.DiscoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}

	return client, nil
}

// NewDefaultClient creates a new client with default options.
//
// It will use http://localhost:9200 as the default address.
//
// It will use the ELASTICSEARCH_URL environment variable, if set,
// to configure the addresses; use a comma to separate multiple URLs.
//
// Deprecated: Use [New] with no arguments instead.
func NewDefaultClient() (*Client, error) {
	return NewClient(Config{})
}

// NewClient creates a new client with configuration from cfg.
//
// It will use http://localhost:9200 as the default address.
//
// It will use the ELASTICSEARCH_URL environment variable, if set,
// to configure the addresses; use a comma to separate multiple URLs.
//
// If either cfg.Addresses or cfg.CloudID is set, the ELASTICSEARCH_URL
// environment variable is ignored.
//
// It's an error to set both cfg.Addresses and cfg.CloudID.
//
// Deprecated: Use [New] with [Option] values instead.
func NewClient(cfg Config) (*Client, error) {
	tp, err := newTransport(cfg)
	if err != nil {
		return nil, err
	}

	compatHeaderEnv := os.Getenv(esCompatHeader)
	compatibilityHeader, _ := strconv.ParseBool(compatHeaderEnv)

	client := &Client{
		BaseClient: BaseClient{
			Transport:           tp,
			disableMetaHeader:   cfg.DisableMetaHeader,
			metaHeader:          initMetaHeader(tp),
			compatibilityHeader: cfg.EnableCompatibilityMode || compatibilityHeader,
			autoDrainBody:       cfg.AutoDrainBody,
		},
	}
	client.API = esapi.New(client)

	if cfg.DiscoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}

	return client, nil
}

// NewTypedClient create a new client with the configuration from cfg.
//
// This version uses the same configuration as NewClient.
//
// It will return the client with the TypedAPI.
//
// Deprecated: Use [NewTyped] with [Option] values instead.
func NewTypedClient(cfg Config) (*TypedClient, error) {
	tp, err := newTransport(cfg)
	if err != nil {
		return nil, err
	}

	compatHeaderEnv := os.Getenv(esCompatHeader)
	compatibilityHeader, _ := strconv.ParseBool(compatHeaderEnv)

	metaHeader := strings.Join([]string{initMetaHeader(tp), typedClientMetaFlag}, ",")

	client := &TypedClient{
		BaseClient: BaseClient{
			Transport:           tp,
			disableMetaHeader:   cfg.DisableMetaHeader,
			metaHeader:          metaHeader,
			compatibilityHeader: cfg.EnableCompatibilityMode || compatibilityHeader,
			autoDrainBody:       cfg.AutoDrainBody,
		},
	}
	client.MethodAPI = typedapi.NewMethodAPI(client)

	if cfg.DiscoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}

	return client, nil
}

// New creates a new [Client] configured with the given options.
//
// With no options the client connects to http://localhost:9200, or to the
// address(es) in the ELASTICSEARCH_URL environment variable when set.
//
//	client, err := elasticsearch.New(
//	    elasticsearch.WithAddresses("https://localhost:9200"),
//	    elasticsearch.WithAPIKey("base64-encoded-key"),
//	)
func New(opts ...Option) (*Client, error) {
	ro, err := resolveOptions(opts, "")
	if err != nil {
		return nil, err
	}
	client := &Client{
		BaseClient: BaseClient{
			Transport:           ro.transport,
			disableMetaHeader:   ro.disableMetaHeader,
			metaHeader:          ro.metaHeader,
			compatibilityHeader: ro.compatibilityHeader,
			autoDrainBody:       ro.autoDrainBody,
		},
	}
	client.API = esapi.New(client)
	if ro.discoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}
	return client, nil
}

// NewBase creates a new [BaseClient] configured with the given options.
// It does not attach the esapi or typed API surface, which keeps the
// binary smaller for programs that only need [BaseClient.Perform].
//
// With no options the client connects to http://localhost:9200, or to the
// address(es) in the ELASTICSEARCH_URL environment variable when set.
//
//	client, err := elasticsearch.NewBase(
//	    elasticsearch.WithAddresses("https://localhost:9200"),
//	    elasticsearch.WithAPIKey("base64-encoded-key"),
//	)
func NewBase(opts ...Option) (*BaseClient, error) {
	ro, err := resolveOptions(opts, "")
	if err != nil {
		return nil, err
	}
	client := &BaseClient{
		Transport:           ro.transport,
		disableMetaHeader:   ro.disableMetaHeader,
		metaHeader:          ro.metaHeader,
		compatibilityHeader: ro.compatibilityHeader,
		autoDrainBody:       ro.autoDrainBody,
	}
	if ro.discoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}
	return client, nil
}

// NewTyped creates a new [TypedClient] configured with the given options.
//
// With no options the client connects to http://localhost:9200, or to the
// address(es) in the ELASTICSEARCH_URL environment variable when set.
//
//	client, err := elasticsearch.NewTyped(
//	    elasticsearch.WithAddresses("https://localhost:9200"),
//	    elasticsearch.WithAPIKey("base64-encoded-key"),
//	)
func NewTyped(opts ...Option) (*TypedClient, error) {
	ro, err := resolveOptions(opts, typedClientMetaFlag)
	if err != nil {
		return nil, err
	}
	client := &TypedClient{
		BaseClient: BaseClient{
			Transport:           ro.transport,
			disableMetaHeader:   ro.disableMetaHeader,
			metaHeader:          ro.metaHeader,
			compatibilityHeader: ro.compatibilityHeader,
			autoDrainBody:       ro.autoDrainBody,
		},
	}
	client.MethodAPI = typedapi.NewMethodAPI(client)
	if ro.discoverNodesOnStart {
		go func() { _ = client.DiscoverNodes() }()
	}
	return client, nil
}

// NewTypedFrom returns a [TypedClient] that shares c's transport,
// connection pool, and configuration.
//
// NewTypedFrom is intended to be called once per [Client] and the
// result reused. Each call allocates a new [typedapi.MethodAPI] tree,
// and the returned client will re-run the product check on its first
// request.
//
// NewTypedFrom is a free function rather than a method on [Client] so
// that the Go linker can dead-code-eliminate the typedapi tree for
// callers that never construct a typed client.
//
// Because the transport is shared, closing either client closes the
// connection pool used by both.
func NewTypedFrom(c *Client) *TypedClient {
	metaHeader := c.metaHeader
	if !strings.Contains(metaHeader, typedClientMetaFlag) {
		metaHeader = strings.Join([]string{metaHeader, typedClientMetaFlag}, ",")
	}

	tc := &TypedClient{
		BaseClient: BaseClient{
			Transport:           c.Transport,
			disableMetaHeader:   c.disableMetaHeader,
			metaHeader:          metaHeader,
			compatibilityHeader: c.compatibilityHeader,
			autoDrainBody:       c.autoDrainBody,
		},
	}
	tc.MethodAPI = typedapi.NewMethodAPI(tc)
	return tc
}

func newTransport(cfg Config) (*elastictransport.Client, error) {
	var addrs []string

	if len(cfg.Addresses) == 0 && cfg.CloudID == "" {
		addrs = addrsFromEnvironment()
	} else {
		if len(cfg.Addresses) > 0 && cfg.CloudID != "" {
			return nil, errors.New("cannot create client: both Addresses and CloudID are set")
		}

		if cfg.CloudID != "" {
			cloudAddr, err := addrFromCloudID(cfg.CloudID)
			if err != nil {
				return nil, fmt.Errorf("cannot create client: cannot parse CloudID: %s", err)
			}
			addrs = append(addrs, cloudAddr)
		}

		if len(cfg.Addresses) > 0 {
			addrs = append(addrs, cfg.Addresses...)
		}
	}

	urls, err := addrsToURLs(addrs)
	if err != nil {
		return nil, fmt.Errorf("cannot create client: %s", err)
	}

	if len(urls) == 0 {
		u, parseErr := parseDefaultURL()
		if parseErr != nil {
			return nil, parseErr
		}
		urls = append(urls, u)
	}

	opts := []elastictransport.Option{
		elastictransport.WithUserAgent(userAgent),
		elastictransport.WithURLs(urls...),
	}

	// TODO(karmi): Refactor
	if urls[0].User != nil {
		cfg.Username = urls[0].User.Username()
		pw, _ := urls[0].User.Password()
		cfg.Password = pw
	}

	if cfg.APIKey != "" {
		opts = append(opts, elastictransport.WithAPIKey(cfg.APIKey))
	} else if cfg.Username != "" || cfg.Password != "" {
		opts = append(opts, elastictransport.WithBasicAuth(cfg.Username, cfg.Password))
	}
	if cfg.ServiceToken != "" {
		opts = append(opts, elastictransport.WithServiceToken(cfg.ServiceToken))
	}
	if cfg.CertificateFingerprint != "" {
		opts = append(opts, elastictransport.WithCertificateFingerprint(cfg.CertificateFingerprint))
	}
	if cfg.Header != nil {
		opts = append(opts, elastictransport.WithHeader(cfg.Header))
	}
	if len(cfg.CACert) > 0 {
		opts = append(opts, elastictransport.WithCACert(cfg.CACert))
	}
	if len(cfg.RetryOnStatus) > 0 {
		opts = append(opts, elastictransport.WithRetryOnStatus(cfg.RetryOnStatus...))
	}
	if cfg.DisableRetry {
		opts = append(opts, elastictransport.WithDisableRetry())
	}
	if cfg.RetryOnError != nil {
		opts = append(opts, elastictransport.WithRetryOnError(cfg.RetryOnError))
	}
	if cfg.MaxRetries > 0 {
		opts = append(opts, elastictransport.WithMaxRetries(cfg.MaxRetries))
	}
	if cfg.RetryBackoff != nil {
		opts = append(opts, elastictransport.WithRetryBackoff(cfg.RetryBackoff))
	}
	if cfg.CompressRequestBody {
		opts = append(opts, elastictransport.WithCompression(cfg.CompressRequestBodyLevel))
	}
	if cfg.EnableMetrics {
		opts = append(opts, elastictransport.WithMetrics())
	}
	if cfg.EnableDebugLogger {
		opts = append(opts, elastictransport.WithDebugLogger())
	}
	if cfg.DiscoverNodesInterval > 0 {
		opts = append(opts, elastictransport.WithDiscoverNodesInterval(cfg.DiscoverNodesInterval))
	}
	if cfg.Transport != nil {
		opts = append(opts, elastictransport.WithTransport(cfg.Transport))
	}
	if cfg.Logger != nil {
		opts = append(opts, elastictransport.WithLogger(cfg.Logger))
	}
	if cfg.Selector != nil {
		opts = append(opts, elastictransport.WithSelector(cfg.Selector))
	}
	if cfg.ConnectionPoolFunc != nil {
		opts = append(opts, elastictransport.WithConnectionPoolFunc(cfg.ConnectionPoolFunc))
	}
	if cfg.Instrumentation != nil {
		opts = append(opts, elastictransport.WithInstrumentation(cfg.Instrumentation))
	}
	if len(cfg.Interceptors) > 0 {
		opts = append(opts, elastictransport.WithInterceptors(cfg.Interceptors...))
	}

	tp, err := elastictransport.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("error creating transport: %s", err)
	}

	return tp, nil
}

// Perform delegates to Transport to execute a request and return a response.
func (c *BaseClient) Perform(req *http.Request) (*http.Response, error) {
	if c.isClosed() {
		return nil, ErrClosed
	}

	// Compatibility Header
	if c.compatibilityHeader {
		if req.Body != nil {
			contentType, _, _ := strings.Cut(req.Header.Get("Content-Type"), ";")
			contentType = strings.TrimSpace(contentType)
			if strings.EqualFold(contentType, "application/x-ndjson") ||
				strings.EqualFold(contentType, "application/vnd.elasticsearch+x-ndjson") {
				req.Header.Set("Content-Type", compatibilityHeaderNDJSON)
			} else {
				req.Header.Set("Content-Type", compatibilityHeader)
			}
		}
		req.Header.Set("Accept", compatibilityHeader)
	}

	if !c.disableMetaHeader {
		existingMetaHeader := req.Header.Get(HeaderClientMeta)
		if existingMetaHeader != "" {
			req.Header.Set(HeaderClientMeta, strings.Join([]string{c.metaHeader, existingMetaHeader}, ","))
		} else {
			req.Header.Add(HeaderClientMeta, c.metaHeader)
		}
	} else {
		req.Header.Del(HeaderClientMeta)
	}

	// Retrieve the original request.
	res, err := c.Transport.Perform(req)
	if err != nil {
		return nil, err
	}

	// Wrap the response body with auto-draining reader if enabled
	if c.autoDrainBody && res.Body != nil {
		res.Body = &autoDrainingReader{res.Body}
	}

	// ResponseCheck, we run the header check on the first answer from ES.
	if res.StatusCode >= 200 && res.StatusCode < 300 {
		checkHeader := func() error { return genuineCheckHeader(res.Header) }
		if err := c.doProductCheck(checkHeader); err != nil {
			res.Body.Close()
			return nil, err
		}
	}

	return res, nil
}

// InstrumentationEnabled propagates back to the client the Instrumentation provided by the transport.
func (c *BaseClient) InstrumentationEnabled() elastictransport.Instrumentation {
	if tp, ok := c.Transport.(elastictransport.Instrumented); ok {
		return tp.InstrumentationEnabled()
	}
	return nil
}

// doProductCheck calls f if there as not been a prior successful call to doProductCheck,
// returning nil otherwise.
func (c *BaseClient) doProductCheck(f func() error) error {
	c.productCheckMu.RLock()
	productCheckSuccess := c.productCheckSuccess
	c.productCheckMu.RUnlock()

	if productCheckSuccess {
		return nil
	}

	c.productCheckMu.Lock()
	defer c.productCheckMu.Unlock()

	if c.productCheckSuccess {
		return nil
	}

	if err := f(); err != nil {
		return err
	}

	c.productCheckSuccess = true

	return nil
}

// genuineCheckHeader validates the presence of the X-Elastic-Product header
func genuineCheckHeader(header http.Header) error {
	if header.Get("X-Elastic-Product") != "Elasticsearch" {
		return errors.New(unknownProduct)
	}
	return nil
}

// Metrics returns the client metrics.
func (c *BaseClient) Metrics() (elastictransport.Metrics, error) {
	if mt, ok := c.Transport.(elastictransport.Measurable); ok {
		return mt.Metrics()
	}
	return elastictransport.Metrics{}, errors.New("transport is missing method Metrics()")
}

// DiscoverNodes reloads the client connections by fetching information from the cluster.
func (c *BaseClient) DiscoverNodes() error {
	if c.isClosed() {
		return ErrClosed
	}
	if dt, ok := c.Transport.(elastictransport.Discoverable); ok {
		return dt.DiscoverNodes()
	}
	return errors.New("transport is missing method DiscoverNodes()")
}

func (c *BaseClient) isClosed() bool {
	return atomic.LoadUint32(&c.closeDone) != 0
}

// Close closes the client. If the underlying Transport is elastictransport.Closeable, it is closed as well.
// Close should only be called once. Later calls to Close will return ErrAlreadyClosed.
// Once closed, future calls to the client will return ErrClosed.
// Existing requests may continue to run but may return:
//   - elastictransport.ErrClosed
//   - errors.New("connection pool is closed")
func (c *BaseClient) Close(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	if atomic.CompareAndSwapUint32(&c.closeDone, 0, 1) {
		closeable, ok := c.Transport.(elastictransport.Closeable)
		if ok {
			transportClosed := make(chan error, 1)
			go func() {
				transportClosed <- closeable.Close(context.Background())
			}()

			select {
			case err := <-transportClosed:
				return err
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		return nil
	}
	return ErrAlreadyClosed
}

// addrsFromEnvironment returns a list of addresses by splitting
// the ELASTICSEARCH_URL environment variable with comma, or an empty list.
func addrsFromEnvironment() []string {
	var addrs []string

	if envURLs, ok := os.LookupEnv("ELASTICSEARCH_URL"); ok && envURLs != "" {
		list := strings.Split(envURLs, ",")
		for _, u := range list {
			addrs = append(addrs, strings.TrimSpace(u))
		}
	}

	return addrs
}

func parseDefaultURL() (*url.URL, error) {
	u, err := url.Parse(defaultURL)
	if err != nil {
		return nil, fmt.Errorf("cannot parse default URL: %v", err)
	}
	return u, nil
}

// addrsToURLs creates a list of url.URL structures from url list.
func addrsToURLs(addrs []string) ([]*url.URL, error) {
	var urls []*url.URL
	for _, addr := range addrs {
		u, err := url.Parse(strings.TrimRight(addr, "/"))
		if err != nil {
			return nil, fmt.Errorf("cannot parse URL: %v", err)
		}

		urls = append(urls, u)
	}
	return urls, nil
}

// addrFromCloudID extracts the Elasticsearch URL from CloudID.
// See: https://www.elastic.co/guide/en/cloud/current/ec-cloud-id.html
func addrFromCloudID(input string) (string, error) {
	var scheme = "https://"

	values := strings.Split(input, ":")
	if len(values) != 2 {
		return "", fmt.Errorf("unexpected format: %q", input)
	}
	data, err := base64.StdEncoding.DecodeString(values[1])
	if err != nil {
		return "", err
	}
	parts := strings.Split(string(data), "$")

	if len(parts) < 2 {
		return "", fmt.Errorf("invalid encoded value: %s", parts)
	}

	return fmt.Sprintf("%s%s.%s", scheme, parts[1], parts[0]), nil
}

func initUserAgent() string {
	var b strings.Builder

	b.WriteString("go-elasticsearch")
	b.WriteRune('/')
	b.WriteString(Version)
	b.WriteRune(' ')
	b.WriteRune('(')
	b.WriteString(runtime.GOOS)
	b.WriteRune(' ')
	b.WriteString(runtime.GOARCH)
	b.WriteString("; ")
	b.WriteString("Go ")
	if v := reGoVersion.ReplaceAllString(runtime.Version(), "$1"); v != "" {
		b.WriteString(v)
	} else {
		b.WriteString(runtime.Version())
	}
	b.WriteRune(')')

	return b.String()
}

func initMetaHeader(transport interface{}) string {
	var b strings.Builder
	var strippedGoVersion string
	var strippedEsVersion string
	var strippedTransportVersion string

	strippedEsVersion = buildStrippedVersion(Version)
	strippedGoVersion = buildStrippedVersion(runtime.Version())

	if _, ok := transport.(*elastictransport.Client); ok {
		strippedTransportVersion = buildStrippedVersion(tpversion.Transport)
	} else {
		strippedTransportVersion = strippedEsVersion
	}

	var duos = [][]string{
		{
			"es",
			strippedEsVersion,
		},
		{
			"go",
			strippedGoVersion,
		},
		{
			"t",
			strippedTransportVersion,
		},
		{
			"hc",
			strippedGoVersion,
		},
	}

	var arr []string
	for _, duo := range duos {
		arr = append(arr, strings.Join(duo, "="))
	}
	b.WriteString(strings.Join(arr, ","))

	return b.String()
}

func buildStrippedVersion(version string) string {
	v := reMetaVersion.FindStringSubmatch(version)

	if len(v) == 3 && !strings.Contains(version, "devel") {
		switch {
		case v[2] != "":
			return v[1] + "p"
		default:
			return v[1]
		}
	}

	return "0.0p"
}

const autoDrainingMaxBytes = 512 * 1024

type autoDrainingReader struct {
	io.ReadCloser
}

func (a *autoDrainingReader) Close() error {
	_, _ = io.Copy(io.Discard, io.LimitReader(a.ReadCloser, autoDrainingMaxBytes))
	return a.ReadCloser.Close()
}
