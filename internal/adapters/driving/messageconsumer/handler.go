package messageconsumer

import (
	"context"

	"github.com/IBM/sarama"
)

// traceHeader is the Kafka header the producer writes the trace id in
// (internal/infrastructure/traceid.KafkaHeader).
const traceHeader = "trace_id"

// tracer is what the handler needs from the tracing use case.
type tracer interface {
	Start(ctx context.Context, incoming string) (context.Context, string)
}

// Handler turns consumed messages into use case calls.
type Handler struct {
	tracer tracer
}

// NewHandler builds the handler. The messaging registry needs it before the use
// cases exist, so bootstrap hands the tracing use case over with SetTracer
// before consuming starts.
func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) SetTracer(t tracer) { h.tracer = t }

func (h *Handler) Setup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) Cleanup(sarama.ConsumerGroupSession) error {
	return nil
}

func (h *Handler) ConsumeClaim(
	session sarama.ConsumerGroupSession,
	claim sarama.ConsumerGroupClaim,
) error {
	for msg := range claim.Messages() {
		ctx, _ := h.tracer.Start(session.Context(), traceHeaderOf(msg))
		h.handle(ctx, msg)
		session.MarkMessage(msg, "done")
	}
	return nil
}

// handle is where a message is turned into a use case call, by msg.Topic; ctx
// carries the trace the producer started.
func (h *Handler) handle(context.Context, *sarama.ConsumerMessage) {}

// traceHeaderOf returns the trace id the producer sent, or "".
func traceHeaderOf(msg *sarama.ConsumerMessage) string {
	for _, hd := range msg.Headers {
		if string(hd.Key) == traceHeader {
			return string(hd.Value)
		}
	}
	return ""
}
