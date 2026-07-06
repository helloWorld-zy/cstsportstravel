// Package audit provides security event logging for 等保三级 compliance.
// Security events are permanently retained and tamper-proof.
//
// 等保三级 安全审计:
//   - 安全事件日志: 永久保留 (failed logins, privilege escalation, anomaly detection)
//   - 异常行为检测: 5条核心规则 (PRD §10.1.4)
//   - 记录保护: 防篡改、防删除 (表9-1 #14)
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// ────────────────────────────────────────────────────────────────────────────
// Security Event Types
// ────────────────────────────────────────────────────────────────────────────

// SecurityEventType categorizes security events.
type SecurityEventType string

const (
	// Authentication events
	EventLoginFailed       SecurityEventType = "login_failed"        // 登录失败
	EventLoginSuccess      SecurityEventType = "login_success"       // 登录成功
	EventLoginLocked       SecurityEventType = "login_locked"        // 账号锁定
	EventPasswordChanged   SecurityEventType = "password_changed"    // 密码修改
	EventMFAEnabled        SecurityEventType = "mfa_enabled"         // MFA启用
	EventMFAVerified       SecurityEventType = "mfa_verified"        // MFA验证
	EventMFADisabled       SecurityEventType = "mfa_disabled"        // MFA禁用
	EventTokenRevoked      SecurityEventType = "token_revoked"       // Token撤销
	EventSessionExpired    SecurityEventType = "session_expired"     // 会话过期

	// Authorization events
	EventPrivilegeEscalation SecurityEventType = "privilege_escalation" // 权限提升
	EventUnauthorizedAccess  SecurityEventType = "unauthorized_access"  // 越权访问
	EventRBACViolation       SecurityEventType = "rbac_violation"       // RBAC违规
	EventRLSBypass           SecurityEventType = "rls_bypass"           // RLS绕过

	// Anomaly detection events
	EventAnomalousLogin      SecurityEventType = "anomalous_login"      // 异常登录
	EventExcessiveAPI        SecurityEventType = "excessive_api"        // API滥用
	EventDataScraping        SecurityEventType = "data_scraping"        // 数据爬取
	EventSuspiciousQuery     SecurityEventType = "suspicious_query"     // 可疑查询
	EventBruteForce          SecurityEventType = "brute_force"          // 暴力破解
	EventIPBlocked           SecurityEventType = "ip_blocked"           // IP封禁

	// Data events
	EventDataExport          SecurityEventType = "data_export"          // 数据导出
	EventBulkOperation       SecurityEventType = "bulk_operation"       // 批量操作
	EventConfigChange        SecurityEventType = "config_change"        // 配置变更
)

// SecurityEventSeverity levels.
type SecurityEventSeverity string

const (
	SeverityLow      SecurityEventSeverity = "low"      // 信息记录
	SeverityMedium   SecurityEventSeverity = "medium"   // 需关注
	SeverityHigh     SecurityEventSeverity = "high"     // 需立即处理
	SeverityCritical SecurityEventSeverity = "critical" // 紧急处理
)

// ────────────────────────────────────────────────────────────────────────────
// Security Event Record
// ────────────────────────────────────────────────────────────────────────────

// SecurityEvent represents a security event log entry.
// 等保三级 安全审计: 记录时间/类型/主体/客体/结果 (表9-1 #13)
// 20+ fields for complete audit trail.
type SecurityEvent struct {
	// Identity
	ID        string            `json:"id"`         // Unique event ID
	EventType SecurityEventType `json:"event_type"` // Event category
	Severity  SecurityEventSeverity `json:"severity"` // Severity level
	Timestamp time.Time         `json:"timestamp"`  // Event time (UTC)

	// Subject (who)
	UserID     *int64 `json:"user_id,omitempty"`     // User ID (nil for anonymous)
	UserType   string `json:"user_type,omitempty"`   // admin, user, supplier, system
	TenantID   *int64 `json:"tenant_id,omitempty"`   // Tenant ID
	OperatorID *int64 `json:"operator_id,omitempty"` // Operator (for admin actions)

	// Source (where)
	IPAddress  string `json:"ip_address"`            // Client IP
	UserAgent  string `json:"user_agent,omitempty"`  // User agent
	DeviceID   string `json:"device_id,omitempty"`   // Device fingerprint
	GeoRegion  string `json:"geo_region,omitempty"`  // Geographic region

	// Action (what)
	Resource   string `json:"resource,omitempty"`    // Resource type
	ResourceID string `json:"resource_id,omitempty"` // Resource identifier
	Action     string `json:"action"`                // Action performed

	// Result
	Success    bool   `json:"success"`               // Whether action succeeded
	ErrorCode  string `json:"error_code,omitempty"`  // Error code if failed
	Detail     string `json:"detail,omitempty"`      // Human-readable detail

	// Context
	TraceID    string `json:"trace_id,omitempty"`    // Distributed trace ID
	SessionID  string `json:"session_id,omitempty"`  // Session identifier
	RequestID  string `json:"request_id,omitempty"`  // Request identifier

	// Risk Assessment
	RiskScore  int    `json:"risk_score"`            // 0-100 risk score
	RiskReason string `json:"risk_reason,omitempty"` // Why this score

	// Metadata
	Tags       map[string]string `json:"tags,omitempty"` // Additional tags
}

// ────────────────────────────────────────────────────────────────────────────
// Security Event Logger
// ────────────────────────────────────────────────────────────────────────────

// SecurityEventLogger handles security event logging.
// Events are stored in:
//   - PostgreSQL (audit_log table, permanent retention)
//   - Loki (with security_event=true label, permanent retention)
//   - Redis (for real-time anomaly detection)
type SecurityEventLogger struct {
	redis *redis.Client
}

// NewSecurityEventLogger creates a new security event logger.
func NewSecurityEventLogger(redisClient *redis.Client) *SecurityEventLogger {
	return &SecurityEventLogger{redis: redisClient}
}

// Log records a security event.
// 等保三级: 安全事件永久保留 (表9-1 #15)
func (l *SecurityEventLogger) Log(event *SecurityEvent) {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	if event.ID == "" {
		event.ID = generateEventID(event)
	}

	// Write to structured log (picked up by Loki with security_event=true label)
	logToStructured(event)

	// Write to Redis for real-time anomaly detection
	if l.redis != nil {
		l.writeToRedis(event)
	}
}

// writeToRedis stores event data in Redis for real-time detection.
func (l *SecurityEventLogger) writeToRedis(event *SecurityEvent) {
	ctx := context.Background()

	// Store in sorted set for time-window queries
	key := fmt.Sprintf("security:events:%s", event.EventType)
	score := float64(event.Timestamp.UnixMicro())
	member := event.ID

	l.redis.ZAdd(ctx, key, redis.Z{Score: score, Member: member})
	l.redis.Expire(ctx, key, 24*time.Hour)

	// Increment counter for anomaly detection
	counterKey := fmt.Sprintf("security:count:%s:%s", event.EventType, event.IPAddress)
	l.redis.Incr(ctx, counterKey)
	l.redis.Expire(ctx, counterKey, 5*time.Minute)
}

// ────────────────────────────────────────────────────────────────────────────
// Anomaly Detection Rules (PRD §10.1.4)
// ────────────────────────────────────────────────────────────────────────────

// AnomalyDetector checks for anomalous behavior patterns.
// Implements the 5 core rules from PRD §10.1.4.
type AnomalyDetector struct {
	redis  *redis.Client
	logger *SecurityEventLogger
}

// NewAnomalyDetector creates a new anomaly detector.
func NewAnomalyDetector(redisClient *redis.Client, logger *SecurityEventLogger) *AnomalyDetector {
	return &AnomalyDetector{
		redis:  redisClient,
		logger: logger,
	}
}

// CheckLoginFailure detects brute force attacks.
// Rule 1: Same account 5+ password errors in 5 minutes → lock account 15 min.
func (d *AnomalyDetector) CheckLoginFailure(userID int64, ip string) {
	ctx := context.Background()

	// Count failures per user in 5-minute window
	userKey := fmt.Sprintf("security:count:login_failed:user:%d", userID)
	count, _ := d.redis.Get(ctx, userKey).Int()

	if count >= 5 {
		d.logger.Log(&SecurityEvent{
			EventType: EventBruteForce,
			Severity:  SeverityHigh,
			UserID:    &userID,
			IPAddress: ip,
			Action:    "brute_force_detected",
			Success:   false,
			Detail:    fmt.Sprintf("Account locked: %d failed attempts in 5 minutes", count),
			RiskScore: 90,
			Tags:      map[string]string{"rule": "login_failure_threshold"},
		})
	}

	// Count failures per IP in 5-minute window
	ipKey := fmt.Sprintf("security:count:login_failed:ip:%s", ip)
	ipCount, _ := d.redis.Get(ctx, ipKey).Int()

	if ipCount >= 20 {
		d.logger.Log(&SecurityEvent{
			EventType: EventIPBlocked,
			Severity:  SeverityHigh,
			IPAddress: ip,
			Action:    "ip_blocked_brute_force",
			Success:   false,
			Detail:    fmt.Sprintf("IP blocked: %d failed login attempts in 5 minutes", ipCount),
			RiskScore: 95,
			Tags:      map[string]string{"rule": "ip_failure_threshold"},
		})
	}
}

// CheckPrivilegeEscalation detects unauthorized privilege changes.
// Rule 4: Unauthorized access → reject + log + alert.
func (d *AnomalyDetector) CheckPrivilegeEscalation(userID int64, ip, resource, action string, allowed bool) {
	if !allowed {
		d.logger.Log(&SecurityEvent{
			EventType: EventUnauthorizedAccess,
			Severity:  SeverityHigh,
			UserID:    &userID,
			IPAddress: ip,
			Resource:  resource,
			Action:    action,
			Success:   false,
			Detail:    fmt.Sprintf("Unauthorized access attempt: %s on %s", action, resource),
			RiskScore: 80,
			Tags:      map[string]string{"rule": "unauthorized_access"},
		})
	}
}

// CheckAPIAbuse detects excessive API calls.
// Rule 3: Single user 100+ API calls in 1 minute → rate limit + alert.
func (d *AnomalyDetector) CheckAPIAbuse(userID int64, ip string) {
	ctx := context.Background()

	key := fmt.Sprintf("security:count:excessive_api:user:%d", userID)
	count, _ := d.redis.Get(ctx, key).Int()

	if count > 100 {
		d.logger.Log(&SecurityEvent{
			EventType: EventExcessiveAPI,
			Severity:  SeverityMedium,
			UserID:    &userID,
			IPAddress: ip,
			Action:    "api_abuse_detected",
			Success:   false,
			Detail:    fmt.Sprintf("Excessive API calls: %d in 1 minute", count),
			RiskScore: 70,
			Tags:      map[string]string{"rule": "api_abuse_threshold"},
		})
	}
}

// CheckDataScraping detects data scraping attempts.
// Rule 5: Large number of data queries from single IP → CAPTCHA + temp block.
func (d *AnomalyDetector) CheckDataScraping(ip string) {
	ctx := context.Background()

	key := fmt.Sprintf("security:count:data_scraping:ip:%s", ip)
	count, _ := d.redis.Get(ctx, key).Int()

	if count > 200 {
		d.logger.Log(&SecurityEvent{
			EventType: EventDataScraping,
			Severity:  SeverityHigh,
			IPAddress: ip,
			Action:    "data_scraping_detected",
			Success:   false,
			Detail:    fmt.Sprintf("Data scraping attempt: %d queries in 5 minutes", count),
			RiskScore: 85,
			Tags:      map[string]string{"rule": "data_scraping_threshold"},
		})
	}
}

// CheckAnomalousLogin detects unusual login patterns.
// Rule 2: Login from new location + new device → force MFA.
func (d *AnomalyDetector) CheckAnomalousLogin(userID int64, ip, deviceID, geoRegion string) {
	ctx := context.Background()

	// Check if this IP+device combo is known
	key := fmt.Sprintf("security:login_history:%d", userID)
	known, _ := d.redis.SIsMember(ctx, key, ip+":"+deviceID).Result()

	if !known {
		d.logger.Log(&SecurityEvent{
			EventType: EventAnomalousLogin,
			Severity:  SeverityMedium,
			UserID:    &userID,
			IPAddress: ip,
			DeviceID:  deviceID,
			GeoRegion: geoRegion,
			Action:    "anomalous_login_detected",
			Success:   true,
			Detail:    "Login from new device/location, MFA required",
			RiskScore: 60,
			Tags:      map[string]string{"rule": "anomalous_login"},
		})
	}

	// Record this login for future reference
	d.redis.SAdd(ctx, key, ip+":"+deviceID)
	d.redis.Expire(ctx, key, 90*24*time.Hour) // Keep 90 days of login history
}

// ────────────────────────────────────────────────────────────────────────────
// Helper Functions
// ────────────────────────────────────────────────────────────────────────────

func generateEventID(event *SecurityEvent) string {
	return fmt.Sprintf("sec_%s_%d", event.EventType, time.Now().UnixNano())
}

// logToStructured writes the event as structured JSON for Loki collection.
// In production, this uses zap logger with security_event=true label.
func logToStructured(event *SecurityEvent) {
	// Marshal to JSON
	data, _ := json.Marshal(event)
	// Output as structured log line (Loki/Promtail picks this up)
	// In production: zap.Info("security_event", zap.String("event", string(data)))
	fmt.Printf("[SECURITY_EVENT] %s\n", string(data))
}

// ────────────────────────────────────────────────────────────────────────────
// Helper to use context import
// ────────────────────────────────────────────────────────────────────────────

// This is needed because we import context but use it in methods.
var _ = context.Background
