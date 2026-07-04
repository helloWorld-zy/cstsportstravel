# Tasks: 二期 — 邮轮游 + 数据分析 + 多租户 + 营销增强

**Input**: Design documents from `/specs/003-cruise-analytics-tenant/`

**Prerequisites**: plan.md ✅, spec.md ✅, research.md ✅, data-model.md ✅, contracts/ ✅, quickstart.md ✅

**Organization**: Tasks are grouped by phase, matching the user's suggested structure. Each phase maps to one or more User Stories from spec.md.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (US1-US5)
- Include exact file paths in descriptions

---

## Phase 1: 邮轮基础数据管理 (US1)

**Goal**: 建立邮轮公司、船只、舱房类型、设施的完整CRUD管理能力

**Independent Test**: 运营人员可以完成"创建邮轮公司→创建船只→配置舱房类型→录入设施"全流程

### 后端 Domain 层

- [ ] T001 [P] [US1] 创建 cruise_line 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/cruise_line.go 和 migrations/001_cruise_line.sql
- [ ] T002 [P] [US1] 创建 cruise_ship 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/cruise_ship.go 和 migrations/002_cruise_ship.sql
- [ ] T003 [P] [US1] 创建 cabin_category 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/cabin_category.go 和 migrations/003_cabin_category.sql
- [ ] T004 [P] [US1] 创建 cabin_room 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/cabin_room.go 和 migrations/004_cabin_room.sql
- [ ] T005 [P] [US1] 创建 cruise_facility 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/cruise_facility.go 和 migrations/005_cruise_facility.sql

### 后端 Repository 层

- [ ] T006 [US1] 实现 CruiseLineRepository（CRUD + 分页查询 + 按名称/状态筛选） in services/cruise-service/internal/repository/cruise_line_repo.go
- [ ] T007 [US1] 实现 CruiseShipRepository（CRUD + 按公司/状态筛选） in services/cruise-service/internal/repository/cruise_ship_repo.go
- [ ] T008 [US1] 实现 CabinCategoryRepository（CRUD + 按船只查询） in services/cruise-service/internal/repository/cabin_category_repo.go
- [ ] T009 [P] [US1] 实现 CabinRoomRepository（CRUD + 按船只/类型查询 + 批量导入） in services/cruise-service/internal/repository/cabin_room_repo.go
- [ ] T010 [P] [US1] 实现 CruiseFacilityRepository（CRUD + 按船只/分类查询） in services/cruise-service/internal/repository/cruise_facility_repo.go

### 后端 Service 层

- [ ] T011 [US1] 实现 CruiseLineService（创建/更新/停用 + 集团层级校验） in services/cruise-service/internal/service/cruise_line_service.go
- [ ] T012 [US1] 实现 CruiseShipService（创建/更新/值船配置 + 状态校验：干船坞/停用不可引用） in services/cruise-service/internal/service/cruise_ship_service.go
- [ ] T013 [US1] 实现 CabinCategoryService（四类型管理 + 景观质量价格修正系数） in services/cruise-service/internal/service/cabin_category_service.go
- [ ] T014 [US1] 实现 CabinRoomService（房号管理 + Excel批量导入解析 + 覆盖上传） in services/cruise-service/internal/service/cabin_room_service.go
- [ ] T015 [US1] 实现 CruiseFacilityService（11大类管理 + 多语言 + 图片URL管理） in services/cruise-service/internal/service/cruise_facility_service.go

### 后端 Handler 层（API 契约实现）

- [ ] T016 [US1] 实现 CruiseLineHandler（POST/GET/PUT/DELETE /cruise-lines） in services/cruise-service/internal/handler/cruise_line_handler.go
- [ ] T017 [US1] 实现 CruiseShipHandler（POST/GET/PUT /cruise-ships + PUT /checkin-config） in services/cruise-service/internal/handler/cruise_ship_handler.go
- [ ] T018 [US1] 实现 CabinCategoryHandler（POST/GET/PUT /cabin-categories） in services/cruise-service/internal/handler/cabin_category_handler.go
- [ ] T019 [US1] 实现 CabinRoomHandler（POST /cabin-rooms/import + GET /cabin-rooms） in services/cruise-service/internal/handler/cabin_room_handler.go
- [ ] T020 [US1] 实现 CruiseFacilityHandler（POST/GET/PUT /facilities） in services/cruise-service/internal/handler/cruise_facility_handler.go

### 后端 路由注册

- [ ] T021 [US1] 注册邮轮基础数据管理路由组 in services/cruise-service/internal/router/router.go

### 前端 后台管理页面

- [ ] T022 [P] [US1] 邮轮公司管理页（列表+创建/编辑表单+状态切换+品牌色选择器+Logo上传+母公司关联选择） in frontend/admin/views/cruise/CruiseLineManagement.vue
- [ ] T023 [P] [US1] 船只管理页（列表+创建/编辑表单+值船配置开关） in frontend/admin/views/cruise/CruiseShipManagement.vue
- [ ] T024 [P] [US1] 舱房类型管理页（四类型卡片视图+参数编辑+景观质量选项） in frontend/admin/views/cruise/CabinCategoryManagement.vue
- [ ] T025 [US1] 舱房房号管理页（Excel批量导入+模板下载+单条录入+覆盖上传） in frontend/admin/views/cruise/CabinRoomManagement.vue
- [ ] T026 [P] [US1] 设施管理页（11分类Tab+列表+创建/编辑表单+图片多角度上传+多语言描述） in frontend/admin/views/cruise/FacilityManagement.vue

### 船舶Profile展示内容管理（Phase 1 补充）

- [ ] T026a [US1] 扩展 cruise_ship 领域模型：新增 hero_media (JSONB), company_background (TEXT), highlights (JSONB), promo_headline (VARCHAR), promo_subheadline (VARCHAR), deck_plan_url (VARCHAR) 六个展示字段，更新迁移脚本 in services/cruise-service/internal/domain/cruise_ship.go 和 migrations/002_cruise_ship.sql
- [ ] T026b [US1] 扩展 cabin_category 领域模型：新增 sub_type_code (VARCHAR), sub_type_name_cn (VARCHAR), sub_type_name_en (VARCHAR) 三个子类型字段，更新唯一索引为 (tenant_id, cruise_ship_id, code, sub_type_code) in services/cruise-service/internal/domain/cabin_category.go 和 migrations/003_cabin_category.sql
- [ ] T026c [US1] 扩展 CruiseShipService：新增 UpdateProfile 方法（独立于基础CRUD，仅更新展示字段 hero_media/company_background/highlights/promo_headline/promo_subheadline/deck_plan_url） in services/cruise-service/internal/service/cruise_ship_service.go
- [ ] T026d [US1] 扩展 CruiseShipHandler：新增 PUT /cruise-ships/:id/profile 端点（仅更新展示字段），更新 GET /cruise-ships/:id 响应包含展示字段 in services/cruise-service/internal/handler/cruise_ship_handler.go
- [ ] T026e [US1] 船舶Profile编辑器页面（分区块编辑：媒体上传区含多图+视频URL拖拽排序、宣传标语输入、亮点卡片编辑器含图标选择+标签+描述+增删排序+预设模板、品牌故事富文本编辑器、甲板平面图上传，每个区块独立保存，支持实时预览C端效果） in frontend/admin/views/cruise/ShipProfileEditor.vue
- [ ] T026f [US1] 扩展舱房子类型管理：舱房类型管理页支持在同一主类型下创建/编辑多个子类型（标准/高级等），子类型含独立的面积、容纳人数、价格和描述 in frontend/admin/views/cruise/CabinCategoryManagement.vue

**Checkpoint**: 邮轮基础数据管理完成，运营人员可维护邮轮公司/船只/船舶Profile展示内容/舱房（含子类型）/设施

---

## Phase 2: 航次管理（航线/停靠港口/库存矩阵）(US1)

**Goal**: 建立航次完整管理能力，含停靠港口、舱房价格矩阵、库存管理

**Independent Test**: 运营人员可以创建航次→配置停靠港口→设置舱房价格矩阵→管理库存

### 后端 Domain 层

- [ ] T027 [P] [US1] 创建 sailing 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/sailing.go 和 migrations/006_sailing.sql
- [ ] T028 [P] [US1] 创建 port_of_call 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/port_of_call.go 和 migrations/007_port_of_call.sql
- [ ] T029 [P] [US1] 创建 cabin_price 领域模型（按人计价：guest_ordinal 1/2/3/4） in services/cruise-service/internal/domain/cabin_price.go 和 migrations/008_cabin_price.sql
- [ ] T030 [P] [US1] 创建 cabin_inventory 领域模型（航次×舱房类型矩阵 + generated column available_count） in services/cruise-service/internal/domain/cabin_inventory.go 和 migrations/009_cabin_inventory.sql

### 后端 Repository 层

- [ ] T031 [US1] 实现 SailingRepository（CRUD + 按船只/状态/日期筛选 + 航次模板批量生成） in services/cruise-service/internal/repository/sailing_repo.go
- [ ] T032 [P] [US1] 实现 PortOfCallRepository（CRUD + 按航次查询 + 排序） in services/cruise-service/internal/repository/port_of_call_repo.go
- [ ] T033 [P] [US1] 实现 CabinPriceRepository（CRUD + 按航次×舱房类型×客人序位查询） in services/cruise-service/internal/repository/cabin_price_repo.go
- [ ] T034 [US1] 实现 CabinInventoryRepository（库存查询 + 预扣/释放/正式扣减 + Redis原子操作防超卖） in services/cruise-service/internal/repository/cabin_inventory_repo.go

### 后端 Service 层

- [ ] T035 [US1] 实现 SailingService（航次CRUD + 停靠港口明细管理 + 航次模板 + 状态流转：计划中→销售中→即将出航→已完成/取消） in services/cruise-service/internal/service/sailing_service.go
- [ ] T036 [US1] 实现 CabinPriceService（按人计价配置 + 第3/4人折扣逻辑 + 税费/服务费分项） in services/cruise-service/internal/service/cabin_price_service.go
- [ ] T037 [US1] 实现 CabinInventoryService（库存矩阵管理 + 预扣机制 + 30分钟超时自动释放 + 航次取消批量释放） in services/cruise-service/internal/service/cabin_inventory_service.go

### 后端 Handler 层

- [ ] T038 [US1] 实现 SailingHandler（POST/GET/PUT /sailings + POST /from-template） in services/cruise-service/internal/handler/sailing_handler.go
- [ ] T039 [US1] 实现 CabinPriceHandler（PUT/GET /cabin-prices） in services/cruise-service/internal/handler/cabin_price_handler.go
- [ ] T040 [US1] 实现 CabinInventoryHandler（GET /cabin-inventory + 库存操作） in services/cruise-service/internal/handler/cabin_inventory_handler.go

### 后端 库存预扣定时任务

- [ ] T041 [US1] 实现 Asynq延迟任务：舱房库存预扣30分钟超时自动释放 in services/cruise-service/internal/task/inventory_release_task.go

### 前端 后台管理页面

- [ ] T042 [US1] 航次管理页（列表+创建/编辑表单+停靠港口明细编辑器+排序+航次模板创建和批量生成） in frontend/admin/views/cruise/SailingManagement.vue
- [ ] T043 [US1] 舱房价格配置页（按航次×舱房类型×客人序位配置四行价格+税费+服务费） in frontend/admin/views/cruise/CabinPriceConfig.vue
- [ ] T044 [US1] 库存矩阵视图（航次×舱房类型二维表格，实时显示可用/已售/预留/维护数量） in frontend/admin/views/cruise/CabinInventoryMatrix.vue

**Checkpoint**: 航次管理完成，库存矩阵可用，按人计价逻辑就绪

---

## Phase 3: 邮轮 C 端搜索与预订 (US2)

**Goal**: 消费者可以搜索邮轮产品、查看详情、对比舱房、完成预订全流程

**Independent Test**: 已登录用户可完成"搜索→筛选→查看详情→选航次→选舱房→填出游人→附加服务→确认支付→查看值船指南/下载船票"全流程

### 后端 C端搜索接口

- [ ] T045 [US2] 实现邮轮搜索API（按航线区域/出发港口/日期范围/行程天数/邮轮公司/价格区间筛选 + Meilisearch索引同步） in services/cruise-service/internal/handler/cruise_search_handler.go
- [ ] T046 [US2] 实现航次日历API（日历视图数据：日期→起价+库存状态） in services/cruise-service/internal/handler/cruise_search_handler.go
- [ ] T047 [US2] 实现邮轮详情API（船只参数+展示字段hero_media/highlights/company_background/promo标语+设施分类导航+甲板平面图+可预订航次列表） in services/cruise-service/internal/handler/cruise_search_handler.go
- [ ] T048 [US2] 实现舱房对比API（按主类型分组的子类型面积/窗户/床型/容纳人数/设施/起价对比） in services/cruise-service/internal/handler/cruise_search_handler.go
- [ ] T049 [US2] 实现实时价格计算API（按人计价：第1/2人标准价+第3/4人折扣价+税费+服务费） in services/cruise-service/internal/handler/cruise_search_handler.go

### 后端 邮轮预订流程

- [ ] T050 [US2] 实现邮轮预订Service（选舱房类型→填出游人→附加服务→确认订单→库存预扣） in services/cruise-service/internal/service/cruise_booking_service.go
- [ ] T051 [US2] 实现出游人信息校验（主要预订人≥21岁 + 护照有效期覆盖航次结束后6个月 + 紧急联系人） in services/cruise-service/internal/service/guest_validation_service.go
- [ ] T052 [US2] 实现邮轮附加服务选择（酒水包/WiFi/岸上观光/特色餐饮，价格实时计入总价） in services/cruise-service/internal/service/addon_service.go
- [ ] T053 [US2] 实现邮轮订单创建Handler（POST /cruise/orders） in services/cruise-service/internal/handler/cruise_order_handler.go
- [ ] T054 [US2] 实现与order-service的集成（邮轮订单作为子订单关联主订单） in services/cruise-service/internal/service/order_integration_service.go
- [ ] T055 [US2] 实现与payment-service的集成（支持定金+尾款模式） in services/cruise-service/internal/service/payment_integration_service.go

### 后端 Meilisearch索引

- [ ] T056 [US2] 实现邮轮产品Meilisearch索引同步（CDC via Asynq延迟任务，5秒内同步） in services/cruise-service/internal/task/search_index_sync_task.go

### 前端 Web销售平台

- [ ] T057 [P] [US2] 邮轮搜索页（航线区域筛选+出发港口+日期范围+行程天数+邮轮公司+价格区间+排序） in frontend/web/pages/cruise/search.vue
- [ ] T058 [P] [US2] 航次列表卡片组件（航线静态地图+船只名称+出发日期+天数+起价+促销标签） in frontend/web/components/cruise/SailingCard.vue
- [ ] T059 [P] [US2] 航次日历组件（月历视图+每日起价+库存状态+低价高亮+售罄灰度） in frontend/web/components/cruise/SailingCalendar.vue
- [ ] T060 [US2] 邮轮详情页（大图轮播+核心参数+设施分类导航+航次列表） in frontend/web/pages/cruise/ship-detail.vue
- [ ] T060a [P] [US2] ShipHero组件（hero_media图片/视频轮播，支持全屏查看，自动播放+手动切换） in frontend/web/components/cruise/ShipHero.vue
- [ ] T060b [P] [US2] ShipHighlights组件（亮点卡片网格布局，每张卡片含图标+标签+描述，响应式排列：PC端4列/平板2列/手机1列） in frontend/web/components/cruise/ShipHighlights.vue
- [ ] T060c [P] [US2] ShipStory组件（company_background富文本HTML渲染，支持图文混排，折叠/展开长文本） in frontend/web/components/cruise/ShipStory.vue
- [ ] T060d [US2] 邮轮详情页组装：整合ShipHero→promo_headline标语→ShipHighlights→ShipStory→核心参数→设施Tab分类导航（含甲板平面图查看）→舱房对比→航次列表 in frontend/web/pages/cruise/ship-detail.vue
- [ ] T061 [US2] 航次详情页（Day-by-Day时间轴+航线地图+舱房子类型对比卡片+选择入住人数） in frontend/web/pages/cruise/sailing-detail.vue
- [ ] T061a [P] [US2] CabinComparison组件（按主类型分组展示子类型卡片并排对比：子类型名称+实景图+面积+窗户/阳台类型+床型配置+容纳人数+设施清单+起价，选择子类型后选入住人数实时更新总价） in frontend/web/components/cruise/CabinComparison.vue
- [ ] T062 [US2] 邮轮预订流程页（选舱房→填出游人含护照→选附加服务→确认支付） in frontend/web/pages/cruise/booking.vue
- [ ] T063 [US2] 舱房价格计算组件（实时更新总价：按人计价+第3/4人优惠+税费+服务费） in frontend/web/components/cruise/PriceCalculator.vue

### 前端 微信小程序

- [ ] T064 [P] [US2] 小程序邮轮搜索页（适配移动端交互，功能与Web端一致） in frontend/miniprogram/pages/cruise/search.vue
- [ ] T065 [US2] 小程序邮轮详情/预订页（适配移动端，预订流程与Web端一致） in frontend/miniprogram/pages/cruise/detail.vue

**Checkpoint**: 邮轮C端搜索与预订全流程可用，按人计价正确，库存预扣生效

---

## Phase 4: 值船流程与船票管理 (US1+US2)

**Goal**: 运营人员可上传值船文档和船票，系统自动触发三节点值船提醒，消费者可查看/下载

**Independent Test**: 运营人员上传值船文档→分配舱房号→系统即时提醒→用户下载船票→后续提醒自动跳过

### 后端 Domain 层

- [ ] T066 [P] [US1] 创建 check_in_document 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/check_in_document.go 和 migrations/010_check_in_document.sql
- [ ] T067 [P] [US1] 创建 ship_ticket 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/ship_ticket.go 和 migrations/011_ship_ticket.sql
- [ ] T068 [P] [US1] 创建 check_in_reminder 领域模型和数据库迁移脚本 in services/cruise-service/internal/domain/check_in_reminder.go 和 migrations/012_check_in_reminder.sql

### 后端 Repository 层

- [ ] T069 [US1] 实现 CheckInDocumentRepository（版本管理 + 按邮轮查询当前版本 + 历史版本保留90天） in services/cruise-service/internal/repository/check_in_document_repo.go
- [ ] T070 [P] [US1] 实现 ShipTicketRepository（单条/批量上传 + 版本管理 + 下载状态记录） in services/cruise-service/internal/repository/ship_ticket_repo.go
- [ ] T071 [P] [US1] 实现 CheckInReminderRepository（提醒记录CRUD + 按订单查询 + 按计划时间查询待发送） in services/cruise-service/internal/repository/check_in_reminder_repo.go

### 后端 Service 层

- [ ] T072 [US1] 实现 CheckInDocumentService（上传PDF/文本 + 版本管理 + 新版本自动替换旧版本） in services/cruise-service/internal/service/check_in_document_service.go
- [ ] T073 [US1] 实现 ShipTicketService（单条上传 + 批量上传ZIP解析 + 关联订单 + 触发通知） in services/cruise-service/internal/service/ship_ticket_service.go
- [ ] T074 [US1] 实现 CheckInReminderService（三节点提醒：即时/30天/7天 + 跳过逻辑：已下载船票/已完成值船） in services/cruise-service/internal/service/check_in_reminder_service.go

### 后端 Handler 层

- [ ] T075 [US1] 实现 CheckInDocumentHandler（POST/GET /checkin-documents + GET /versions） in services/cruise-service/internal/handler/check_in_document_handler.go
- [ ] T076 [US1] 实现 ShipTicketHandler（POST /ship-tickets + POST /batch + GET /pending） in services/cruise-service/internal/handler/ship_ticket_handler.go
- [ ] T077 [US1] 实现 CheckInReminderHandler（POST /trigger + GET /reminders） in services/cruise-service/internal/handler/check_in_reminder_handler.go

### 后端 定时任务与事件处理

- [ ] T078 [US1] 实现NATS事件订阅：cabin.assigned → 触发即时值船提醒 in services/cruise-service/internal/event/cabin_assigned_handler.go
- [ ] T079 [US1] 实现Asynq延迟任务：出发前30天/7天值船提醒 in services/cruise-service/internal/task/checkin_reminder_task.go
- [ ] T080 [US1] 实现船票上传后自动通知（NATS事件 → marketing-service发送短信+站内信） in services/cruise-service/internal/event/ticket_uploaded_handler.go

### 后端 通知集成

- [ ] T081 [US1] 实现值船提醒通知模板化管理（按邮轮/航次维度自定义） in services/cruise-service/internal/service/notification_template_service.go

### 前端 后台管理页面

- [ ] T082 [P] [US1] 值船文档管理页（列表+上传+预览+版本历史+手动触发提醒） in frontend/admin/views/cruise/CheckInDocumentManagement.vue
- [ ] T083 [P] [US1] 船票管理页（待上传列表+单条上传+批量上传ZIP+上传状态+通知记录） in frontend/admin/views/cruise/ShipTicketManagement.vue

### 前端 C端页面

- [ ] T084 [US2] 值船指南页（查看/下载值船流程说明文档PDF） in frontend/web/pages/cruise/checkin-guide.vue
- [ ] T085 [US2] 船票下载页（下载船票PDF + 记录下载时间） in frontend/web/pages/cruise/my-ticket.vue

**Checkpoint**: 值船三节点提醒可用，船票上传/下载闭环完成

### 邮轮核心流程集成测试（Phase 1-4 补充）

- [ ] T085a [P] [US1] 舱房按人计价逻辑单元测试（第1/2人标准价+第3/4人折扣价+婴儿仅税费+边界：1人/4人） in tests/unit/cabin_price_test.go
- [ ] T085b [P] [US1] 舱房库存预扣并发测试（Redis原子操作+30分钟超时释放+超卖防护） in tests/integration/test_cabin_inventory_concurrent.go
- [ ] T085c [P] [US2] 邮轮预订流程集成测试（选舱房→填出游人→附加服务→确认订单→库存扣减） in tests/integration/test_cruise_booking_flow.go
- [ ] T085d [P] [US2] 出游人校验单元测试（主要预订人≥21岁边界+护照有效期恰好6个月边界+紧急联系人必填） in tests/unit/guest_validation_test.go
- [ ] T085e [P] [US1] 值船提醒跳过逻辑测试（已下载船票→跳过30天/7天提醒+已完成值船→跳过+未下载→正常发送） in tests/integration/test_checkin_reminder_skip.go
- [ ] T085f [P] [US1] 航次模板批量生成测试（模板→批量实例生成+日期计算+停靠港口继承） in tests/unit/sailing_template_test.go

---

## Phase 5: 邮轮退改规则体系 (US2)

**Goal**: 邮轮退改规则独立配置，按阶梯式时间窗口生效

**Independent Test**: 运营人员可按航次配置退改规则，用户申请退改时系统自动匹配适用规则并计算退款金额

### 后端

- [ ] T086 [US2] 创建邮轮退改规则领域模型（按航次独立配置 + 阶梯式时间窗口：91天以上/90-61天/60-31天/30天以内） in services/cruise-service/internal/domain/cruise_refund_rule.go 和 migrations/013_cruise_refund_rule.sql
- [ ] T087 [US2] 实现 CruiseRefundRuleRepository in services/cruise-service/internal/repository/cruise_refund_rule_repo.go
- [ ] T088 [US2] 实现 CruiseRefundRuleService（规则CRUD + 按航次查询 + 退款金额计算） in services/cruise-service/internal/service/cruise_refund_rule_service.go
- [ ] T089 [US2] 实现邮轮退改申请处理（与order-service退款流程集成 + 库存释放） in services/cruise-service/internal/service/cruise_refund_service.go
- [ ] T090 [US2] 实现退改规则管理Handler（POST/GET/PUT /cruise-refund-rules） in services/cruise-service/internal/handler/cruise_refund_rule_handler.go
- [ ] T091 [P] [US2] 前端：退改规则配置页（按航次配置阶梯费率+时间窗口+退款比例） in frontend/admin/views/cruise/RefundRuleConfig.vue

**Checkpoint**: 邮轮退改规则体系完成

---

## Phase 6: 数据分析与报表 (US3)

**Goal**: 运营人员可查看销售/运营/用户/财务四维看板，支持RFM分析和报表导出

**Independent Test**: 运营人员可访问数据分析看板，查看四个维度的报表数据，支持按时间/产品/渠道筛选和导出

### 后端 Domain 层

- [ ] T092 [P] [US3] 创建 analytics_daily_sales 聚合表领域模型和迁移 in services/marketing-service/internal/domain/analytics_daily_sales.go 和 migrations/020_analytics_daily_sales.sql
- [ ] T093 [P] [US3] 创建 user_rfm 用户分层领域模型和迁移 in services/marketing-service/internal/domain/user_rfm.go 和 migrations/021_user_rfm.sql

### 后端 事件驱动聚合

- [ ] T094 [US3] 实现NATS事件订阅：订单/支付/退款状态变更 → Redis准实时指标聚合（5分钟延迟） in services/marketing-service/internal/event/sales_aggregator.go
- [ ] T095 [US3] 实现T+1批处理：每日凌晨从订单库聚合至 analytics_daily_sales 表 in services/marketing-service/internal/task/daily_aggregation_task.go
- [ ] T096 [US3] 实现RFM计算任务：每日凌晨批量计算用户R/F/M评分和分层 in services/marketing-service/internal/task/rfm_calculation_task.go
- [ ] T097 [US3] 实现转化率漏斗数据收集（曝光→点击→浏览详情→下单→支付→完成出行） in services/marketing-service/internal/event/funnel_tracker.go

### 后端 Service 层

- [ ] T098 [US3] 实现 SalesDashboardService（订单量/GMV/退款率/客单价 + 按产品类型/目的地/供应商/时间下钻） in services/marketing-service/internal/service/sales_dashboard_service.go
- [ ] T099 [US3] 实现 FunnelService（全链路转化漏斗 + 按渠道/产品类型对比） in services/marketing-service/internal/service/funnel_service.go
- [ ] T100 [US3] 实现 UserAnalyticsService（注册量/DAU/MAU/复购率/画像 + RFM分层 + 留存分析） in services/marketing-service/internal/service/user_analytics_service.go
- [ ] T101 [US3] 实现 FinanceReportService（营收日报/月报/年报 + 毛利分析 + 退改分析 + 供应商绩效） in services/marketing-service/internal/service/finance_report_service.go
- [ ] T102 [US3] 实现 ReportExportService（Excel/PDF导出 + 异步生成 + 站内信通知下载） in services/marketing-service/internal/service/report_export_service.go

### 后端 Handler 层

- [ ] T103 [US3] 实现 AnalyticsHandler（GET /sales/dashboard + /funnel + /users/dashboard + /users/rfm + /users/retention + /finance/* + /export） in services/marketing-service/internal/handler/analytics_handler.go

### 前端 后台看板

- [ ] T104 [P] [US3] ECharts图表基础组件封装（折线图/柱状图/饼图/漏斗图/散点图/热力图） in frontend/admin/components/charts/BaseChart.vue
- [ ] T105 [P] [US3] 数据看板首页（核心指标卡片+趋势折线图+热销TOP10+渠道对比） in frontend/admin/views/analytics/DashboardHome.vue
- [ ] T106 [P] [US3] 销售数据看板页（按产品类型/目的地/供应商/时间维度下钻+排序） in frontend/admin/views/analytics/SalesDashboard.vue
- [ ] T107 [P] [US3] 转化率漏斗页（漏斗图+按渠道/产品类型对比） in frontend/admin/views/analytics/FunnelAnalysis.vue
- [ ] T108 [US3] RFM分析页（三维散点图/矩阵图+用户分层占比+特征描述+运营建议） in frontend/admin/views/analytics/RFMAnalysis.vue
- [ ] T109 [US3] 用户数据看板页（注册量/DAU/MAU/复购率/画像分布+留存分析） in frontend/admin/views/analytics/UserDashboard.vue
- [ ] T110 [US3] 财务报表页（营收日报/月报/年报+毛利+退改+供应商绩效+导出） in frontend/admin/views/analytics/FinanceReport.vue

**Checkpoint**: 数据分析四维看板可用，RFM分层正确，报表导出可用

---

## Phase 7: 多租户管理 (US4)

**Goal**: 系统管理员可管理租户生命周期和资源配额，租户管理员可配置品牌和支付

**Independent Test**: 管理员可完成"创建租户→配置套餐→分配域名→配置品牌→配置支付"全流程，RLS数据隔离零泄露

### 后端 平台治理 Domain 层

- [ ] T111 [P] [US4] 创建 tenant 领域模型和迁移（生命周期：初始化中→正常运行→已过期→已停用→已注销） in platform/tenant/domain/tenant.go 和 migrations/030_tenant.sql
- [ ] T112 [P] [US4] 创建 tenant_quota 领域模型和迁移（7项配额：产品/供应商/存储/并发管理员/月订单/API QPS/域名） in platform/tenant/domain/tenant_quota.go 和 migrations/031_tenant_quota.sql
- [ ] T113 [P] [US4] 创建 tenant_brand 领域模型和迁移（Logo/主题色/Banner/推荐位/页脚/小程序主题） in platform/tenant/domain/tenant_brand.go 和 migrations/032_tenant_brand.sql
- [ ] T114 [P] [US4] 创建 tenant_payment_config 领域模型和迁移（渠道配置+AES-256-GCM加密存储） in platform/tenant/domain/tenant_payment_config.go 和 migrations/033_tenant_payment_config.sql

### 后端 RLS基础设施

- [ ] T115 [US4] 实现GORM TenantScope中间件（自动注入WHERE tenant_id = ?） in platform/shared/middleware/tenant_scope.go
- [ ] T116 [US4] 实现PostgreSQL连接池Hook（SET LOCAL app.current_tenant + RESET on release） in platform/shared/middleware/rls_hook.go
- [ ] T117 [US4] 实现JWT Token租户上下文提取中间件（从token claims提取tenant_id注入请求上下文） in platform/shared/middleware/tenant_context.go
- [ ] T118 [US4] 为所有业务表创建RLS策略SQL脚本（统一使用app.current_tenant参数名） in migrations/034_rls_policies.sql

### 后端 租户管理 Service 层

- [ ] T119 [US4] 实现 TenantLifecycleService（创建+初始化5分钟+状态流转+7天申诉期+90天冷冻期） in platform/tenant/service/tenant_lifecycle_service.go
- [ ] T120 [US4] 实现 TenantQuotaService（配额校验+80%预警+100%限制+Redis原子计数器防并发超限） in platform/tenant/service/tenant_quota_service.go
- [ ] T121 [US4] 实现 TenantBrandService（品牌配置CRUD + NATS通知C端缓存刷新 + 30秒内生效） in platform/tenant/service/tenant_brand_service.go
- [ ] T122 [US4] 实现 TenantPaymentConfigService（支付渠道配置+AES-256-GCM加密+审核流程） in platform/tenant/service/tenant_payment_config_service.go
- [ ] T123 [US4] 实现租户域名管理（子域名/自定义域名CNAME + SSL证书自动申请 + 域名唯一性校验） in platform/tenant/service/tenant_domain_service.go
- [ ] T124 [US4] 实现租户审计日志（所有状态变更和关键配置变更记录） in platform/tenant/service/audit_log_service.go

### 后端 Handler 层

- [ ] T125 [US4] 实现 TenantHandler（POST/GET/PUT /tenants + POST /status + POST /renew） in platform/tenant/handler/tenant_handler.go
- [ ] T126 [US4] 实现 TenantQuotaHandler（GET/PUT /tenants/:id/quotas） in platform/tenant/handler/tenant_quota_handler.go
- [ ] T127 [US4] 实现 TenantBrandHandler（GET/PUT /tenants/:id/brand + 租户管理员接口） in platform/tenant/handler/tenant_brand_handler.go
- [ ] T128 [US4] 实现 TenantPaymentConfigHandler（GET/PUT /tenants/:id/payment-configs + POST /review） in platform/tenant/handler/tenant_payment_handler.go
- [ ] T129 [US4] 实现 TenantAuditLogHandler（GET /tenants/:id/audit-logs） in platform/tenant/handler/tenant_audit_handler.go

### 后端 Redis/Meilisearch租户隔离

- [ ] T130 [US4] 实现Redis Key前缀隔离（tenant:{id}:{entity}:{pk}） in platform/shared/cache/tenant_cache.go
- [ ] T131 [US4] 实现Meilisearch索引按租户分片（products_tenant_{tenant_id} + 自动附加tenant_id过滤） in platform/shared/search/tenant_search.go

### 后端 租户初始化

- [ ] T132 [US4] 实现租户初始化流程（创建Schema/shared模式 + Redis命名空间 + JWT密钥对 + 默认管理员账号 + 激活邮件） in platform/tenant/service/tenant_init_service.go

### 前端 后台管理页面

- [ ] T133 [P] [US4] 租户管理页（列表+创建多步骤表单+详情页+状态管理+配额图表+审计日志） in frontend/admin/views/tenant/TenantManagement.vue
- [ ] T134 [P] [US4] 资源配额页（已用量/总量进度条+历史趋势+手动调整） in frontend/admin/views/tenant/QuotaManagement.vue
- [ ] T135 [P] [US4] 品牌配置页（实时预览编辑器+Logo/主题色/Banner/推荐位/页脚/小程序主题） in frontend/admin/views/tenant/BrandConfig.vue
- [ ] T136 [P] [US4] 支付配置页（渠道列表+启用开关+参数表单+掩码输入+审核状态） in frontend/admin/views/tenant/PaymentConfig.vue

### 集成测试

- [ ] T137 [US4] RLS数据隔离集成测试（跨租户查询返回空+超级管理员绕过） in tests/integration/test_rls_isolation.go
- [ ] T138 [US4] 资源配额并发超限测试（Redis原子计数器正确性） in tests/integration/test_quota_concurrent.go

**Checkpoint**: 多租户管理完成，RLS隔离零泄露，品牌定制30秒内生效

---

## Phase 8: 营销增强 — Banner/推荐位/专题页 (US5)

**Goal**: 运营人员可配置首页Banner和推荐位，通过可视化编辑器创建专题活动页

**Independent Test**: 运营人员可通过可视化编辑器创建专题活动页，发布后生成H5链接和二维码

### 后端 Domain 层

- [ ] T139 [P] [US5] 创建 banner 领域模型和迁移（多位置：home_top/category/channel + 展示时间+排序） in services/marketing-service/internal/domain/banner.go 和 migrations/040_banner.sql
- [ ] T140 [P] [US5] 创建 campaign_page 领域模型和迁移（组件配置JSON + H5链接 + 二维码 + 定时发布/下线） in services/marketing-service/internal/domain/campaign_page.go 和 migrations/041_campaign_page.sql

### 后端 Service 层

- [ ] T141 [US5] 实现 BannerService（CRUD + 多位置配置 + 按展示时间和排序号返回active状态） in services/marketing-service/internal/service/banner_service.go
- [ ] T142 [US5] 实现 CampaignPageService（CRUD + 组件配置JSON存储 + 定时发布/下线 via Asynq + H5链接和二维码生成） in services/marketing-service/internal/service/campaign_page_service.go

### 后端 Handler 层

- [ ] T143 [US5] 实现 BannerHandler（POST/GET/PUT/DELETE /banners + PUT /sort） in services/marketing-service/internal/handler/banner_handler.go
- [ ] T144 [US5] 实现 CampaignPageHandler（POST/GET/PUT /campaign-pages + POST /publish + POST /offline + GET /preview） in services/marketing-service/internal/handler/campaign_page_handler.go
- [ ] T145 [US5] 实现C端公开接口（GET /public/banners + /public/recommendations + /public/campaign-pages/:slug） in services/marketing-service/internal/handler/public_handler.go

### 前端 后台管理页面

- [ ] T146 [P] [US5] Banner管理页（列表+创建/编辑表单+图片裁剪+展示时间+拖拽排序） in frontend/admin/views/marketing/BannerManagement.vue
- [ ] T147 [P] [US5] 推荐位管理页（列表+选择类型+关联目标内容+智能推荐算法配置） in frontend/admin/views/marketing/RecommendationManagement.vue
- [ ] T148 [US5] 专题活动页可视化编辑器（左侧组件面板+中间画布拖拽+右侧属性面板+实时预览+PC/移动端切换） in frontend/admin/views/marketing/CampaignPageEditor.vue
- [ ] T149 [US5] 专题活动页管理页（列表+发布/下线+H5链接+二维码） in frontend/admin/views/marketing/CampaignPageManagement.vue

### 前端 C端渲染

- [ ] T150 [US5] 专题活动页C端SSR渲染（遍历JSON组件数组动态渲染6种Vue组件） in frontend/web/pages/campaign/[slug].vue
- [ ] T151 [P] [US5] 专题页组件库（Banner组件/CouponClaim组件/ProductList组件/Countdown组件/Rules组件/Share组件） in frontend/web/components/campaign/

**Checkpoint**: 营销增强完成，Banner/推荐位/专题页可用

---

## Phase 9: 微信小程序邮轮适配 (US2)

**Goal**: 微信小程序邮轮搜索/详情/预订功能与Web端一致

**Independent Test**: 用户可在微信小程序中完成邮轮搜索→详情→预订全流程

- [ ] T152 [US2] 小程序邮轮搜索页（航线区域/出发港口/日期/行程天数/邮轮公司筛选） in frontend/miniprogram/pages/cruise/search.vue
- [ ] T153 [US2] 小程序航次详情页（Day-by-Day行程+舱房对比+选择入住人数） in frontend/miniprogram/pages/cruise/sailing-detail.vue
- [ ] T154 [US2] 小程序邮轮预订流程（选舱房→填出游人→附加服务→确认支付） in frontend/miniprogram/pages/cruise/booking.vue
- [ ] T155 [US2] 小程序值船指南和船票下载页 in frontend/miniprogram/pages/cruise/checkin.vue
- [ ] T156 [US2] 小程序与Web端API层统一（共享TypeScript类型定义和API客户端） in frontend/miniprogram/api/cruise.ts

**Checkpoint**: 小程序邮轮功能与Web端一致

---

## Phase 10: 微服务完整化（服务拆分部署）

**Goal**: 7个服务独立部署，通过Consul注册发现，Traefik路由，WinSW服务管理

**Independent Test**: 单服务重启不影响其他服务可用性，健康检查和路由自动生效

### 服务拆分

- [ ] T157 cruise-service独立部署（cmd/server/main.go + WinSW配置 + Consul注册 + Traefik路由 /api/v1/cruise/*） in services/cruise-service/cmd/server/main.go 和 infra/winsw/cruise-service.xml
- [ ] T158 marketing-service独立部署（cmd/server/main.go + WinSW配置 + Consul注册 + Traefik路由 /api/v1/marketing/* + /api/v1/analytics/*） in services/marketing-service/cmd/server/main.go 和 infra/winsw/marketing-service.xml
- [ ] T159 platform/tenant模块集成到API Gateway或独立部署（Traefik路由 /api/v1/platform/*） in platform/tenant/cmd/server/main.go 和 infra/winsw/tenant-service.xml
- [ ] T160 [P] user-service/product-service/order-service/payment-service WinSW配置更新 in infra/winsw/
- [ ] T161 [P] file-service增强（值船文档/船票上传处理） in services/file-service/internal/service/cruise_file_service.go

### 服务间通信

- [ ] T162 实现cruise-service与order-service的HTTP/gRPC集成（邮轮订单创建→主订单关联） in services/cruise-service/internal/client/order_client.go
- [ ] T163 实现cruise-service与payment-service的集成（定金+尾款模式） in services/cruise-service/internal/client/payment_client.go
- [ ] T164 实现NATS事件总线配置（cabin.assigned/ticket.uploaded/sales.updated等事件主题） in infra/nats/subjects.go

### 基础设施配置

- [ ] T165 [P] Consul服务发现配置（服务注册/健康检查/KV配置中心） in infra/consul/
- [ ] T166 [P] Traefik路由配置（按路径前缀路由到各服务 + SSL终结 + 限流） in infra/traefik/

**Checkpoint**: 7个服务独立部署完成，服务发现和路由正常

---

## Phase 11: 监控体系（Prometheus + Grafana + Jaeger + Loki）

**Goal**: 全链路监控覆盖所有7个服务，告警延迟<15秒

**Independent Test**: 监控仪表盘展示四层指标（基础设施/中间件/应用/业务），告警规则生效

- [ ] T167 [P] Prometheus配置（抓取各服务/metrics端点 + Windows Exporter系统指标） in infra/prometheus/prometheus.yml
- [ ] T168 [P] Grafana仪表盘配置（系统资源/QPS延迟错误率/订单量支付成功率退款率三类仪表盘） in infra/grafana/dashboards/
- [ ] T169 [P] Alertmanager告警规则配置（16项监控指标+P1/P2分级+电话/短信/钉钉通知） in infra/prometheus/alert_rules.yml
- [ ] T170 [P] Jaeger链路追踪部署（all-in-one模式 + OpenTelemetry SDK集成 + 1%头部采样） in infra/jaeger/
- [ ] T171 [P] Loki + Promtail日志聚合部署（结构化JSON日志采集 + Trace ID贯穿） in infra/loki/
- [ ] T172 各服务Prometheus指标暴露（/metrics端点 + RED方法：Rate/Errors/Duration） in services/*/internal/middleware/metrics.go
- [ ] T173 各服务OpenTelemetry追踪集成（Trace ID注入 + Span创建） in services/*/internal/middleware/tracing.go

**Checkpoint**: 全链路监控体系完成

---

## Phase 12: 等保三级正式测评准备

**Goal**: 所有安全控制符合等保三级要求，通过正式测评

**Independent Test**: 逐项验证安全控制清单，所有检查项通过

- [ ] T174 [P] TLS 1.3强制启用（Traefik配置 + HTTP→HTTPS重定向） in infra/traefik/tls.yml
- [ ] T175 [P] AES-256-GCM字段加密实现（敏感字段：身份证/护照/银行卡/API密钥） in platform/shared/encryption/aes_gcm.go
- [ ] T176 [P] JWT RS256签名配置（Access Token 15分钟 + Refresh Token 7天 + Redis黑名单） in platform/shared/auth/jwt.go
- [ ] T177 [P] RBAC三维权限实现（功能权限/数据权限/字段权限 + 超级管理员bypass_rls） in platform/shared/auth/rbac.go
- [ ] T178 [P] MFA认证实现（密码+短信/TOTP + 登录失败5次锁定15分钟） in platform/shared/auth/mfa.go
- [ ] T179 审计日志保留策略（ERROR/FATAL 180天 + INFO/WARN 30天 + 审计日志2年） in infra/loki/retention.yml
- [ ] T180 限流熔断配置（全局10K QPS + 单IP 100次/分钟 + 登录10次/分钟 + 熔断器） in platform/shared/middleware/ratelimit.go
- [ ] T181 [P] 安全事件日志（失败登录/权限提升/异常检测 → 永久保留） in platform/shared/audit/security_event.go
- [ ] T182 数据备份策略配置（日常pg_basebackup + WAL归档 + 按租户粒度恢复） in infra/backup/
- [ ] T183 等保三级自评检查清单（逐项验证+整改记录） in docs/security/compliance_checklist.md

**Checkpoint**: 等保三级安全控制全部就绪

---

## Phase 13: 性能压测与优化

**Goal**: 验证系统在日均1000单/峰值10000并发下的性能表现

**Independent Test**: k6压测脚本覆盖核心场景，P99延迟<1s，搜索<50ms

- [ ] T184 [P] k6压测脚本：邮轮搜索场景（100并发，P99<50ms） in tests/load/cruise_search.js
- [ ] T185 [P] k6压测脚本：邮轮预订场景（50并发，含库存预扣，P99<1s） in tests/load/cruise_booking.js
- [ ] T186 [P] k6压测脚本：数据分析看板查询（20并发，P99<2s） in tests/load/analytics_dashboard.js
- [ ] T187 [P] k6压测脚本：多租户RLS查询性能（100并发跨租户查询，P99<200ms） in tests/load/tenant_rls.js
- [ ] T188 数据库查询优化（EXPLAIN ANALYZE慢查询 + 索引优化 + 分区裁剪验证） in docs/performance/query_optimization.md
- [ ] T189 Redis缓存策略优化（热点数据TTL + 缓存穿透/击穿/雪崩防护） in platform/shared/cache/strategy.go
- [ ] T190 性能压测报告（压测结果+瓶颈分析+优化建议） in docs/performance/load_test_report.md

**Checkpoint**: 性能压测通过，系统满足性能目标

---

## Dependencies & Execution Order

### Phase Dependencies

| Phase | 依赖 | 说明 |
|-------|------|------|
| Phase 1: 邮轮基础数据 | 无 | 可立即开始 |
| Phase 2: 航次管理 | Phase 1 | 依赖邮轮公司和船只数据 |
| Phase 3: C端搜索与预订 | Phase 1 + Phase 2 | 依赖航次和库存数据 |
| Phase 4: 值船与船票 | Phase 1 | 依赖船只配置 |
| Phase 5: 退改规则 | Phase 2 | 依赖航次数据 |
| Phase 6: 数据分析 | Phase 3（部分） | 依赖订单数据积累 |
| Phase 7: 多租户 | Phase 1（RLS） | 可与邮轮并行，但RLS需贯穿所有服务 |
| Phase 8: 营销增强 | 无 | 可独立开发 |
| Phase 9: 小程序 | Phase 3 | 复用Web端API |
| Phase 10: 微服务化 | Phase 1-9 | 服务拆分最后执行 |
| Phase 11: 监控 | Phase 10 | 依赖服务独立部署 |
| Phase 12: 等保三级 | Phase 10 | 依赖完整系统 |
| Phase 13: 性能压测 | Phase 10 | 依赖完整系统 |

### User Story Dependencies

- **US1 (邮轮产品管理)**: Phase 1 → Phase 2 → Phase 4 基础部分
- **US2 (邮轮浏览与预订)**: Phase 3 → Phase 4 C端部分 → Phase 5 → Phase 9
- **US3 (数据分析)**: Phase 6（可与US1/US2并行开发，但数据积累依赖交易上线）
- **US4 (多租户)**: Phase 7（可与邮轮并行开发，RLS middleware贯穿所有服务）
- **US5 (营销增强)**: Phase 8（完全独立）

### Parallel Opportunities

```text
# 可并行的Phase：
Phase 1 (邮轮基础) ∥ Phase 7 (多租户RLS基础设施) ∥ Phase 8 (营销增强)
Phase 2 (航次管理) ∥ Phase 7 (租户管理Service/Handler)
Phase 3 (C端预订) ∥ Phase 6 (数据分析后端) ∥ Phase 7 (前端页面)
Phase 4 (值船) ∥ Phase 5 (退改规则) ∥ Phase 6 (前端看板)

# 同Phase内可并行的任务（标记[P]）：
Phase 1: T001-T005 Domain层并行，T009-T010 Repository并行，T022-T024/T026 前端并行
Phase 2: T027-T030 Domain层并行，T032-T033 Repository并行
Phase 3: T057-T059 前端并行，T064 小程序可与Web并行
Phase 6: T092-T093 Domain并行，T104-T107 前端看板并行
Phase 7: T111-T114 Domain并行，T133-T136 前端并行
Phase 8: T139-T140 Domain并行，T146-T147 前端并行，T151 组件库并行
```

---

## Implementation Strategy

### MVP First（邮轮业务线最小可用）

1. Phase 1: 邮轮基础数据管理 ✅
2. Phase 2: 航次管理 ✅
3. Phase 3: C端搜索与预订（核心交易闭环）✅
4. Phase 4: 值船与船票（邮轮特色功能）✅
5. **STOP and VALIDATE**: 邮轮业务线可独立上线

### Incremental Delivery

1. Phase 1-4 → 邮轮业务线MVP上线
2. Phase 5 + Phase 8 → 退改规则+营销增强
3. Phase 7 → 多租户管理
4. Phase 6 → 数据分析看板
5. Phase 9 → 小程序适配
6. Phase 10-13 → 微服务化+监控+等保+压测

### 并行团队策略

- **团队A**: Phase 1→2→3→4→5（邮轮业务线全链路）
- **团队B**: Phase 7（多租户管理，可与邮轮并行）
- **团队C**: Phase 6+8（数据分析+营销增强，可与邮轮并行）
- **团队D**: Phase 10→11→12→13（基础设施，最后执行）

---

## Notes

- [P] tasks = 不同文件，无依赖，可并行执行
- [Story] 标签将任务映射到具体用户故事
- 每个Phase可在检查点独立验证
- Constitution要求：所有API先定义OpenAPI规范再实现（已在contracts/完成）
- 所有业务表包含tenant_id字段（即使当前单租户，为多租户预留）
- 邮轮库存预扣使用Redis原子操作，30分钟超时自动释放
- 值船提醒三节点：即时（NATS事件）+ 30天/7天（Asynq延迟任务）
