package service

import (
	"fmt"
	"strings"

	"go.uber.org/zap"
)

// NotificationType defines the type of check-in notification.
type NotificationType string

const (
	NotifyTypeCheckinInstant NotificationType = "checkin_instant"
	NotifyTypeCheckinDay30   NotificationType = "checkin_day30"
	NotifyTypeCheckinDay7    NotificationType = "checkin_day7"
	NotifyTypeTicketUploaded NotificationType = "ticket_uploaded"
)

// NotificationChannel defines the delivery channel.
type NotificationChannel string

const (
	ChannelSMS   NotificationChannel = "sms"
	ChannelInApp NotificationChannel = "in_app"
)

// NotificationMessage represents a rendered notification message.
type NotificationMessage struct {
	Title   string              `json:"title,omitempty"`
	Content string              `json:"content"`
	Link    string              `json:"link,omitempty"`
	Channel NotificationChannel `json:"channel"`
}

// TemplateData holds the variables available for template rendering.
type TemplateData struct {
	OrderID           int64
	UserName          string
	ShipName          string
	SailingNumber     string
	DepartureDate     string
	RoomNumber        string
	CheckinGuideURL   string
	TicketDownloadURL string
}

// NotificationTemplateService manages notification templates for check-in reminders.
// Templates can be customized per cruise ship or sailing. Default templates are provided.
type NotificationTemplateService struct {
	logger *zap.Logger
}

// NewNotificationTemplateService creates a new NotificationTemplateService.
func NewNotificationTemplateService(logger *zap.Logger) *NotificationTemplateService {
	return &NotificationTemplateService{logger: logger}
}

// RenderNotification renders a notification message from a template type and data.
func (s *NotificationTemplateService) RenderNotification(
	notifyType NotificationType,
	channel NotificationChannel,
	data TemplateData,
) NotificationMessage {
	switch notifyType {
	case NotifyTypeCheckinInstant:
		return s.renderInstant(channel, data)
	case NotifyTypeCheckinDay30:
		return s.renderDay30(channel, data)
	case NotifyTypeCheckinDay7:
		return s.renderDay7(channel, data)
	case NotifyTypeTicketUploaded:
		return s.renderTicketUploaded(channel, data)
	default:
		return s.renderDefault(channel, data)
	}
}

func (s *NotificationTemplateService) renderInstant(ch NotificationChannel, data TemplateData) NotificationMessage {
	title := "舱房分配通知"
	content := fmt.Sprintf(
		"尊敬的%s，您的%s航次%s舱房号已分配：%s。请查看值船指南并下载船票。",
		data.UserName, data.ShipName, data.SailingNumber, data.RoomNumber,
	)
	link := data.CheckinGuideURL

	if ch == ChannelSMS {
		// SMS has character limits
		content = fmt.Sprintf(
			"【邮轮旅行】%s您好，%s航次%s舱房%s已分配，请登录查看值船指南。",
			data.UserName, data.ShipName, data.SailingNumber, data.RoomNumber,
		)
		if link != "" {
			content += " " + link
		}
	}

	return NotificationMessage{Title: title, Content: content, Link: link, Channel: ch}
}

func (s *NotificationTemplateService) renderDay30(ch NotificationChannel, data TemplateData) NotificationMessage {
	title := "出发前提醒"
	content := fmt.Sprintf(
		"尊敬的%s，您的%s航次将于%s出发，距出发还有30天。请及时完成值船手续并下载船票。",
		data.UserName, data.ShipName, data.DepartureDate,
	)
	link := data.CheckinGuideURL

	if ch == ChannelSMS {
		content = fmt.Sprintf(
			"【邮轮旅行】%s您好，%s航次%s出发，请及时完成值船。",
			data.UserName, data.ShipName, data.DepartureDate,
		)
		if link != "" {
			content += " " + link
		}
	}

	return NotificationMessage{Title: title, Content: content, Link: link, Channel: ch}
}

func (s *NotificationTemplateService) renderDay7(ch NotificationChannel, data TemplateData) NotificationMessage {
	title := "最后值船提醒"
	content := fmt.Sprintf(
		"尊敬的%s，您的%s航次将于%s出发，距出发仅剩7天！请尽快完成值船手续并下载船票。",
		data.UserName, data.ShipName, data.DepartureDate,
	)
	link := data.CheckinGuideURL

	if ch == ChannelSMS {
		content = fmt.Sprintf(
			"【邮轮旅行】%s您好，%s航次%s出发，仅剩7天！请尽快完成值船。",
			data.UserName, data.ShipName, data.DepartureDate,
		)
		if link != "" {
			content += " " + link
		}
	}

	return NotificationMessage{Title: title, Content: content, Link: link, Channel: ch}
}

func (s *NotificationTemplateService) renderTicketUploaded(ch NotificationChannel, data TemplateData) NotificationMessage {
	title := "船票已上传"
	content := fmt.Sprintf(
		"尊敬的%s，您的%s航次船票已上传，请登录下载。",
		data.UserName, data.ShipName,
	)
	link := data.TicketDownloadURL

	if ch == ChannelSMS {
		content = fmt.Sprintf(
			"【邮轮旅行】%s您好，%s航次船票已上传，请登录下载。",
			data.UserName, data.ShipName,
		)
		if link != "" {
			content += " " + link
		}
	}

	return NotificationMessage{Title: title, Content: content, Link: link, Channel: ch}
}

func (s *NotificationTemplateService) renderDefault(ch NotificationChannel, data TemplateData) NotificationMessage {
	content := fmt.Sprintf("尊敬的%s，您有一条新的邮轮通知。", data.UserName)
	return NotificationMessage{Content: content, Channel: ch}
}

// BuildTemplateData constructs TemplateData from available context.
func BuildTemplateData(
	userName, shipName, sailingNumber, departureDate, roomNumber string,
	checkinGuideURL, ticketDownloadURL string,
) TemplateData {
	return TemplateData{
		UserName:          userName,
		ShipName:          shipName,
		SailingNumber:     sailingNumber,
		DepartureDate:     departureDate,
		RoomNumber:        roomNumber,
		CheckinGuideURL:   checkinGuideURL,
		TicketDownloadURL: ticketDownloadURL,
	}
}

// SanitizeForSMS ensures SMS content doesn't contain line breaks or special chars.
func SanitizeForSMS(content string) string {
	content = strings.ReplaceAll(content, "\n", " ")
	content = strings.ReplaceAll(content, "\r", "")
	return strings.TrimSpace(content)
}
