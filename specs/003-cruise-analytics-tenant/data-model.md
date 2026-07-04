# Data Model: 二期 — 邮轮游 + 数据分析 + 多租户 + 营销增强

**Date**: 2026-07-04
**Spec**: [spec.md](spec.md)
**PRD Reference**: §12.1.4 邮轮域实体, §9.2 多租户数据隔离

## 邮轮域实体

### cruise_line（邮轮公司）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID，RLS隔离 |
| name_cn | VARCHAR(100) | 是 | 公司中文名称 |
| name_en | VARCHAR(100) | 是 | 公司英文名称 |
| brand_color | VARCHAR(7) | 否 | 品牌色HEX值 |
| logo_url | VARCHAR(500) | 否 | Logo图片URL |
| parent_id | BIGINT | 否 | 母公司ID（集团-品牌-子品牌层级） |
| imo_number | VARCHAR(20) | 否 | IMO编号 |
| customer_service_phone | VARCHAR(20) | 否 | 客服电话 |
| customer_service_email | VARCHAR(100) | 否 | 客服邮箱 |
| status | VARCHAR(20) | 是 | enabled/disabled |
| created_at | TIMESTAMPTZ | 是 | 创建时间 |
| updated_at | TIMESTAMPTZ | 是 | 更新时间 |

**索引**: `uk_cruise_line_tenant_name(tenant_id, name_cn)` UNIQUE

### cruise_ship（邮轮船只）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_line_id | BIGINT NOT NULL | 是 | 所属邮轮公司ID |
| name_cn | VARCHAR(100) | 是 | 船名中文 |
| name_en | VARCHAR(100) | 是 | 船名英文 |
| gross_tonnage | INTEGER | 是 | 总吨位(GRT) |
| passenger_capacity | INTEGER | 是 | 载客量 |
| crew_count | INTEGER | 是 | 船员数 |
| cabin_count | INTEGER | 是 | 舱房总数 |
| maiden_year | INTEGER | 是 | 首航年份 |
| deck_count | INTEGER | 是 | 甲板层数 |
| length_meters | DECIMAL(6,1) | 否 | 船长(米) |
| speed_knots | DECIMAL(4,1) | 否 | 服务航速(节) |
| port_of_registry | VARCHAR(50) | 否 | 船籍港 |
| status | VARCHAR(20) | 是 | active/dry_dock/decommissioned/building |
| need_online_checkin | BOOLEAN | 是 | 是否需要在线值船 |
| need_manual_ticket | BOOLEAN | 是 | 是否需要手动上传船票 |
| hero_media | JSONB | 否 | 首页媒体资源：图片URL数组+视频URL，格式 `{"images":["url1","url2"],"video_url":"url"}` |
| company_background | TEXT | 否 | 邮轮公司/品牌故事背景（富文本，支持HTML） |
| highlights | JSONB | 否 | 船舶亮点卡片，格式 `[{"icon":"cabin","label":"奢华客房","value":"1358间客房，含464间带阳台房及58间豪华套房"},{"icon":"dining","label":"环球美食","value":"4个主题餐厅与11个特色酒吧"},...]` |
| promo_headline | VARCHAR(100) | 否 | 宣传主标题，如"开启您的海上理想之旅" |
| promo_subheadline | VARCHAR(200) | 否 | 宣传副标题 |
| deck_plan_url | VARCHAR(500) | 否 | 甲板平面图URL |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_cruise_ship_line(tenant_id, cruise_line_id)`

**展示字段说明**: `hero_media`、`company_background`、`highlights`、`promo_headline`、`promo_subheadline`、`deck_plan_url` 为邮轮详情页展示专用字段，后台管理页面通过专门的"船舶Profile编辑器"维护，C端邮轮详情页以图文并茂的形式展示。`highlights`数组支持运营人员自定义亮点卡片（图标+标签+描述），典型内容包括：奢华客房、环球美食、活力运动、缤纷娱乐等船舶特色。`deck_plan_url`指向运营上传的甲板平面图图片，C端可点击查看各层甲板布局。

### cabin_category（舱房类型）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_ship_id | BIGINT NOT NULL | 是 | 所属船只ID |
| code | VARCHAR(3) | 是 | INT/OCV/BAL/SUI |
| sub_type_code | VARCHAR(5) | 否 | 子类型代码，如 IC/IP/EC/EP/BC/BP/MS/S/GS |
| sub_type_name_cn | VARCHAR(50) | 否 | 子类型中文名称，如"标准内舱房"/"高级内舱房" |
| sub_type_name_en | VARCHAR(50) | 否 | 子类型英文名称 |
| name_cn | VARCHAR(50) | 是 | 主类型名称中文（内舱房/海景房/阳台房/套房） |
| name_en | VARCHAR(50) | 是 | 主类型英文名称 |
| min_area_sqm | DECIMAL(5,1) | 是 | 最小面积(m²) |
| max_area_sqm | DECIMAL(5,1) | 是 | 最大面积(m²) |
| has_balcony | BOOLEAN | 是 | 是否有阳台 |
| balcony_area_sqm | DECIMAL(5,1) | 否 | 阳台面积(m²) |
| has_obstruction | BOOLEAN | 否 | 是否有遮挡 |
| obstruction_type | VARCHAR(50) | 否 | 遮挡类型（完全无遮挡/部分遮挡/显著遮挡/封闭式阳台） |
| max_occupancy | INTEGER | 是 | 最大入住人数(1-4) |
| bed_config | JSONB | 是 | 床型配置：{"type":"king","count":1,"convertible":true} |
| facilities | JSONB | 是 | 设施清单JSON数组 |
| view_type | VARCHAR(20) | 是 | none/window/balcony/panoramic |
| is_accessible | BOOLEAN | 否 | 是否无障碍房型 |
| price_modifier | DECIMAL(4,3) | 否 | 景观质量价格修正系数（如0.85表示-15%） |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_cabin_category_ship_code(tenant_id, cruise_ship_id, code, sub_type_code)` UNIQUE（sub_type_code为NULL时同一code仅一条记录）

**子类型说明**: 每种主类型（INT/OCV/BAL/SUI）下可配置多个子类型（sub_type_code），用于区分同类型舱房的不同等级。例如内舱房(INT)下有标准内舱房(IC)和高级内舱房(IP)，阳台房(BAL)下有标准全景阳台房(BC)和高级全景阳台房(BP)。子类型在C端舱房对比页面以卡片形式展示，每个子类型可独立配置价格。不配置子类型时，sub_type_code为NULL，该主类型作为唯一选项展示。

**面积范围说明**: 以上面积范围为行业典型值（参考PRD §4.4.2和§6.1.6），实际面积按每艘船只的具体舱房配置录入。data-model中的min/max_area_sqm字段支持按船只独立配置，不做硬编码约束。

### sailing（航次）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_ship_id | BIGINT NOT NULL | 是 | 所属船只ID |
| sailing_number | VARCHAR(20) | 是 | 航次号（唯一） |
| route_name | VARCHAR(200) | 是 | 航线名称 |
| departure_date | DATE | 是 | 出发日期 |
| return_date | DATE | 是 | 返回日期 |
| duration_days | INTEGER | 是 | 航次天数（晚数） |
| departure_port | VARCHAR(100) | 是 | 出发港口 |
| arrival_port | VARCHAR(100) | 是 | 目的港口 |
| route_map_url | VARCHAR(500) | 否 | 航线静态地图图片URL |
| min_price_cents | BIGINT | 是 | 最低起价（分，双人入住基准） |
| status | VARCHAR(20) | 是 | planned/on_sale/boarding/completed/cancelled |
| sales_status | VARCHAR(20) | 是 | open/closed/waitlist |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_sailing_number(tenant_id, sailing_number)` UNIQUE, `idx_sailing_ship_date(tenant_id, cruise_ship_id, departure_date)`

### port_of_call（停靠港口）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| sailing_id | BIGINT NOT NULL | 是 | 所属航次ID |
| port_order | INTEGER | 是 | 停靠顺序(Day 1, Day 2...) |
| port_name | VARCHAR(100) | 是 | 港口名称（中英文） |
| port_code | VARCHAR(10) | 否 | 港口代码 |
| country | VARCHAR(50) | 是 | 国家 |
| arrival_time | TIMESTAMPTZ | 是 | 到港时间（当地时间） |
| departure_time | TIMESTAMPTZ | 是 | 离港时间（当地时间） |
| stay_hours | DECIMAL(4,1) | 否 | 停留时长（小时） |
| stop_type | VARCHAR(20) | 是 | sea_day/port_day/half_day |
| timezone | VARCHAR(50) | 否 | 港口时区 |

**索引**: `idx_port_of_call_sailing(tenant_id, sailing_id, port_order)`

### cabin_price（舱房价格 — 按人计价）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| sailing_id | BIGINT NOT NULL | 是 | 航次ID |
| cabin_category_id | BIGINT NOT NULL | 是 | 舱房类型ID |
| guest_ordinal | SMALLINT | 是 | 第几位客人(1/2/3/4) |
| price_cents | BIGINT | 是 | 人均价格（分），运营人员手动设置 |
| tax_cents | BIGINT | 否 | 税费（分），运营人员手动设置 |
| service_fee_cents | BIGINT | 否 | 服务费（分），运营人员手动设置 |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_cabin_price_sailing_cat_guest(tenant_id, sailing_id, cabin_category_id, guest_ordinal)` UNIQUE

**计价逻辑说明**:
- `guest_ordinal=1`: 第1人价格（运营人员手动设置）
- `guest_ordinal=2`: 第2人价格（运营人员手动设置）
- `guest_ordinal=3`: 第3人价格（运营人员手动设置）
- `guest_ordinal=4`: 第4人价格（运营人员手动设置）
- 各序位价格独立配置，不使用预设折扣比例或公式

### cabin_price_age_range（舱房按年龄段差异化定价 — 可选）

> 仅在船方做促销活动时启用，用于为第2/3/4人配置不同年龄段的价格。正常情况下不启用此表，所有年龄段价格相同。

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cabin_price_id | BIGINT NOT NULL | 是 | 关联 cabin_price.id（guest_ordinal 必须为 2/3/4） |
| age_min | SMALLINT | 是 | 年龄下限（含） |
| age_max | SMALLINT | 是 | 年龄上限（含） |
| price_cents | BIGINT | 是 | 该年龄段人均价格（分） |
| tax_cents | BIGINT | 否 | 该年龄段税费（分） |
| service_fee_cents | BIGINT | 否 | 该年龄段服务费（分） |
| label | VARCHAR(50) | 否 | 档位标签（如"成人""儿童""婴儿"） |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_cabin_price_age_range(tenant_id, cabin_price_id, age_min, age_max)`

**使用说明**:
- 当 `cabin_price_age_range` 中存在记录时，系统根据出游人年龄匹配对应档位价格
- 当未匹配到任何年龄段记录时，回退到 `cabin_price` 中该序位的默认价格
- 此表仅用于船方促销活动场景（如"儿童半价""婴儿仅收税费"等），正常运营时所有年龄段价格相同

### cabin_inventory（舱房库存 — 航次×舱房类型矩阵）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| sailing_id | BIGINT NOT NULL | 是 | 航次ID |
| cabin_category_id | BIGINT NOT NULL | 是 | 舱房类型ID |
| total_count | INTEGER | 是 | 总舱房数 |
| sold_count | INTEGER | 是 | 已售舱房数 |
| reserved_count | INTEGER | 是 | 预留舱房数 |
| maintenance_count | INTEGER | 是 | 维护舱房数 |
| available_count | INTEGER GENERATED | 是 | 可用数 = total - sold - reserved - maintenance |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_cabin_inventory_sailing_cat(tenant_id, sailing_id, cabin_category_id)` UNIQUE

### cabin_room（舱房房号）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_ship_id | BIGINT NOT NULL | 是 | 所属船只ID |
| cabin_category_id | BIGINT NOT NULL | 是 | 舱房类型ID |
| room_number | VARCHAR(20) | 是 | 房号 |
| deck_level | INTEGER | 是 | 甲板层 |
| position_fore_aft | VARCHAR(10) | 否 | 前部/中部/后部 |
| position_port_starboard | VARCHAR(10) | 否 | 左舷/右舷 |
| special_attributes | JSONB | 否 | 特殊属性 |
| order_id | BIGINT | 否 | 分配的订单ID（NULL表示未分配） |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_cabin_room_number(tenant_id, cruise_ship_id, room_number)` UNIQUE

### cruise_facility（邮轮设施）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_ship_id | BIGINT NOT NULL | 是 | 所属船只ID |
| category_code | VARCHAR(3) | 是 | DIN/BAR/ENT/WEL/POL/SHO/KID/OUT/PUB/MED/SVC |
| name_cn | VARCHAR(100) | 是 | 设施名称中文 |
| name_en | VARCHAR(100) | 是 | 设施名称英文 |
| deck_location | VARCHAR(50) | 否 | 所在甲板和区域 |
| max_capacity | INTEGER | 否 | 最大容纳人数 |
| operating_hours | JSONB | 否 | 开放时段 |
| charge_type | VARCHAR(20) | 是 | free/paid/included/members_only |
| reservation_required | BOOLEAN | 否 | 是否需要预约 |
| age_restriction | VARCHAR(20) | 否 | all/adult_18+/children_only |
| is_accessible | BOOLEAN | 否 | 无障碍设施标识 |
| description_cn | TEXT | 否 | 中文描述 |
| description_en | TEXT | 否 | 英文描述 |
| images | JSONB | 否 | 图片URL数组 |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

### check_in_document（值船文档）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| cruise_ship_id | BIGINT NOT NULL | 是 | 关联邮轮船只 |
| file_url | VARCHAR(500) | 是 | 文档文件URL |
| file_size_bytes | BIGINT | 是 | 文件大小 |
| version | INTEGER | 是 | 版本号 |
| is_current | BOOLEAN | 是 | 是否当前版本 |
| uploaded_by | BIGINT | 是 | 上传人ID |
| created_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_checkin_doc_ship(tenant_id, cruise_ship_id, is_current)`

### ship_ticket（船票）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| order_id | BIGINT NOT NULL | 是 | 关联订单ID |
| cabin_room_id | BIGINT | 否 | 关联舱房ID |
| file_url | VARCHAR(500) | 是 | 船票PDF文件URL |
| file_size_bytes | BIGINT | 是 | 文件大小 |
| version | INTEGER | 是 | 版本号 |
| is_current | BOOLEAN | 是 | 是否当前版本 |
| download_time | TIMESTAMPTZ | 否 | 用户下载时间 |
| uploaded_by | BIGINT | 是 | 上传人ID |
| created_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_ship_ticket_order(tenant_id, order_id, is_current)`

### check_in_reminder（值船提醒）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| order_id | BIGINT NOT NULL | 是 | 关联订单ID |
| reminder_type | VARCHAR(20) | 是 | instant/day30/day7 |
| scheduled_at | TIMESTAMPTZ | 是 | 计划发送时间 |
| sent_at | TIMESTAMPTZ | 否 | 实际发送时间 |
| status | VARCHAR(20) | 是 | pending/sent/skipped/failed |
| skip_reason | VARCHAR(50) | 否 | 跳过原因（ticket_downloaded/checkin_completed） |
| channels | JSONB | 是 | 发送渠道：["sms","in_app"] |
| created_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_checkin_reminder_order(tenant_id, order_id)`, `idx_checkin_reminder_scheduled(tenant_id, status, scheduled_at)`

## 多租户域实体

### tenant（租户）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| name | VARCHAR(100) | 是 | 租户名称 |
| code | VARCHAR(50) | 是 | 租户编码（唯一） |
| industry | VARCHAR(50) | 否 | 所属行业 |
| contact_name | VARCHAR(50) | 是 | 联系人姓名 |
| contact_phone | VARCHAR(20) | 是 | 联系人电话 |
| contact_email | VARCHAR(100) | 否 | 联系人邮箱 |
| plan_type | VARCHAR(20) | 是 | basic/standard/enterprise |
| domain | VARCHAR(200) | 否 | 独立域名或子域名 |
| effective_from | DATE | 是 | 生效日期 |
| effective_until | DATE | 否 | 到期日期 |
| status | VARCHAR(20) | 是 | initializing/active/expired/suspended/cancelled |
| db_mode | VARCHAR(20) | 是 | shared/dedicated |
| db_connection_string | TEXT | 否 | 独立数据库连接串（dedicated模式） |
| cancelled_at | TIMESTAMPTZ | 否 | 注销时间 |
| freeze_until | TIMESTAMPTZ | 否 | 冷冻期截止时间 |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_tenant_code(code)` UNIQUE, `uk_tenant_domain(domain)` UNIQUE

### tenant_quota（租户资源配额）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| quota_type | VARCHAR(50) | 是 | product_count/supplier_count/storage_mb/admin_concurrent/monthly_orders/api_qps/domain_count |
| max_value | BIGINT | 是 | 配额上限 |
| current_value | BIGINT | 是 | 当前使用量 |
| warn_threshold_pct | INTEGER | 否 | 预警阈值百分比（默认80） |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_tenant_quota_type(tenant_id, quota_type)` UNIQUE

### tenant_brand（租户品牌配置）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| logo_url | VARCHAR(500) | 否 | Logo图片URL |
| favicon_url | VARCHAR(500) | 否 | Favicon URL |
| primary_color | VARCHAR(7) | 否 | 主题色HEX |
| secondary_color | VARCHAR(7) | 否 | 辅助色HEX |
| button_border_radius | INTEGER | 否 | 按钮圆角(px) |
| font_family | VARCHAR(100) | 否 | 字体 |
| banner_config | JSONB | 否 | Banner配置JSON |
| recommendation_config | JSONB | 否 | 推荐位配置JSON |
| footer_config | JSONB | 否 | 页脚配置JSON |
| miniprogram_theme | JSONB | 否 | 小程序主题配置JSON |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

### tenant_payment_config（租户支付配置）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| channel | VARCHAR(20) | 是 | alipay/wechat/unionpay |
| is_enabled | BOOLEAN | 是 | 是否启用 |
| merchant_id | VARCHAR(100) | 否 | 商户号 |
| api_key_encrypted | TEXT | 否 | API密钥（AES-256-GCM加密） |
| app_id | VARCHAR(100) | 否 | 应用ID |
| certificate_url | VARCHAR(500) | 否 | 证书文件URL |
| settlement_account | VARCHAR(100) | 否 | 结算银行账户 |
| review_status | VARCHAR(20) | 是 | pending/approved/rejected |
| reviewed_by | BIGINT | 否 | 审核人 |
| reviewed_at | TIMESTAMPTZ | 否 | 审核时间 |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

**索引**: `uk_tenant_payment_channel(tenant_id, channel)` UNIQUE

## 营销域实体

### banner（首页Banner）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| position | VARCHAR(20) | 是 | home_top/category/channel |
| title | VARCHAR(200) | 否 | 标题 |
| image_url | VARCHAR(500) | 是 | 图片URL |
| link_url | VARCHAR(500) | 否 | 跳转链接 |
| start_time | TIMESTAMPTZ | 否 | 展示开始时间 |
| end_time | TIMESTAMPTZ | 否 | 展示结束时间 |
| sort_order | INTEGER | 是 | 排序号 |
| status | VARCHAR(20) | 是 | active/inactive |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

### campaign_page（专题活动页）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| name | VARCHAR(200) | 是 | 页面名称 |
| slug | VARCHAR(100) | 否 | URL slug |
| components | JSONB | 是 | 组件配置JSON数组 |
| h5_url | VARCHAR(500) | 否 | 发布后的H5链接 |
| qr_code_url | VARCHAR(500) | 否 | 二维码图片URL |
| status | VARCHAR(20) | 是 | draft/published/offline |
| publish_at | TIMESTAMPTZ | 否 | 定时发布时间 |
| offline_at | TIMESTAMPTZ | 否 | 定时下线时间 |
| published_at | TIMESTAMPTZ | 否 | 实际发布时间 |
| created_by | BIGINT | 是 | 创建人ID |
| created_at | TIMESTAMPTZ | 是 | |
| updated_at | TIMESTAMPTZ | 是 | |

## 数据分析域（物化视图/聚合表）

### analytics_daily_sales（每日销售聚合）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| stat_date | DATE | 是 | 统计日期 |
| product_type | VARCHAR(20) | 否 | domestic_group/outbound_group/cruise |
| destination_id | BIGINT | 否 | 目的地ID |
| supplier_id | BIGINT | 否 | 供应商ID |
| order_count | INTEGER | 是 | 订单量 |
| gmv_cents | BIGINT | 是 | GMV（分） |
| paid_gmv_cents | BIGINT | 是 | 实付GMV（分） |
| refund_amount_cents | BIGINT | 是 | 退款额（分） |
| refund_rate | DECIMAL(5,4) | 否 | 退款率 |
| avg_order_cents | BIGINT | 否 | 客单价（分） |
| created_at | TIMESTAMPTZ | 是 | |

**索引**: `idx_daily_sales_tenant_date(tenant_id, stat_date, product_type)`

**聚合策略**: analytics_daily_sales采用普通表+定时批处理（每日凌晨Asynq任务聚合前一日数据），而非PostgreSQL物化视图。原因：(1) 物化视图的REFRESH MATERIALIZED VIEW CONCURRENTLY需要UNIQUE索引，对多租户场景的(tenant_id, stat_date, product_type, destination_id, supplier_id)组合唯一性维护复杂；(2) 批处理可精确控制聚合逻辑（含退款、优惠、佣金拆分）；(3) 准实时指标（5分钟延迟）通过Redis Hash独立实现，不依赖此表。user_rfm同理。

### user_rfm（用户RFM分层）

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| id | BIGSERIAL PK | 是 | 主键 |
| tenant_id | BIGINT NOT NULL | 是 | 租户ID |
| user_id | BIGINT NOT NULL | 是 | 用户ID |
| recency_days | INTEGER | 是 | 最近消费距今天数 |
| frequency_90d | INTEGER | 是 | 90天内下单次数 |
| monetary_cents_90d | BIGINT | 是 | 90天内累计消费金额（分） |
| r_score | SMALLINT | 是 | R评分(1-5) |
| f_score | SMALLINT | 是 | F评分(1-5) |
| m_score | SMALLINT | 是 | M评分(1-5) |
| segment | VARCHAR(20) | 是 | high_value/medium_value/low_value |
| calculated_at | TIMESTAMPTZ | 是 | 计算时间 |

**索引**: `uk_rfm_user(tenant_id, user_id)` UNIQUE, `idx_rfm_segment(tenant_id, segment)`

## RLS策略（所有业务表通用）

```sql
-- 为每张业务表启用RLS并创建策略
-- 以cruise_line为例，其余表同理
ALTER TABLE cruise_line ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenant_isolation ON cruise_line
    USING (tenant_id = current_setting('app.current_tenant')::BIGINT);

-- 超级管理员绕过RLS
ALTER TABLE cruise_line FORCE ROW LEVEL SECURITY;
-- 超级管理员角色通过 bypass_rls 属性绕过
```

**应用层注入**:
```go
// GORM Scope自动注入tenant_id
func TenantScope(tenantID int64) func(db *gorm.DB) *gorm.DB {
    return func(db *gorm.DB) *gorm.DB {
        return db.Where("tenant_id = ?", tenantID)
    }
}

// 连接池Hook
func SetTenantContext(ctx context.Context, conn *pgx.Conn, tenantID int64) error {
    _, err := conn.Exec(ctx, "SET LOCAL app.current_tenant = $1", tenantID)
    return err
}
```
