package paycloudhelper

import "time"

func hasAnyTraceKey(d TransactionTrace) bool {
	return d.TrxId != 0 || d.TrxNo != "" || d.TrxReferenceNo != "" || d.TrxPayCode1 != "" ||
		d.TicketId != "" || d.MerchantCode != "" || d.MId != 0 || d.TransferId != 0 || d.PartnerReferenceNo != ""
}

// LogTransactionTrace publishes one trace event on the per-transaction audit
// queue (the same publisher as LogAuditTrailTrx). Best-effort, non-blocking.
// A record with no event or no transaction key is skipped.
func LogTransactionTrace(data TransactionTrace) {
	if !auditTrxEnabled.Load() || auditTrxPublisher == nil {
		return
	}
	if data.Event == "" || !hasAnyTraceKey(data) {
		LogW("[LogTransactionTrace] skipped: event=%q has no transaction key", data.Event)
		return
	}
	if data.V == 0 {
		data.V = 1
		if data.Domain == TraceDomainFundtransfer {
			data.V = 2
		}
	}
	if data.Kind == "" {
		data.Kind = TraceKindHop
	}
	if data.Service == "" {
		data.Service = GetAppName()
	}
	if data.EventTime == "" {
		data.EventTime = time.Now().Format(time.RFC3339Nano)
	}
	auditTrxPublisher.Submit(MessagePayloadAudit{
		Id:       nextAuditID(),
		Command:  CmdTransactionTrace,
		Time:     time.Now().Format(time.DateTime),
		ModuleId: GetAppName(),
		Data:     data,
	})
}

// FinishSpan stamps a finished span: EventTime is the span end, StartTime is
// end minus elapsed, both RFC3339Nano in end's own offset. For non-milestone
// records DurationMs is elapsed rounded up to whole milliseconds with a floor
// of 1 ms, so a measured sub-millisecond hop is never stored as 0 (which the
// omitempty tag would drop). Call it only on hops that measure a duration; a
// hop that never measures keeps no durationMs and must not call it.
func (t *TransactionTrace) FinishSpan(end time.Time, elapsed time.Duration) {
	if elapsed < 0 {
		elapsed = 0
	}
	t.EventTime = end.Format(time.RFC3339Nano)
	t.StartTime = end.Add(-elapsed).Format(time.RFC3339Nano)
	if t.Kind == TraceKindMilestone {
		return
	}
	ms := int64((elapsed + time.Millisecond - 1) / time.Millisecond)
	if ms < 1 {
		ms = 1
	}
	t.DurationMs = ms
}
