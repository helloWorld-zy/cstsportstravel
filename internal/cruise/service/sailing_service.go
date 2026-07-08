package service

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"

	"github.com/travel-booking/server/internal/cruise/model"
	"github.com/travel-booking/server/internal/cruise/repository"
	ordermodel "github.com/travel-booking/server/internal/order/model"
)

// OrderQuerier lists orders associated with a product (e.g., sailing).
type OrderQuerier interface {
	FindByProductID(ctx context.Context, tenantID, productID int64) ([]ordermodel.MainOrder, error)
}

// RefundSubmitter submits a refund request for a cruise order.
type RefundSubmitter interface {
	SubmitRefund(tenantID int64, req SubmitRefundRequest) (*CruiseRefundRequest, error)
}

// SailingService provides business logic for sailing management.
type SailingService struct {
	sailingRepo    *repository.SailingRepository
	portRepo       *repository.PortOfCallRepository
	cabinPriceRepo *repository.CabinPriceRepository
	invRepo        *repository.CabinInventoryRepository
	shipRepo       *repository.CruiseShipRepository
	orderRepo      OrderQuerier
	refundSvc      RefundSubmitter
	notifyFunc     func(tenantID, userID, orderID int64, sailing *model.Sailing)
	logger         *zap.Logger
}

// NewSailingService creates a new SailingService.
func NewSailingService(
	sailingRepo *repository.SailingRepository,
	portRepo *repository.PortOfCallRepository,
	cabinPriceRepo *repository.CabinPriceRepository,
	invRepo *repository.CabinInventoryRepository,
	shipRepo *repository.CruiseShipRepository,
	orderRepo OrderQuerier,
	refundSvc RefundSubmitter,
	notifyFunc func(tenantID, userID, orderID int64, sailing *model.Sailing),
	logger *zap.Logger,
) *SailingService {
	return &SailingService{
		sailingRepo:    sailingRepo,
		portRepo:       portRepo,
		cabinPriceRepo: cabinPriceRepo,
		invRepo:        invRepo,
		shipRepo:       shipRepo,
		orderRepo:      orderRepo,
		refundSvc:      refundSvc,
		notifyFunc:     notifyFunc,
		logger:         logger,
	}
}

// CreateSailingRequest holds the request body for creating a sailing.
type CreateSailingRequest struct {
	CruiseShipID  int64                     `json:"cruise_ship_id" binding:"required"`
	SailingNumber string                    `json:"sailing_number" binding:"required,max=20"`
	RouteName     string                    `json:"route_name" binding:"required,max=200"`
	DepartureDate string                    `json:"departure_date" binding:"required"` // YYYY-MM-DD
	ReturnDate    string                    `json:"return_date" binding:"required"`    // YYYY-MM-DD
	DeparturePort string                    `json:"departure_port" binding:"required,max=100"`
	ArrivalPort   string                    `json:"arrival_port" binding:"required,max=100"`
	RouteMapURL   *string                   `json:"route_map_url" binding:"omitempty,max=500"`
	PortsOfCall   []CreatePortOfCallRequest `json:"ports_of_call"`
}

// CreatePortOfCallRequest holds the request body for a port of call.
type CreatePortOfCallRequest struct {
	PortOrder     int      `json:"port_order" binding:"required,min=1"`
	PortName      string   `json:"port_name" binding:"required,max=100"`
	PortCode      *string  `json:"port_code" binding:"omitempty,max=10"`
	Country       string   `json:"country" binding:"required,max=50"`
	ArrivalTime   string   `json:"arrival_time" binding:"required"`   // RFC3339
	DepartureTime string   `json:"departure_time" binding:"required"` // RFC3339
	StayHours     *float64 `json:"stay_hours"`
	StopType      string   `json:"stop_type" binding:"required,oneof=sea_day port_day half_day"`
	Timezone      *string  `json:"timezone" binding:"omitempty,max=50"`
}

// UpdateSailingRequest holds the request body for updating a sailing.
type UpdateSailingRequest struct {
	RouteName     *string `json:"route_name" binding:"omitempty,max=200"`
	DeparturePort *string `json:"departure_port" binding:"omitempty,max=100"`
	ArrivalPort   *string `json:"arrival_port" binding:"omitempty,max=100"`
	RouteMapURL   *string `json:"route_map_url" binding:"omitempty,max=500"`
	SalesStatus   *string `json:"sales_status" binding:"omitempty,oneof=open closed waitlist"`
}

// FromTemplateRequest holds the request for generating sailings from a template.
type FromTemplateRequest struct {
	TemplateSailingID int64  `json:"template_sailing_id" binding:"required"`
	StartDate         string `json:"start_date" binding:"required"` // YYYY-MM-DD
	Count             int    `json:"count" binding:"required,min=1,max=52"`
	IntervalDays      int    `json:"interval_days" binding:"required,min=1"`
}

// Create creates a new sailing with optional ports of call.
func (s *SailingService) Create(tenantID int64, req CreateSailingRequest) (*model.Sailing, error) {
	// Validate ship exists and is bookable
	ship, err := s.shipRepo.FindByID(tenantID, req.CruiseShipID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("cruise ship %d not found", req.CruiseShipID)
		}
		return nil, err
	}
	if !ship.IsBookable() {
		return nil, fmt.Errorf("cruise ship %d is not bookable (status=%s)", req.CruiseShipID, ship.Status)
	}

	// Parse dates
	depDate, err := time.Parse("2006-01-02", req.DepartureDate)
	if err != nil {
		return nil, fmt.Errorf("invalid departure_date: %w", err)
	}
	retDate, err := time.Parse("2006-01-02", req.ReturnDate)
	if err != nil {
		return nil, fmt.Errorf("invalid return_date: %w", err)
	}
	if retDate.Before(depDate) {
		return nil, fmt.Errorf("return_date must be after departure_date")
	}

	// Check unique sailing number
	existing, _ := s.sailingRepo.FindBySailingNumber(tenantID, req.SailingNumber)
	if existing != nil {
		return nil, fmt.Errorf("sailing number %s already exists", req.SailingNumber)
	}

	duration := int(retDate.Sub(depDate).Hours() / 24)

	sailing := &model.Sailing{
		TenantID:      tenantID,
		CruiseShipID:  req.CruiseShipID,
		SailingNumber: req.SailingNumber,
		RouteName:     req.RouteName,
		DepartureDate: depDate,
		ReturnDate:    retDate,
		DurationDays:  duration,
		DeparturePort: req.DeparturePort,
		ArrivalPort:   req.ArrivalPort,
		RouteMapURL:   req.RouteMapURL,
		MinPriceCents: 0,
		Status:        model.SailingStatusPlanned,
		SalesStatus:   model.SalesStatusOpen,
	}

	if err := s.sailingRepo.Create(sailing); err != nil {
		s.logger.Error("failed to create sailing", zap.Error(err))
		return nil, err
	}

	// Create ports of call if provided
	if len(req.PortsOfCall) > 0 {
		ports := make([]model.PortOfCall, len(req.PortsOfCall))
		for i, p := range req.PortsOfCall {
			arrTime, err := time.Parse(time.RFC3339, p.ArrivalTime)
			if err != nil {
				return nil, fmt.Errorf("port %d: invalid arrival_time: %w", p.PortOrder, err)
			}
			depTime, err := time.Parse(time.RFC3339, p.DepartureTime)
			if err != nil {
				return nil, fmt.Errorf("port %d: invalid departure_time: %w", p.PortOrder, err)
			}

			ports[i] = model.PortOfCall{
				TenantID:      tenantID,
				SailingID:     sailing.ID,
				PortOrder:     p.PortOrder,
				PortName:      p.PortName,
				PortCode:      p.PortCode,
				Country:       p.Country,
				ArrivalTime:   arrTime,
				DepartureTime: depTime,
				StayHours:     p.StayHours,
				StopType:      p.StopType,
				Timezone:      p.Timezone,
			}
		}
		if err := s.portRepo.ReplaceAll(tenantID, sailing.ID, ports); err != nil {
			s.logger.Error("failed to create ports of call", zap.Error(err))
			return nil, err
		}
	}

	return sailing, nil
}

// Get returns a sailing by ID with full details.
func (s *SailingService) Get(tenantID, id int64) (*model.Sailing, error) {
	return s.sailingRepo.FindByIDWithDetails(tenantID, id)
}

// List returns a paginated list of sailings.
func (s *SailingService) List(tenantID int64, filter repository.SailingFilter) ([]model.Sailing, int64, error) {
	return s.sailingRepo.List(tenantID, filter)
}

// Update updates a sailing.
func (s *SailingService) Update(tenantID, id int64, req UpdateSailingRequest) (*model.Sailing, error) {
	sailing, err := s.sailingRepo.FindByID(tenantID, id)
	if err != nil {
		return nil, err
	}

	if req.RouteName != nil {
		sailing.RouteName = *req.RouteName
	}
	if req.DeparturePort != nil {
		sailing.DeparturePort = *req.DeparturePort
	}
	if req.ArrivalPort != nil {
		sailing.ArrivalPort = *req.ArrivalPort
	}
	if req.RouteMapURL != nil {
		sailing.RouteMapURL = req.RouteMapURL
	}
	if req.SalesStatus != nil {
		sailing.SalesStatus = *req.SalesStatus
	}

	if err := s.sailingRepo.Update(sailing); err != nil {
		s.logger.Error("failed to update sailing", zap.Error(err))
		return nil, err
	}

	return sailing, nil
}

// TransitionStatus transitions a sailing to a new status with validation.
func (s *SailingService) TransitionStatus(tenantID, id int64, newStatus string) error {
	sailing, err := s.sailingRepo.FindByID(tenantID, id)
	if err != nil {
		return err
	}

	if !sailing.CanTransitionTo(newStatus) {
		return fmt.Errorf("cannot transition from %s to %s", sailing.Status, newStatus)
	}

	// If cancelling, release all reserved inventory and process passenger refunds/notifications
	if newStatus == model.SailingStatusCancelled {
		if err := s.invRepo.ReleaseAllBySailing(tenantID, id); err != nil {
			s.logger.Error("failed to release inventory on cancellation", zap.Error(err))
			return fmt.Errorf("release inventory: %w", err)
		}

		if err := s.processCancellationImpact(tenantID, id, sailing); err != nil {
			// Cancellation impact is best-effort: log the error but do not fail the sailing transition.
			s.logger.Error("failed to process cancellation impact", zap.Error(err), zap.Int64("sailing_id", id))
		}
	}

	return s.sailingRepo.UpdateStatus(tenantID, id, newStatus)
}

// processCancellationImpact refunds paid orders and notifies affected users when a sailing is cancelled.
func (s *SailingService) processCancellationImpact(tenantID, sailingID int64, sailing *model.Sailing) error {
	if s.orderRepo == nil || s.refundSvc == nil {
		s.logger.Warn("order repository or refund service not configured, skipping cancellation impact",
			zap.Int64("sailing_id", sailingID))
		return nil
	}

	orders, err := s.orderRepo.FindByProductID(context.Background(), tenantID, sailingID)
	if err != nil {
		return fmt.Errorf("find orders for sailing: %w", err)
	}

	for _, order := range orders {
		// Only process paid orders for refund.
		if order.OrderStatus != ordermodel.OrderStatusPaidFull &&
			order.OrderStatus != ordermodel.OrderStatusPendingTravel &&
			order.OrderStatus != ordermodel.OrderStatusInTravel {
			continue
		}

		if _, err := s.refundSvc.SubmitRefund(tenantID, SubmitRefundRequest{
			OrderID:        order.ID,
			SailingID:      sailingID,
			OriginalAmount: order.PayableAmount,
			Reason:         "航次取消，系统自动发起退款",
		}); err != nil {
			s.logger.Error("failed to submit refund for cancelled order",
				zap.Int64("order_id", order.ID),
				zap.Int64("sailing_id", sailingID),
				zap.Error(err))
			continue
		}

		if s.notifyFunc != nil {
			s.notifyFunc(tenantID, order.UserID, order.ID, sailing)
		}
	}

	return nil
}

// ReplacePortsOfCall replaces all ports of call for a sailing.
func (s *SailingService) ReplacePortsOfCall(tenantID, sailingID int64, ports []CreatePortOfCallRequest) error {
	// Verify sailing exists
	_, err := s.sailingRepo.FindByID(tenantID, sailingID)
	if err != nil {
		return err
	}

	pocModels := make([]model.PortOfCall, len(ports))
	for i, p := range ports {
		arrTime, err := time.Parse(time.RFC3339, p.ArrivalTime)
		if err != nil {
			return fmt.Errorf("port %d: invalid arrival_time: %w", p.PortOrder, err)
		}
		depTime, err := time.Parse(time.RFC3339, p.DepartureTime)
		if err != nil {
			return fmt.Errorf("port %d: invalid departure_time: %w", p.PortOrder, err)
		}

		pocModels[i] = model.PortOfCall{
			TenantID:      tenantID,
			SailingID:     sailingID,
			PortOrder:     p.PortOrder,
			PortName:      p.PortName,
			PortCode:      p.PortCode,
			Country:       p.Country,
			ArrivalTime:   arrTime,
			DepartureTime: depTime,
			StayHours:     p.StayHours,
			StopType:      p.StopType,
			Timezone:      p.Timezone,
		}
	}

	return s.portRepo.ReplaceAll(tenantID, sailingID, pocModels)
}

// GetPortsOfCall returns all ports of call for a sailing.
func (s *SailingService) GetPortsOfCall(tenantID, sailingID int64) ([]model.PortOfCall, error) {
	return s.portRepo.ListBySailing(tenantID, sailingID)
}

// FromTemplate generates multiple sailings from a template sailing.
func (s *SailingService) FromTemplate(tenantID int64, req FromTemplateRequest) ([]model.Sailing, error) {
	// Get template sailing with ports
	template, err := s.sailingRepo.FindByIDWithDetails(tenantID, req.TemplateSailingID)
	if err != nil {
		return nil, fmt.Errorf("template sailing not found: %w", err)
	}

	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		return nil, fmt.Errorf("invalid start_date: %w", err)
	}

	// Calculate date offset from template
	templateStart := template.DepartureDate
	duration := template.DurationDays

	var created []model.Sailing
	for i := 0; i < req.Count; i++ {
		newDepDate := startDate.AddDate(0, 0, i*req.IntervalDays)
		newRetDate := newDepDate.AddDate(0, 0, duration)

		// Generate unique sailing number
		newNumber := fmt.Sprintf("%s-%02d", template.SailingNumber, i+1)

		sailing := &model.Sailing{
			TenantID:      tenantID,
			CruiseShipID:  template.CruiseShipID,
			SailingNumber: newNumber,
			RouteName:     template.RouteName,
			DepartureDate: newDepDate,
			ReturnDate:    newRetDate,
			DurationDays:  duration,
			DeparturePort: template.DeparturePort,
			ArrivalPort:   template.ArrivalPort,
			RouteMapURL:   template.RouteMapURL,
			MinPriceCents: 0,
			Status:        model.SailingStatusPlanned,
			SalesStatus:   model.SalesStatusOpen,
		}

		if err := s.sailingRepo.Create(sailing); err != nil {
			s.logger.Error("failed to create sailing from template", zap.Error(err), zap.Int("index", i))
			return created, fmt.Errorf("create sailing %d: %w", i+1, err)
		}

		// Copy ports of call with adjusted dates
		if len(template.PortsOfCall) > 0 {
			dateOffset := newDepDate.Sub(templateStart)
			ports := make([]model.PortOfCall, len(template.PortsOfCall))
			for j, tp := range template.PortsOfCall {
				ports[j] = model.PortOfCall{
					TenantID:      tenantID,
					SailingID:     sailing.ID,
					PortOrder:     tp.PortOrder,
					PortName:      tp.PortName,
					PortCode:      tp.PortCode,
					Country:       tp.Country,
					ArrivalTime:   tp.ArrivalTime.Add(dateOffset),
					DepartureTime: tp.DepartureTime.Add(dateOffset),
					StayHours:     tp.StayHours,
					StopType:      tp.StopType,
					Timezone:      tp.Timezone,
				}
			}
			if err := s.portRepo.ReplaceAll(tenantID, sailing.ID, ports); err != nil {
				s.logger.Error("failed to copy ports from template", zap.Error(err), zap.Int64("sailing_id", sailing.ID))
			}
		}

		created = append(created, *sailing)
	}

	return created, nil
}
