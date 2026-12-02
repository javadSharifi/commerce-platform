package payments

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// MockPaymentProvider is an in-memory test adapter for payment gateway operations.
type MockPaymentProvider struct {
	mu                       sync.Mutex
	RequestCalls             []PaymentRequest
	VerifyCalls              []VerifyRequest
	CorrelateCalls           []string
	SimulateTimeout          bool
	SimulatePostSendTimeout  bool
	SimulateNetworkError     bool
	SimulateGatewayRejection bool
	SupportsCorrelation      bool
	GatewayErrorMessage      string
	FixedAuthority           string
	CustomRequestHandler     func(ctx context.Context, req PaymentRequest) (*PaymentResponse, error)
	CustomVerifyHandler      func(ctx context.Context, req VerifyRequest) (*VerifyResponse, error)
	CustomCorrelateHandler   func(ctx context.Context, clientReference string, amountRials int64) (*PaymentResponse, error)
	correlatedResponses      map[string]*PaymentResponse
}

func NewMockPaymentProvider() *MockPaymentProvider {
	return &MockPaymentProvider{
		RequestCalls:        make([]PaymentRequest, 0),
		VerifyCalls:         make([]VerifyRequest, 0),
		CorrelateCalls:      make([]string, 0),
		correlatedResponses: make(map[string]*PaymentResponse),
	}
}

func (m *MockPaymentProvider) Name() string {
	return "mock"
}

func (m *MockPaymentProvider) Capabilities() ProviderCapabilities {
	m.mu.Lock()
	defer m.mu.Unlock()
	return ProviderCapabilities{CorrelatesInitiation: m.SupportsCorrelation}
}

func (m *MockPaymentProvider) RequestPayment(ctx context.Context, req PaymentRequest) (*PaymentResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.RequestCalls = append(m.RequestCalls, req)

	if m.CustomRequestHandler != nil {
		return m.CustomRequestHandler(ctx, req)
	}

	if m.SimulateTimeout {
		return nil, ErrGatewayTimeout
	}

	if m.SimulateNetworkError {
		return nil, ErrGatewayUnavailable
	}

	if m.SimulateGatewayRejection {
		return nil, ErrGatewayRejected
	}

	if m.SupportsCorrelation && req.ClientReference != "" {
		if existing, ok := m.correlatedResponses[req.ClientReference]; ok {
			if m.SimulatePostSendTimeout {
				return nil, ErrGatewayTimeout
			}
			return existing, nil
		}
	}

	authority := m.FixedAuthority
	if authority == "" {
		bytes := make([]byte, 16)
		_, _ = rand.Read(bytes)
		authority = "mock_auth_" + hex.EncodeToString(bytes)
	}

	resp := &PaymentResponse{
		Authority:  authority,
		PaymentURL: "https://test-pay.example.com/mock-gateway?authority=" + authority,
		FeeRials:   0,
	}
	if req.ClientReference != "" {
		if m.correlatedResponses == nil {
			m.correlatedResponses = make(map[string]*PaymentResponse)
		}
		m.correlatedResponses[req.ClientReference] = resp
	}
	if m.SimulatePostSendTimeout {
		return nil, ErrGatewayTimeout
	}

	return resp, nil
}

func (m *MockPaymentProvider) CorrelateInitiation(ctx context.Context, clientReference string, amountRials int64) (*PaymentResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.CorrelateCalls = append(m.CorrelateCalls, clientReference)
	if m.CustomCorrelateHandler != nil {
		return m.CustomCorrelateHandler(ctx, clientReference, amountRials)
	}
	if !m.SupportsCorrelation {
		return nil, ErrGatewayAttemptNotCreated
	}
	if m.SimulateTimeout || m.SimulatePostSendTimeout {
		return nil, ErrGatewayTimeout
	}
	if m.SimulateNetworkError {
		return nil, ErrGatewayUnavailable
	}
	if resp, ok := m.correlatedResponses[clientReference]; ok {
		return resp, nil
	}
	return nil, ErrGatewayAttemptNotCreated
}

func (m *MockPaymentProvider) VerifyPayment(ctx context.Context, req VerifyRequest) (*VerifyResponse, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.VerifyCalls = append(m.VerifyCalls, req)

	if m.CustomVerifyHandler != nil {
		return m.CustomVerifyHandler(ctx, req)
	}

	if m.SimulateTimeout {
		return nil, ErrGatewayTimeout
	}

	if m.SimulateNetworkError {
		return nil, ErrGatewayUnavailable
	}

	if m.SimulateGatewayRejection {
		return nil, ErrGatewayRejected
	}

	return &VerifyResponse{
		RefID:    "mock_ref_12345678",
		Code:     100,
		FeeRials: 0,
		CardPan:  "502229******1234",
		CardHash: "mock_card_hash_xyz",
	}, nil
}
