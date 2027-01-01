package oteldisgo

import (
	"fmt"
	"runtime/debug"
	"time"

	"github.com/disgoorg/disgo/discord"
	"github.com/disgoorg/disgo/handler"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	otelmetric "go.opentelemetry.io/otel/metric"
	semconv "go.opentelemetry.io/otel/semconv/v1.43.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

const Module = "github.com/disgoorg/oteldisgo"

var Version = getVersion()

func getVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if ok {
		for _, dep := range bi.Deps {
			if dep.Path == Module {
				if dep.Replace != nil {
					dep = dep.Replace
				}
				if dep.Version != "" && dep.Version != "(devel)" {
					return dep.Version
				}
				return ""
			}
		}
	}
	return ""
}

type panicError struct {
	value any
}

func (e panicError) Error() string {
	return fmt.Sprintf("panic: %v", e.value)
}

func (panicError) ErrorType() string {
	return "panic"
}

func Middleware(opts ...ConfigOpt) handler.Middleware {
	cfg := defaultConfig()
	cfg.apply(opts)

	var tracerOpts []oteltrace.TracerOption
	var meterOpts []otelmetric.MeterOption
	if Version != "" {
		tracerOpts = append(tracerOpts, oteltrace.WithInstrumentationVersion(Version))
		meterOpts = append(meterOpts, otelmetric.WithInstrumentationVersion(Version))
	}

	tracer := cfg.TracerProvider.Tracer(Module, tracerOpts...)
	meter := cfg.MeterProvider.Meter(Module, meterOpts...)

	durationHistogram, err := meter.Float64Histogram(
		"discord.interaction.duration",
		otelmetric.WithDescription("Duration of Discord interaction handling."),
		otelmetric.WithUnit("s"),
		otelmetric.WithExplicitBucketBoundaries(0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10),
	)
	if err != nil {
		otel.Handle(err)
	}

	interactionCounter, err := meter.Int64Counter(
		"discord.interaction.count",
		otelmetric.WithDescription("Total number of Discord interactions handled."),
		otelmetric.WithUnit("{interaction}"),
	)
	if err != nil {
		otel.Handle(err)
	}

	activeInteractions, err := meter.Int64UpDownCounter(
		"discord.interaction.active",
		otelmetric.WithDescription("Number of currently active Discord interactions being handled."),
		otelmetric.WithUnit("{interaction}"),
	)
	if err != nil {
		otel.Handle(err)
	}

	startOpts := make([]oteltrace.SpanStartOption, 0, len(cfg.SpanStartOptions)+2)
	startOpts = append(startOpts, oteltrace.WithSpanKind(oteltrace.SpanKindServer))
	if len(cfg.Attributes) > 0 {
		startOpts = append(startOpts, oteltrace.WithAttributes(cfg.Attributes...))
	}
	startOpts = append(startOpts, cfg.SpanStartOptions...)

	return func(handler handler.Handler) handler.Handler {
		h := &otelHandler{
			handler:            handler,
			tracer:             tracer,
			meter:              meter,
			filter:             cfg.Filter,
			spanNameFormatter:  cfg.SpanNameFormatter,
			spanStartOptions:   startOpts,
			durationHistogram:  durationHistogram,
			interactionCounter: interactionCounter,
			activeInteractions: activeInteractions,
		}
		return h.Handle
	}
}

type otelHandler struct {
	handler            handler.Handler
	tracer             oteltrace.Tracer
	meter              otelmetric.Meter
	filter             FilterFunc
	spanNameFormatter  SpanNameFormatter
	spanStartOptions   []oteltrace.SpanStartOption
	durationHistogram  otelmetric.Float64Histogram
	interactionCounter otelmetric.Int64Counter
	activeInteractions otelmetric.Int64UpDownCounter
}

func activeAttrSet(t discord.InteractionType) otelmetric.MeasurementOption {
	return otelmetric.WithAttributeSet(attribute.NewSet(attribute.Int("interaction.type", int(t))))
}

var activeInteractionAttrs = map[discord.InteractionType]otelmetric.MeasurementOption{
	discord.InteractionTypePing:               activeAttrSet(discord.InteractionTypePing),
	discord.InteractionTypeApplicationCommand: activeAttrSet(discord.InteractionTypeApplicationCommand),
	discord.InteractionTypeComponent:          activeAttrSet(discord.InteractionTypeComponent),
	discord.InteractionTypeAutocomplete:       activeAttrSet(discord.InteractionTypeAutocomplete),
	discord.InteractionTypeModalSubmit:        activeAttrSet(discord.InteractionTypeModalSubmit),
}

func (h *otelHandler) Handle(e *handler.InteractionEvent) (err error) {
	if h.filter != nil && !h.filter(e) {
		return h.handler(e)
	}

	interactionType := e.Type()
	spanName := h.spanNameFormatter(e)

	ctx, span := h.tracer.Start(e.Ctx, spanName, h.spanStartOptions...)
	e.Ctx = ctx

	if span.IsRecording() {
		span.SetAttributes(interactionAttributes(e)...)
	}

	activeAttrs, ok := activeInteractionAttrs[interactionType]
	if !ok {
		activeAttrs = activeAttrSet(interactionType)
	}
	h.activeInteractions.Add(ctx, 1, activeAttrs)

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()

		panicked := recover()
		didPanic := panicked != nil

		// Route pattern (e.Pattern) is populated by disgo's router during h.handler(e),
		// so refresh the span name afterwards when it changes.
		if e.Pattern != "" {
			if updated := h.spanNameFormatter(e); updated != spanName {
				spanName = updated
				span.SetName(spanName)
			}
		}

		var recordedErr error
		if didPanic {
			if rErr, ok := panicked.(error); ok {
				recordedErr = rErr
			} else {
				recordedErr = panicError{value: panicked}
			}
		} else {
			recordedErr = err
		}

		status := "ok"
		var metricAttrBuf [4]attribute.KeyValue
		metricAttrBuf[0] = attribute.Int("interaction.type", int(interactionType))
		metricAttrBuf[1] = attribute.String("interaction.name", spanName)
		n := 2

		if recordedErr != nil {
			status = "error"
			span.RecordError(recordedErr)
			span.SetStatus(codes.Error, recordedErr.Error())
			errorTypeAttr := semconv.ErrorType(recordedErr)
			span.SetAttributes(errorTypeAttr)
			metricAttrBuf[n] = errorTypeAttr
			n++
		}

		metricAttrBuf[n] = attribute.String("interaction.status", status)
		n++
		metricAttrs := otelmetric.WithAttributeSet(attribute.NewSet(metricAttrBuf[:n]...))

		h.durationHistogram.Record(ctx, duration, metricAttrs)
		h.interactionCounter.Add(ctx, 1, metricAttrs)
		h.activeInteractions.Add(ctx, -1, activeAttrs)
		span.End()

		if didPanic {
			panic(panicked)
		}
	}()

	err = h.handler(e)
	return err
}

func interactionAttributes(e *handler.InteractionEvent) []attribute.KeyValue {
	attr := make([]attribute.KeyValue, 0, 13)

	switch i := e.Interaction.(type) {
	case discord.ApplicationCommandInteraction:
		switch d := i.Data.(type) {
		case discord.SlashCommandInteractionData:
			if d.SubCommandName != nil {
				attr = append(attr, attribute.String("interaction.command.subcommand", *d.SubCommandName))
			}
			if d.SubCommandGroupName != nil {
				attr = append(attr, attribute.String("interaction.command.subcommandgroup", *d.SubCommandGroupName))
			}
			attr = append(attr, attribute.String("interaction.command.path", d.CommandPath()))
		case discord.UserCommandInteractionData:
			attr = append(attr, attribute.String("interaction.command.user.id", d.TargetID().String()))
		case discord.MessageCommandInteractionData:
			attr = append(attr, attribute.String("interaction.command.message.id", d.TargetID().String()))
		}
		attr = append(attr,
			attribute.String("interaction.command.name", i.Data.CommandName()),
			attribute.String("interaction.command.id", i.Data.CommandID().String()),
		)
		if i.Data.GuildID() != nil {
			attr = append(attr, attribute.String("interaction.command.guild.id", i.Data.GuildID().String()))
		}
	case discord.AutocompleteInteraction:
		if i.Data.SubCommandName != nil {
			attr = append(attr, attribute.String("interaction.command.subcommand", *i.Data.SubCommandName))
		}
		if i.Data.SubCommandGroupName != nil {
			attr = append(attr, attribute.String("interaction.command.subcommandgroup", *i.Data.SubCommandGroupName))
		}
		attr = append(attr,
			attribute.String("interaction.command.path", i.Data.CommandPath()),
			attribute.String("interaction.command.name", i.Data.CommandName),
			attribute.String("interaction.command.id", i.Data.CommandID.String()),
		)
		if i.Data.GuildID != nil {
			attr = append(attr, attribute.String("interaction.command.guild.id", i.Data.GuildID.String()))
		}
	case discord.ComponentInteraction:
		attr = append(attr,
			attribute.Int("interaction.component.type", int(i.Data.Type())),
			attribute.String("interaction.component.customid", i.Data.CustomID()),
		)
	case discord.ModalSubmitInteraction:
		attr = append(attr,
			attribute.String("interaction.modal.customid", i.Data.CustomID),
		)
	}

	attr = append(attr,
		attribute.Int("interaction.type", int(e.Type())),
		attribute.String("interaction.id", e.ID().String()),
		attribute.String("interaction.application.id", e.ApplicationID().String()),
		attribute.String("interaction.user.id", e.User().ID.String()),
		attribute.String("interaction.createdat", e.CreatedAt().String()),
	)
	if e.Channel().MessageChannel != nil {
		attr = append(attr, attribute.String("interaction.channel.id", e.Channel().ID().String()))
	}
	if e.GuildID() != nil {
		attr = append(attr, attribute.String("interaction.guild.id", e.GuildID().String()))
	}
	return attr
}

func defaultSpanNameFormatter(e *handler.InteractionEvent) string {
	var spanPrefix string
	switch i := e.Interaction.(type) {
	case discord.ApplicationCommandInteraction:
		switch i.Data.(type) {
		case discord.SlashCommandInteractionData:
			spanPrefix = "SlashCommand"
		case discord.UserCommandInteractionData:
			spanPrefix = "UserCommand"
		case discord.MessageCommandInteractionData:
			spanPrefix = "MessageCommand"
		case discord.EntryPointCommandInteractionData:
			spanPrefix = "EntryPointCommand"
		default:
			spanPrefix = "ApplicationCommand"
		}
		if e.Pattern != "" {
			return spanPrefix + ": " + e.Pattern
		}
		if d, ok := i.Data.(discord.SlashCommandInteractionData); ok {
			return spanPrefix + ": " + d.CommandPath()
		}
		return spanPrefix + ": /" + i.Data.CommandName()
	case discord.AutocompleteInteraction:
		if e.Pattern != "" {
			return "Autocomplete: " + e.Pattern
		}
		return "Autocomplete: " + i.Data.CommandPath()
	case discord.ComponentInteraction:
		switch i.Data.(type) {
		case discord.ButtonInteractionData:
			if e.Pattern != "" {
				return "Button: " + e.Pattern
			}
			return "Button: unmatched"
		case discord.SelectMenuInteractionData:
			if e.Pattern != "" {
				return "SelectMenu: " + e.Pattern
			}
			return "SelectMenu: unmatched"
		case discord.MenuActionItemInteractionData:
			if e.Pattern != "" {
				return "MenuActionItem: " + e.Pattern
			}
			return "MenuActionItem: unmatched"
		default:
			if e.Pattern != "" {
				return "Component: " + e.Pattern
			}
			return "Component: unmatched"
		}
	case discord.ModalSubmitInteraction:
		if e.Pattern != "" {
			return "ModalSubmit: " + e.Pattern
		}
		return "ModalSubmit: unmatched"
	default:
		return "Unknown"
	}
}
