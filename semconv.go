package oteldisgo

import (
	"github.com/disgoorg/disgo/discord"
	"go.opentelemetry.io/otel/attribute"
)

// Metric instrument names.
const (
	MetricDiscordInteractionDuration = "discord.interaction.duration"
	MetricDiscordInteractionActive   = "discord.interaction.active"
)

// Span and metric attribute keys.
const (
	DiscordInteractionTypeKey          = attribute.Key("discord.interaction.type")
	DiscordInteractionIDKey            = attribute.Key("discord.interaction.id")
	DiscordInteractionApplicationIDKey = attribute.Key("discord.interaction.application.id")
	DiscordInteractionUserIDKey        = attribute.Key("discord.interaction.user.id")
	DiscordInteractionChannelIDKey     = attribute.Key("discord.interaction.channel.id")
	DiscordInteractionGuildIDKey       = attribute.Key("discord.interaction.guild.id")
	DiscordInteractionCreatedAtKey     = attribute.Key("discord.interaction.created_at")
	DiscordInteractionNameKey          = attribute.Key("discord.interaction.name")

	DiscordInteractionCommandIDKey              = attribute.Key("discord.interaction.command.id")
	DiscordInteractionCommandNameKey            = attribute.Key("discord.interaction.command.name")
	DiscordInteractionCommandGuildIDKey         = attribute.Key("discord.interaction.command.guild.id")
	DiscordInteractionCommandSubcommandKey      = attribute.Key("discord.interaction.command.subcommand")
	DiscordInteractionCommandSubcommandGroupKey = attribute.Key("discord.interaction.command.subcommand_group")
	DiscordInteractionCommandPathKey            = attribute.Key("discord.interaction.command.path")
	DiscordInteractionCommandUserIDKey          = attribute.Key("discord.interaction.command.user.id")
	DiscordInteractionCommandMessageIDKey       = attribute.Key("discord.interaction.command.message.id")

	DiscordInteractionComponentTypeKey     = attribute.Key("discord.interaction.component.type")
	DiscordInteractionComponentCustomIDKey = attribute.Key("discord.interaction.component.custom_id")

	DiscordInteractionModalCustomIDKey = attribute.Key("discord.interaction.modal.custom_id")
)

// Enum values for discord.interaction.type.
var (
	DiscordInteractionTypePing               = DiscordInteractionTypeKey.String("ping")
	DiscordInteractionTypeApplicationCommand = DiscordInteractionTypeKey.String("application_command")
	DiscordInteractionTypeComponent          = DiscordInteractionTypeKey.String("component")
	DiscordInteractionTypeAutocomplete       = DiscordInteractionTypeKey.String("autocomplete")
	DiscordInteractionTypeModalSubmit        = DiscordInteractionTypeKey.String("modal_submit")
	DiscordInteractionTypeUnknown            = DiscordInteractionTypeKey.String("unknown")
)

// Enum values for discord.interaction.component.type.
var (
	DiscordInteractionComponentTypeButton                = DiscordInteractionComponentTypeKey.String("button")
	DiscordInteractionComponentTypeMenuActionItem        = DiscordInteractionComponentTypeKey.String("menu_action_item")
	DiscordInteractionComponentTypeStringSelectMenu      = DiscordInteractionComponentTypeKey.String("string_select_menu")
	DiscordInteractionComponentTypeUserSelectMenu        = DiscordInteractionComponentTypeKey.String("user_select_menu")
	DiscordInteractionComponentTypeRoleSelectMenu        = DiscordInteractionComponentTypeKey.String("role_select_menu")
	DiscordInteractionComponentTypeMentionableSelectMenu = DiscordInteractionComponentTypeKey.String("mentionable_select_menu")
	DiscordInteractionComponentTypeChannelSelectMenu     = DiscordInteractionComponentTypeKey.String("channel_select_menu")
	DiscordInteractionComponentTypeUnknown               = DiscordInteractionComponentTypeKey.String("unknown")
)

func DiscordInteractionID(val string) attribute.KeyValue {
	return DiscordInteractionIDKey.String(val)
}

func DiscordInteractionApplicationID(val string) attribute.KeyValue {
	return DiscordInteractionApplicationIDKey.String(val)
}

func DiscordInteractionUserID(val string) attribute.KeyValue {
	return DiscordInteractionUserIDKey.String(val)
}

func DiscordInteractionChannelID(val string) attribute.KeyValue {
	return DiscordInteractionChannelIDKey.String(val)
}

func DiscordInteractionGuildID(val string) attribute.KeyValue {
	return DiscordInteractionGuildIDKey.String(val)
}

func DiscordInteractionCreatedAt(val string) attribute.KeyValue {
	return DiscordInteractionCreatedAtKey.String(val)
}

func DiscordInteractionName(val string) attribute.KeyValue {
	return DiscordInteractionNameKey.String(val)
}

func DiscordInteractionCommandID(val string) attribute.KeyValue {
	return DiscordInteractionCommandIDKey.String(val)
}

func DiscordInteractionCommandName(val string) attribute.KeyValue {
	return DiscordInteractionCommandNameKey.String(val)
}

func DiscordInteractionCommandGuildID(val string) attribute.KeyValue {
	return DiscordInteractionCommandGuildIDKey.String(val)
}

func DiscordInteractionCommandSubcommand(val string) attribute.KeyValue {
	return DiscordInteractionCommandSubcommandKey.String(val)
}

func DiscordInteractionCommandSubcommandGroup(val string) attribute.KeyValue {
	return DiscordInteractionCommandSubcommandGroupKey.String(val)
}

func DiscordInteractionCommandPath(val string) attribute.KeyValue {
	return DiscordInteractionCommandPathKey.String(val)
}

func DiscordInteractionCommandUserID(val string) attribute.KeyValue {
	return DiscordInteractionCommandUserIDKey.String(val)
}

func DiscordInteractionCommandMessageID(val string) attribute.KeyValue {
	return DiscordInteractionCommandMessageIDKey.String(val)
}

func DiscordInteractionComponentCustomID(val string) attribute.KeyValue {
	return DiscordInteractionComponentCustomIDKey.String(val)
}

func DiscordInteractionModalCustomID(val string) attribute.KeyValue {
	return DiscordInteractionModalCustomIDKey.String(val)
}

func interactionTypeAttr(t discord.InteractionType) attribute.KeyValue {
	switch t {
	case discord.InteractionTypePing:
		return DiscordInteractionTypePing
	case discord.InteractionTypeApplicationCommand:
		return DiscordInteractionTypeApplicationCommand
	case discord.InteractionTypeComponent:
		return DiscordInteractionTypeComponent
	case discord.InteractionTypeAutocomplete:
		return DiscordInteractionTypeAutocomplete
	case discord.InteractionTypeModalSubmit:
		return DiscordInteractionTypeModalSubmit
	default:
		return DiscordInteractionTypeUnknown
	}
}

func componentTypeAttr(t discord.ComponentType) attribute.KeyValue {
	switch t {
	case discord.ComponentTypeButton:
		return DiscordInteractionComponentTypeButton
	case discord.ComponentTypeMenuActionItem:
		return DiscordInteractionComponentTypeMenuActionItem
	case discord.ComponentTypeStringSelectMenu:
		return DiscordInteractionComponentTypeStringSelectMenu
	case discord.ComponentTypeUserSelectMenu:
		return DiscordInteractionComponentTypeUserSelectMenu
	case discord.ComponentTypeRoleSelectMenu:
		return DiscordInteractionComponentTypeRoleSelectMenu
	case discord.ComponentTypeMentionableSelectMenu:
		return DiscordInteractionComponentTypeMentionableSelectMenu
	case discord.ComponentTypeChannelSelectMenu:
		return DiscordInteractionComponentTypeChannelSelectMenu
	default:
		return DiscordInteractionComponentTypeUnknown
	}
}
