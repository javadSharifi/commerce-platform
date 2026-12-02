package payments

func (s *Service) SetInitiationTestHooks(beforeGateway, beforeComplete func() error) {
	s.beforeGatewayRequestHook = beforeGateway
	s.beforeCompleteAttemptHook = beforeComplete
}

func (s *Service) SetCallbackCommitHook(fn func(stage string) error) {
	s.beforeCallbackCommitHook = fn
}
