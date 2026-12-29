package payment

import "fmt"

func New(cfg *Config) (*PaymentService, error) {
	service := &PaymentService{
		cfg: cfg,
	}

	return service, nil
}

func (ps *PaymentService) Processors() map[string]*ProcessorInfo {
	list := map[string]*ProcessorInfo{}

	for key, pp := range ps.cfg.Processors {
		list[key] = pp.Info()
	}

	return list
}

func (ps *PaymentService) Pay(processorKey string, amountUSDCents int64, data any) (*Result, error) {
	// 1. Check if the payment processor exists.
	if _, ok := ps.cfg.Processors[processorKey]; !ok {
		return nil, fmt.Errorf("payment processor \"%s\" not found", processorKey)
	}

	// 2. Get the processor.
	processor := ps.cfg.Processors[processorKey]

	// 3. Process the payment.
	return processor.Process(amountUSDCents, data)
}

func (ps *PaymentService) HasProcessor(processorKey string) bool {
	_, ok := ps.cfg.Processors[processorKey]
	return ok
}
