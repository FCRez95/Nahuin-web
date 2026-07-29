package transport

import "sync"

var (
	ErrGlobalDeliveryEntryLimit = ErrOutboxEntryLimit
	ErrGlobalDeliveryByteLimit  = ErrOutboxByteLimit
)

type globalDeliveryBudget struct {
	mu sync.Mutex

	maxEntries  int
	maxBytes    int
	entries     int
	bytes       int
	peakEntries int
	peakBytes   int
	classes     [3]budgetClassTotals
}

func newGlobalDeliveryBudget(config SemanticDeliveryConfig) *globalDeliveryBudget {
	return &globalDeliveryBudget{
		maxEntries: config.GlobalMaxEntries,
		maxBytes:   config.GlobalMaxBytes,
	}
}

func (b *globalDeliveryBudget) tryReserve(
	class deliveryClass,
	entries int,
	logicalBytes int,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if entries > b.maxEntries-b.entries {
		return ErrGlobalDeliveryEntryLimit
	}
	if logicalBytes > b.maxBytes-b.bytes {
		return ErrGlobalDeliveryByteLimit
	}
	b.entries += entries
	b.bytes += logicalBytes
	b.classes[class].entries += entries
	b.classes[class].bytes += logicalBytes
	if b.entries > b.peakEntries {
		b.peakEntries = b.entries
	}
	if b.bytes > b.peakBytes {
		b.peakBytes = b.bytes
	}
	return nil
}

func (b *globalDeliveryBudget) tryResize(
	class deliveryClass,
	delta int,
) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if delta > b.maxBytes-b.bytes {
		return ErrGlobalDeliveryByteLimit
	}
	b.bytes += delta
	b.classes[class].bytes += delta
	if b.bytes > b.peakBytes {
		b.peakBytes = b.bytes
	}
	return nil
}

func (b *globalDeliveryBudget) release(
	class deliveryClass,
	entries int,
	logicalBytes int,
) {
	b.mu.Lock()
	b.entries -= entries
	b.bytes -= logicalBytes
	b.classes[class].entries -= entries
	b.classes[class].bytes -= logicalBytes
	b.mu.Unlock()
}

func (b *globalDeliveryBudget) snapshot() globalDeliveryBudgetSnapshot {
	b.mu.Lock()
	defer b.mu.Unlock()
	return globalDeliveryBudgetSnapshot{
		Entries:     b.entries,
		Bytes:       b.bytes,
		PeakEntries: b.peakEntries,
		PeakBytes:   b.peakBytes,
		Classes:     b.classes,
	}
}

type globalDeliveryBudgetSnapshot struct {
	Entries     int
	Bytes       int
	PeakEntries int
	PeakBytes   int
	Classes     [3]budgetClassTotals
}
