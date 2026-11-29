package taptap

import (
	"net/http"
	"time"

	"connectrpc.com/connect"

	bankingconnect "github.com/TapTap-Pay/sdk-go/gen/taptap/banking/programmatic/v1/programmaticv1connect"
	developerconnect "github.com/TapTap-Pay/sdk-go/gen/taptap/developer/programmatic/v1/programmaticv1connect"
	invoicingconnect "github.com/TapTap-Pay/sdk-go/gen/taptap/invoicing/programmatic/v1/programmaticv1connect"
	marketplaceconnect "github.com/TapTap-Pay/sdk-go/gen/taptap/marketplace/programmatic/v1/programmaticv1connect"
	paymentconnect "github.com/TapTap-Pay/sdk-go/gen/taptap/payment/programmatic/v1/programmaticv1connect"
)

// Environment URLs. CI rewrites these from secrets at release time.
const (
	ProdBaseURL    = "https://api.usetaptap.com/"
	SandboxBaseURL = "https://api.usetaptap.dev/"
)

// Options configures a Client. APIKey is required; everything else has
// sensible defaults.
type Options struct {
	// APIKey is the secret key minted in the dashboard.
	APIKey string

	// Mode selects the environment: "production" (default) or "sandbox".
	// Ignored when BaseURL is set explicitly.
	Mode string

	// BaseURL overrides the API endpoint. When empty, resolved from Mode.
	BaseURL string

	// HTTPClient is used for transport. Leave nil for a sensible
	// default (60s timeout). Pass your own to share connection pools
	// or to plug in observability.
	HTTPClient *http.Client

	// MaxRetries caps automatic retries on transient errors
	// (Unavailable, DeadlineExceeded, ResourceExhausted, network
	// failures). Zero disables retries; default is 3.
	MaxRetries int

	// RetryBaseDelay is the initial backoff between retries; each
	// subsequent attempt doubles the delay (with jitter). Defaults to
	// 500ms.
	RetryBaseDelay time.Duration

	// UserAgent is appended to the SDK's own User-Agent header. Useful
	// for identifying your integration in support requests.
	UserAgent string
}

// Client is the entry point for the TapTap-Pay SDK. Construct one with
// New; the per-service sub-clients are safe for concurrent use.
type Client struct {
	Banking          bankingconnect.BankingServiceClient
	CheckoutSessions paymentconnect.CheckoutSessionServiceClient
	Customers        paymentconnect.CustomerServiceClient
	InboundDocuments invoicingconnect.InboundDocumentServiceClient
	Invoices         invoicingconnect.InvoiceServiceClient
	PaymentLinks     paymentconnect.PaymentLinkServiceClient
	Payments         paymentconnect.PaymentServiceClient
	Refunds          paymentconnect.RefundServiceClient
	Subvendors       marketplaceconnect.SubvendorServiceClient
	Transactions     paymentconnect.TransactionServiceClient
	Wallets          paymentconnect.WalletServiceClient
	Webhooks         developerconnect.WebhookServiceClient
}

// New constructs a Client. APIKey is required; everything else is
// optional. Panics if APIKey is empty — there's no recovery path and
// catching it later would just delay the failure to the first request.
func New(opts Options) *Client {
	if opts.APIKey == "" {
		panic("taptap: Options.APIKey is required")
	}

	baseURL := opts.BaseURL
	if baseURL == "" {
		if opts.Mode == "sandbox" {
			baseURL = SandboxBaseURL
		} else {
			baseURL = ProdBaseURL
		}
	}

	httpClient := opts.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 60 * time.Second}
	}

	maxRetries := opts.MaxRetries
	if maxRetries == 0 {
		maxRetries = 3
	}

	baseDelay := opts.RetryBaseDelay
	if baseDelay == 0 {
		baseDelay = 500 * time.Millisecond
	}

	clientOpts := connect.WithClientOptions(
		connect.WithInterceptors(
			newUserAgentInterceptor(opts.UserAgent),
			newAuthInterceptor(opts.APIKey),
			newRetryInterceptor(maxRetries, baseDelay),
		),
	)

	return &Client{
		Banking:          bankingconnect.NewBankingServiceClient(httpClient, baseURL, clientOpts),
		CheckoutSessions: paymentconnect.NewCheckoutSessionServiceClient(httpClient, baseURL, clientOpts),
		Customers:        paymentconnect.NewCustomerServiceClient(httpClient, baseURL, clientOpts),
		InboundDocuments: invoicingconnect.NewInboundDocumentServiceClient(httpClient, baseURL, clientOpts),
		Invoices:         invoicingconnect.NewInvoiceServiceClient(httpClient, baseURL, clientOpts),
		PaymentLinks:     paymentconnect.NewPaymentLinkServiceClient(httpClient, baseURL, clientOpts),
		Payments:         paymentconnect.NewPaymentServiceClient(httpClient, baseURL, clientOpts),
		Refunds:          paymentconnect.NewRefundServiceClient(httpClient, baseURL, clientOpts),
		Subvendors:       marketplaceconnect.NewSubvendorServiceClient(httpClient, baseURL, clientOpts),
		Transactions:     paymentconnect.NewTransactionServiceClient(httpClient, baseURL, clientOpts),
		Wallets:          paymentconnect.NewWalletServiceClient(httpClient, baseURL, clientOpts),
		Webhooks:         developerconnect.NewWebhookServiceClient(httpClient, baseURL, clientOpts),
	}
}
