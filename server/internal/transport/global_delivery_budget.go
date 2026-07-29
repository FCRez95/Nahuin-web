package transport

import (
	"errors"
	"sync/atomic"
)

var (
	ErrGlobalDeliveryEntryLimit = errors.New(
		"global delivery entry limit exceeded",
	)
	ErrGlobalDeliveryByteLimit = errors.New(
		"global delivery byte limit exceeded",
	)
)

type globalDeliveryBudget struct {
	maxEntries int64
	maxBytes   int64

	entries     atomic.Int64
	bytes       atomic.Int64
	peakEntries atomic.Int64
	peakBytes   atomic.Int64
	classes     [3]atomicBudgetClassTotals
	peakClasses [3]atomicBudgetClassTotals

	inFlight            atomicBudgetClassTotals
	peakInFlight        atomicBudgetClassTotals
	inFlightByClass     [3]atomicBudgetClassTotals
	peakInFlightByClass [3]atomicBudgetClassTotals
}

type atomicBudgetClassTotals struct {
	entries atomic.Int64
	bytes   atomic.Int64
}

func newGlobalDeliveryBudget(
	config SemanticDeliveryConfig,
) *globalDeliveryBudget {
	return &globalDeliveryBudget{
		maxEntries: int64(config.GlobalMaxEntries),
		maxBytes:   int64(config.GlobalMaxBytes),
	}
}

func (b *globalDeliveryBudget) tryReserve(
	class deliveryClass,
	entries int,
	logicalBytes int,
) error {
	if b == nil {
		return nil
	}
	entryDelta := int64(entries)
	byteDelta := int64(logicalBytes)
	currentEntries, reserved := reserveBounded(
		&b.entries,
		entryDelta,
		b.maxEntries,
	)
	if !reserved {
		return ErrGlobalDeliveryEntryLimit
	}
	currentBytes, reserved := reserveBounded(
		&b.bytes,
		byteDelta,
		b.maxBytes,
	)
	if !reserved {
		b.entries.Add(-entryDelta)
		return ErrGlobalDeliveryByteLimit
	}

	classEntries := b.classes[class].entries.Add(entryDelta)
	classBytes := b.classes[class].bytes.Add(byteDelta)
	updateAtomicPeak(&b.peakEntries, currentEntries)
	updateAtomicPeak(&b.peakBytes, currentBytes)
	updateAtomicPeak(
		&b.peakClasses[class].entries,
		classEntries,
	)
	updateAtomicPeak(
		&b.peakClasses[class].bytes,
		classBytes,
	)
	return nil
}

func (b *globalDeliveryBudget) tryResize(
	class deliveryClass,
	delta int,
) error {
	if b == nil || delta == 0 {
		return nil
	}
	byteDelta := int64(delta)
	if byteDelta < 0 {
		b.release(class, 0, -delta)
		return nil
	}
	currentBytes, reserved := reserveBounded(
		&b.bytes,
		byteDelta,
		b.maxBytes,
	)
	if !reserved {
		return ErrGlobalDeliveryByteLimit
	}
	classBytes := b.classes[class].bytes.Add(byteDelta)
	updateAtomicPeak(&b.peakBytes, currentBytes)
	updateAtomicPeak(
		&b.peakClasses[class].bytes,
		classBytes,
	)
	return nil
}

func (b *globalDeliveryBudget) markInFlight(
	class deliveryClass,
	entries int,
	logicalBytes int,
) {
	if b == nil {
		return
	}
	entryDelta := int64(entries)
	byteDelta := int64(logicalBytes)
	inFlightEntries := b.inFlight.entries.Add(entryDelta)
	inFlightBytes := b.inFlight.bytes.Add(byteDelta)
	classEntries := b.inFlightByClass[class].entries.Add(entryDelta)
	classBytes := b.inFlightByClass[class].bytes.Add(byteDelta)
	updateAtomicPeak(
		&b.peakInFlight.entries,
		inFlightEntries,
	)
	updateAtomicPeak(
		&b.peakInFlight.bytes,
		inFlightBytes,
	)
	updateAtomicPeak(
		&b.peakInFlightByClass[class].entries,
		classEntries,
	)
	updateAtomicPeak(
		&b.peakInFlightByClass[class].bytes,
		classBytes,
	)
}

func (b *globalDeliveryBudget) resizeInFlight(
	class deliveryClass,
	delta int,
) {
	if b == nil || delta == 0 {
		return
	}
	byteDelta := int64(delta)
	inFlightBytes := b.inFlight.bytes.Add(byteDelta)
	classBytes := b.inFlightByClass[class].bytes.Add(byteDelta)
	if delta > 0 {
		updateAtomicPeak(
			&b.peakInFlight.bytes,
			inFlightBytes,
		)
		updateAtomicPeak(
			&b.peakInFlightByClass[class].bytes,
			classBytes,
		)
	}
}

func (b *globalDeliveryBudget) unmarkInFlight(
	class deliveryClass,
	entries int,
	logicalBytes int,
) {
	if b == nil {
		return
	}
	entryDelta := int64(entries)
	byteDelta := int64(logicalBytes)
	b.inFlightByClass[class].entries.Add(-entryDelta)
	b.inFlightByClass[class].bytes.Add(-byteDelta)
	b.inFlight.entries.Add(-entryDelta)
	b.inFlight.bytes.Add(-byteDelta)
}

func (b *globalDeliveryBudget) release(
	class deliveryClass,
	entries int,
	logicalBytes int,
) {
	if b == nil {
		return
	}
	entryDelta := int64(entries)
	byteDelta := int64(logicalBytes)
	b.classes[class].entries.Add(-entryDelta)
	b.classes[class].bytes.Add(-byteDelta)
	b.entries.Add(-entryDelta)
	b.bytes.Add(-byteDelta)
}

func (b *globalDeliveryBudget) snapshot() globalDeliveryBudgetSnapshot {
	if b == nil {
		return globalDeliveryBudgetSnapshot{}
	}
	var classes [3]budgetClassTotals
	var peakClasses [3]budgetClassTotals
	var inFlightByClass [3]budgetClassTotals
	var peakInFlightByClass [3]budgetClassTotals
	for class := range classes {
		classes[class] = budgetClassTotals{
			entries: int(b.classes[class].entries.Load()),
			bytes:   int(b.classes[class].bytes.Load()),
		}
		peakClasses[class] = budgetClassTotals{
			entries: int(b.peakClasses[class].entries.Load()),
			bytes:   int(b.peakClasses[class].bytes.Load()),
		}
		inFlightByClass[class] = budgetClassTotals{
			entries: int(b.inFlightByClass[class].entries.Load()),
			bytes:   int(b.inFlightByClass[class].bytes.Load()),
		}
		peakInFlightByClass[class] = budgetClassTotals{
			entries: int(
				b.peakInFlightByClass[class].entries.Load(),
			),
			bytes: int(
				b.peakInFlightByClass[class].bytes.Load(),
			),
		}
	}
	return globalDeliveryBudgetSnapshot{
		Entries:     int(b.entries.Load()),
		Bytes:       int(b.bytes.Load()),
		PeakEntries: int(b.peakEntries.Load()),
		PeakBytes:   int(b.peakBytes.Load()),
		Classes:     classes,
		PeakClasses: peakClasses,
		InFlight: budgetClassTotals{
			entries: int(b.inFlight.entries.Load()),
			bytes:   int(b.inFlight.bytes.Load()),
		},
		PeakInFlight: budgetClassTotals{
			entries: int(b.peakInFlight.entries.Load()),
			bytes:   int(b.peakInFlight.bytes.Load()),
		},
		InFlightByClass:     inFlightByClass,
		PeakInFlightByClass: peakInFlightByClass,
	}
}

func reserveBounded(
	counter *atomic.Int64,
	delta int64,
	limit int64,
) (int64, bool) {
	if delta < 0 || delta > limit {
		return 0, false
	}
	for {
		current := counter.Load()
		if current < 0 || delta > limit-current {
			return current, false
		}
		next := current + delta
		if counter.CompareAndSwap(current, next) {
			return next, true
		}
	}
}

func updateAtomicPeak(peak *atomic.Int64, candidate int64) {
	for {
		current := peak.Load()
		if candidate <= current ||
			peak.CompareAndSwap(current, candidate) {
			return
		}
	}
}

func isGlobalDeliveryLimit(err error) bool {
	return errors.Is(err, ErrGlobalDeliveryEntryLimit) ||
		errors.Is(err, ErrGlobalDeliveryByteLimit)
}

type globalDeliveryBudgetSnapshot struct {
	Entries             int
	Bytes               int
	PeakEntries         int
	PeakBytes           int
	Classes             [3]budgetClassTotals
	PeakClasses         [3]budgetClassTotals
	InFlight            budgetClassTotals
	PeakInFlight        budgetClassTotals
	InFlightByClass     [3]budgetClassTotals
	PeakInFlightByClass [3]budgetClassTotals
}
