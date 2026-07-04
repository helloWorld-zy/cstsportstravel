package task

import (
    "context"
    "encoding/json"
    "fmt"

    "go.uber.org/zap"
    "gorm.io/gorm"

    "github.com/travel-booking/server/internal/cruise/model"
)

// SearchIndexSyncTask handles syncing cruise product data to Meilisearch.
// Triggered by Asynq delayed tasks when cruise data changes.
// Target sync latency: <5 seconds.
type SearchIndexSyncTask struct {
    db             *gorm.DB
    meilisearchURL string
    apiKey         string
    logger         *zap.Logger
}

// NewSearchIndexSyncTask creates a new SearchIndexSyncTask.
func NewSearchIndexSyncTask(db *gorm.DB, meilisearchURL, apiKey string, logger *zap.Logger) *SearchIndexSyncTask {
    return &SearchIndexSyncTask{
        db:             db,
        meilisearchURL: meilisearchURL,
        apiKey:         apiKey,
        logger:         logger,
    }
}

// SearchIndexDocument represents a cruise product document for Meilisearch.
type SearchIndexDocument struct {
    ID              int64   `json:"id"`
    TenantID        int64   `json:"tenant_id"`
    SailingID       int64   `json:"sailing_id"`
    SailingNumber   string  `json:"sailing_number"`
    RouteName       string  `json:"route_name"`
    ShipNameCN      string  `json:"ship_name_cn"`
    ShipNameEN      string  `json:"ship_name_en"`
    CruiseLineName  string  `json:"cruise_line_name"`
    DeparturePort   string  `json:"departure_port"`
    DepartureDate   string  `json:"departure_date"`
    DurationDays    int     `json:"duration_days"`
    MinPriceCents   int64   `json:"min_price_cents"`
    RouteArea       string  `json:"route_area"`
    Status          string  `json:"status"`
}

// SyncType constants for different sync operations.
const (
    SyncTypeSailing = "sailing"
    SyncTypeShip    = "ship"
    SyncTypePrice   = "price"
)

// SyncPayload is the Asynq task payload.
type SyncPayload struct {
    Type     string `json:"type"`      // sailing, ship, price
    TenantID int64  `json:"tenant_id"`
    EntityID int64  `json:"entity_id"` // sailing_id or ship_id
}

// HandleSync processes a search index sync task.
func (t *SearchIndexSyncTask) HandleSync(ctx context.Context, payload SyncPayload) error {
    t.logger.Info("syncing search index",
        zap.String("type", payload.Type),
        zap.Int64("tenant_id", payload.TenantID),
        zap.Int64("entity_id", payload.EntityID),
    )

    switch payload.Type {
    case SyncTypeSailing, SyncTypePrice:
        return t.syncSailing(ctx, payload.TenantID, payload.EntityID)
    case SyncTypeShip:
        return t.syncShip(ctx, payload.TenantID, payload.EntityID)
    default:
        return fmt.Errorf("unknown sync type: %s", payload.Type)
    }
}

// syncSailing syncs a single sailing document to Meilisearch.
func (t *SearchIndexSyncTask) syncSailing(ctx context.Context, tenantID, sailingID int64) error {
    var sailing model.Sailing
    if err := t.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, sailingID).First(&sailing).Error; err != nil {
        return fmt.Errorf("load sailing: %w", err)
    }

    var ship model.CruiseShip
    if err := t.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, sailing.CruiseShipID).First(&ship).Error; err != nil {
        return fmt.Errorf("load ship: %w", err)
    }

    var cruiseLineName string
    if ship.CruiseLineID > 0 {
        t.db.WithContext(ctx).Table("cruise_line").
            Where("tenant_id = ? AND id = ?", tenantID, ship.CruiseLineID).
            Select("name_cn").Scan(&cruiseLineName)
    }

    doc := SearchIndexDocument{
        ID:             sailing.ID,
        TenantID:       tenantID,
        SailingID:      sailing.ID,
        SailingNumber:  sailing.SailingNumber,
        RouteName:      sailing.RouteName,
        ShipNameCN:     ship.NameCN,
        ShipNameEN:     ship.NameEN,
        CruiseLineName: cruiseLineName,
        DeparturePort:  sailing.DeparturePort,
        DepartureDate:  sailing.DepartureDate.Format("2006-01-02"),
        DurationDays:   sailing.DurationDays,
        MinPriceCents:  sailing.MinPriceCents,
        RouteArea:      extractRouteArea(sailing.RouteName),
        Status:         sailing.Status,
    }

    docJSON, _ := json.Marshal(doc)
    t.logger.Info("search index document ready",
        zap.Int64("sailing_id", sailingID),
        zap.String("document", string(docJSON)),
    )

    // TODO: Send to Meilisearch via HTTP
    // POST {meilisearchURL}/indexes/cruise/documents
    // with API key header and JSON body

    return nil
}

// syncShip syncs ship data (when profile changes).
func (t *SearchIndexSyncTask) syncShip(ctx context.Context, tenantID, shipID int64) error {
    // When a ship profile changes, re-sync all its sailings
    var sailings []model.Sailing
    if err := t.db.WithContext(ctx).Where("tenant_id = ? AND cruise_ship_id = ?", tenantID, shipID).Find(&sailings).Error; err != nil {
        return fmt.Errorf("load sailings for ship: %w", err)
    }

    for _, s := range sailings {
        if err := t.syncSailing(ctx, tenantID, s.ID); err != nil {
            t.logger.Error("failed to sync sailing",
                zap.Int64("sailing_id", s.ID),
                zap.Error(err),
            )
        }
    }
    return nil
}

// extractRouteArea extracts the route area from a route name.
func extractRouteArea(routeName string) string {
    areas := []string{"东南亚", "东北亚", "地中海", "加勒比海", "北欧", "阿拉斯加", "中东", "澳新", "南极"}
    for _, area := range areas {
        if contains(routeName, area) {
            return area
        }
    }
    return ""
}

func contains(s, substr string) bool {
    return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s, substr))
}

func containsSubstring(s, substr string) bool {
    for i := 0; i <= len(s)-len(substr); i++ {
        if s[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}
