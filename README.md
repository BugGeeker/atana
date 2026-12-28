# Atana 影片管理系统

Atana 是一个自托管的影片媒体库管理系统，提供影片扫描导入、元数据刮削、字幕下载、在线播放、AI/在线翻译、多存储对接与多用户媒体库权限管理。后端使用 Go + Hertz，前端使用 Vue 3 + TypeScript，默认内置 SQLite 与内存队列，开箱即可运行；也支持 MySQL、Redis 与 asynq 队列的生产部署。

## 功能特性

- **存储位置**：本地存储、SMB / NAS、OpenList、Alist、阿里云盘、115 网盘、光鸭云盘，支持连通性测试与目录浏览。
- **媒体库与影片管理**：多媒体库、目录扫描导入（支持常见视频格式及 `.strm` 文件）、JAV 番号识别、完整元数据字段（片名、原始片名、番号、封面、背景图、LOGO、简介、评分、上映日期、国家、类型、分级、演员、刮削来源等）。`code` 字段仅用于 JAV 影片的番号（如 `SSIS-123`、`FC2-PPV-1234567`），普通电影与电视剧不生成、不需要填写。
- **元数据刮削**：TheMovieDB、TheTvDB、自定义 Stash CommunityScrapers YAML 刮削源，支持在线刮削并写回影片；新入库影片会从文件名解析片名与年份并自动异步刮削，仅在标题与年份可靠匹配时应用结果，不默认采用搜索结果第一条。
- **合集**：刮削到 TheMovieDB 的 `belongs_to_collection` 等信息后，自动将属于同一合集的影片归入同一合集，并在“合集”页面统一浏览；管理员可在合集页面对已刮削的影片执行“同步已有影片”以补全合集归类。
- **字幕下载与显示**：Thunder（迅雷字幕）、Subtitle Cat、自定义字幕源，支持在线搜索、下载、SRT 自动转 VTT，并在播放器中加载字幕。
- **视频播放**：原视频 Range 流式播放（支持拖动进度条）、ffmpeg 转码播放（碎片化 MP4 流）、字幕轨道显示。
- **翻译**：支持翻译片名、简介与分类名，内置 Google、微软、百度、有道以及兼容 OpenAI 协议的 AI 翻译。
- **演员与分类管理**：演员头像/中文名/原名/角色/职务维护；分类原始名、显示名、可见性开关与批量翻译。
- **多用户与权限**：管理员 / 普通用户角色，普通用户按媒体库授权，管理接口仅管理员可操作。
- **界面**：参考 fnLib 的深色主题样式，圆角卡片、胶囊按钮、侧边栏、顶部搜索栏、原生 `<dialog>` 弹窗、图标 sprite 与响应式布局。

## 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go 1.26、Hertz、GORM、MySQL / SQLite、Redis、asynq、JWT、bcrypt、YAML、htmlquery、go-smb2 |
| 前端 | Vue 3、TypeScript、Vue Router、Pinia、Axios、SCSS、Vite、Prettier |
| 部署 | Docker / Docker Compose、Windows PowerShell 脚本、飞牛OS / 群晖 NAS |

## 项目结构

```text
atana/
├── backend/                 # Go 后端服务
│   ├── main.go              # 入口：配置、数据库、缓存队列、路由与静态托管
│   ├── Dockerfile           # 多阶段构建：前端构建 + 后端编译 + 运行时
│   └── internal/
│       ├── api/             # REST 接口、认证、影片、资源、扫描
│       ├── auth/            # 密码哈希与 JWT
│       ├── cache/           # Redis / 内存缓存
│       ├── config/          # 环境变量配置
│       ├── model/           # GORM 数据模型
│       ├── providers/       # 存储、刮削、字幕、翻译适配器
│       ├── queue/           # asynq / 内存任务队列
│       └── store/           # 数据库连接与迁移
├── frontend/                # Vue 3 前端
│   ├── public/              # 静态资源（favicon 等）
│   └── src/
│       ├── components/      # 布局、卡片、弹窗、播放器等公共组件
│       ├── pages/           # 页面
│       ├── router/          # 路由与权限守卫
│       ├── services/        # Axios 实例与 API 封装
│       ├── stores/          # Pinia 状态
│       ├── styles/          # fnLib 风格样式系统
│       ├── types/           # TypeScript 类型
│       └── utils/           # 格式化与表单字段配置
├── scripts/
│   ├── build-windows.ps1    # Windows 一键构建前端与后端
│   ├── run-windows.ps1      # Windows 启动脚本
│   └── deploy-nas.sh        # 飞牛OS / 群晖等 NAS 环境 Compose 部署
├── docker-compose.yml       # MySQL + Redis + Atana
├── .env.example             # Compose 环境变量示例
└── atana.md                 # 需求说明
```

## 快速开始

### 环境要求

- Go 1.26 及以上
- Node.js 22 及以上、npm
- 可选：ffmpeg（转码播放需要，运行时通过 `ATANA_FFMPEG` 指定路径，默认 `ffmpeg`）
- 可选：MySQL 8、Redis（未配置时自动使用本地 SQLite 与内存缓存/队列）

### 1. 启动后端

```bash
cd backend
go run .
```

- 默认监听 `:8888`
- 首次启动会自动迁移表结构；首次访问页面时需初始化管理员账号（SQLite 位于 `backend/data/atana.db`）
- 后端会托管 `./dist` 下的前端构建产物；若尚未构建前端，可先使用前端开发服务器访问

### 2. 启动前端开发服务器

```bash
cd frontend
npm install
npm run dev
```

访问 `http://localhost:5173`，`/api` 请求由 Vite 代理到 `http://127.0.0.1:8888`。

### 3. 构建前端并由后端托管

```bash
cd frontend
npm run build
```

将生成的 `frontend/dist` 复制为 `backend/dist` 后，直接访问 `http://127.0.0.1:8888` 即可使用单进程服务。Windows 可使用 `scripts/build-windows.ps1` 自动完成构建与合并。

### 初始化管理员

系统不内置任何演示账号与演示数据。空数据库首次访问页面时，登录页会自动进入“初始化管理员账号”流程，创建首个管理员并自动登录；初始化完成后可在“用户管理”中继续创建普通用户。

> 初始化完成后请妥善保管管理员密码，并更换 `ATANA_JWT_SECRET`。

## 配置说明

后端通过环境变量配置，详见 [backend/internal/config/config.go](backend/internal/config/config.go)：

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `ATANA_ADDR` | `:8888` | HTTP 监听地址 |
| `ATANA_MYSQL_DSN` | 空 | MySQL DSN，例如 `atana:atana123@tcp(127.0.0.1:3306)/atana?charset=utf8mb4&parseTime=True&loc=Local`；为空时使用 SQLite |
| `ATANA_SQLITE_PATH` | `<data>/atana.db` | SQLite 数据库文件路径 |
| `ATANA_REDIS_ADDR` | 空 | Redis 地址，例如 `127.0.0.1:6379`；为空时使用内存缓存与内存队列 |
| `ATANA_REDIS_PASSWORD` | 空 | Redis 密码 |
| `ATANA_REDIS_DB` | `0` | Redis 数据库编号 |
| `ATANA_JWT_SECRET` | `atana-dev-secret-change-me` | JWT 签名密钥 |
| `ATANA_DATA_DIR` | `data` | 数据目录（数据库、媒体、字幕、临时文件） |
| `ATANA_STATIC_DIR` | `./dist` | 前端构建产物目录 |
| `ATANA_SCRAPERS_DIR` | `./scrapers` | Stash CommunityScrapers YAML 刮削器目录 |
| `ATANA_FFMPEG` | `ffmpeg` | ffmpeg 可执行文件路径 |

## 使用说明

### 存储位置

在“存储位置”页面添加并启用存储后，可在“媒体库”中绑定，扫描时递归识别视频文件并提取片名、年份；仅当文件名符合 JAV 番号格式（如 `SSIS-123`、`FC2-PPV-1234567`、`259LUXU-1234`）时才写入 `code`（番号），普通电影与电视剧的 `code` 保持为空。各类型主要配置项：

| 类型 | `type` | 主要配置项（`config`） |
| --- | --- | --- |
| 本地存储 | `local` | `root` 根目录 |
| SMB / NAS | `smb` | `host`、`port`、`share`、`root`、`username`、`password`、`domain` |
| OpenList | `openlist` | `base_url`、`token`、`root` |
| Alist | `alist` | `base_url`、`token`、`root` |
| 阿里云盘 | `aliyun` | `access_token`、`drive_id`、`base_url` |
| 115 网盘 | `115` | `cookie`、`cid`、`base_url` |
| 光鸭云盘 | `guangya` | `base_url`、`token`、`root_id` |

媒体库扫描支持常见视频格式（`mp4`、`mkv`、`avi`、`mov`、`ts`、`m2ts`、`wmv`、`flv`、`rmvb`、`webm`、`m4v`、`mpg`）以及 `.strm` 文件。`.strm` 文件中首个非空行作为媒体目标，支持：

- `http://` 或 `https://` 媒体地址（播放时由后端代理转发并支持 Range 拖动，转码时交给 ffmpeg 读取）
- 本机可访问的绝对路径（如 `D:\media\movie.mp4`、`/mnt/media/movie.mp4`）
- 相对 `.strm` 所在目录的存储内路径（如 `./movie.mp4`、`../movie.mp4`）
- 以 `/` 开头的存储根目录路径

### 元数据刮削

| 类型 | `type` | 配置项 |
| --- | --- | --- |
| TheMovieDB | `tmdb` | `api_key`、`access_token`（可选）、`base_url`（默认 `https://api.tmdb.org/3`）、`language` |
| TheTvDB | `tvdb` | `api_key`、`base_url`、`language` |
| Stash CommunityScrapers | `stash` | `scraper_dir`、`scraper`（YAML 中的 `name`，留空取第一个）、`base_url`、`yaml`（内联 YAML） |

> TheMovieDB 默认接口地址为 `https://api.tmdb.org/3`。`api.themoviedb.org` 在部分网络下会被 DNS 污染导致 TLS 握手失败（`EOF`），若旧配置仍使用该地址，请求失败时会自动回退到 `https://api.tmdb.org/3`，也可在刮削源中手动修改 `base_url`。

Stash 刮削器支持 `sceneByName` / `sceneByFragment` / `sceneByURL` 中的 `scrapeXPath` 动作，`query` 中可使用 `{filename}`、`{title}`、`{code}`、`{url}` 占位符；支持 `xPathScrapers.<name>.scene` 下的 `Title`、`Details`、`Date`、`Image`、`Backdrop`、`Logo`、`Rating`、`Country`、`URL`、`Tags.Name`、`Performers.Name` / `Performers.Image`、`Director.Name` 字段。示例：

```yaml
name: ExampleScraper
sceneByName:
  - action: scrapeXPath
    query:
      - https://example.com/search?q={title}
    scraper: example
xPathScrapers:
  example:
    scene:
      Title: //h1[@class="title"]
      Details: //div[@class="desc"]
      Date: //span[@class="date"]
      Image: //img[@class="cover"]/@src
      Rating: //span[@class="rating"]
      Tags:
        Name: //ul[@class="tags"]/li
      Performers:
        Name: //ul[@class="cast"]/li
```

刮削采用“先搜索、后应用”的流程：在影片详情中点击“刮削”后先搜索，界面会展示候选结果（封面、标题、原名、年份、评分、简介），由用户选择合适的条目后再抓取完整详情并应用。TheMovieDB、TheTvDB 支持多结果选择，Stash YAML 刮削器按配置返回匹配项。刮削得到的标签会优先匹配已有分类的原始名或显示名，避免产生重复分类。TheMovieDB 刮削还会读取 `belongs_to_collection`，自动将同一合集下的多部影片归入同一合集。

扫描媒体库导入新影片时，会自动从文件名解析片名、年份（同时清理 `1080p`、`2160p`、`BluRay`、`x264` 等发布标记），并异步使用默认/媒体库刮削源刮削。自动刮削会按规范化后的标题（含原始标题）完全一致且年份不冲突来挑选候选，例如 `飞驰人生 (2019)` 只会匹配 2019 年的《飞驰人生》，不会误用《飞驰人生3》的结果；找不到可靠匹配时保持未刮削状态，可在详情中手动搜索选择。

### 字幕源

| 类型 | `type` | 配置项 |
| --- | --- | --- |
| Thunder 迅雷字幕 | `thunder` | `base_url`（可选） |
| Subtitle Cat | `subtitlecat` | `base_url` |
| 自定义字幕源 | `custom` | `search_url`（搜索地址模板，支持 `{query}`、`{language}`）、`api_key`（可选，作为 Bearer Token 发送） |

自定义字幕源需要返回 JSON 数组，或形如 `{ "items": [...] }` 的对象，每项包含 `title`、`language`、`format`、`url`、`score`：

```json
{
  "items": [
    {
      "title": "示例影片中文字幕",
      "language": "zh",
      "format": "srt",
      "url": "https://example.com/subtitle.srt",
      "score": 99
    }
  ]
}
```

下载的字幕会保存到数据目录的 `subtitles/` 下，播放时按 VTT 格式加载。

### 翻译服务

| 类型 | `type` | 配置项 |
| --- | --- | --- |
| Google 翻译 | `google` | `base_url`（可选） |
| 微软翻译 | `microsoft` | `api_key`、`region`、`endpoint`（可选） |
| 百度翻译 | `baidu` | `app_id`、`secret_key`、`base_url`（可选） |
| 有道翻译 | `youdao` | `app_key`、`app_secret`、`base_url`（可选） |
| AI 翻译（OpenAI 兼容） | `ai` | `base_url`、`api_key`、`model` |

翻译依赖外部服务网络与有效密钥，可在“翻译服务”页面使用“快速翻译测试”验证。

### 视频播放

- 原视频：`GET /api/movies/:id/stream`，支持 HTTP Range 请求，可拖动进度条。
- 转码播放：`GET /api/movies/:id/stream?mode=transcode`，通过 ffmpeg 转为碎片化 MP4 流；本地文件直接读取，远端存储会先落盘到数据目录的 `tmp/` 后再转码。
- 字幕文件：`GET /api/subtitles/:id/file?format=vtt`。

以上媒体地址均支持通过 `?token=<JWT>` 鉴权，方便 `<video>`、`<track>` 等标签直接加载。

## 部署

### Docker

```bash
cp .env.example .env
# 按需修改 .env 中的端口、MySQL 密码与 JWT 密钥
docker compose up -d --build
```

- 包含 `mysql:8.4`、`redis:7-alpine` 与 `atana` 三个服务
- `atana` 镜像为多阶段构建：Node 22 构建前端 → Go 1.26 编译后端 → Alpine 运行（内置 ffmpeg、ca-certificates、tzdata）
- 数据目录 `./data` 挂载到容器 `/app/data`，刮削器目录 `./scrapers` 挂载到 `/app/scrapers`
- 默认访问 `http://<服务器地址>:8888`

### Windows

```powershell
powershell -ExecutionPolicy Bypass -File scripts\build-windows.ps1
powershell -ExecutionPolicy Bypass -File scripts\run-windows.ps1
```

- 构建脚本会依次安装前端依赖、执行 `npm run build`、编译 `atana.exe`，并在 `release/` 下生成包含 `atana.exe`、`dist/`、`data/`、`scrapers/` 的发布目录
- 运行脚本支持 `-Port 8888` 指定监听端口，默认使用 `release/` 目录；未安装 Go / Node 的机器可直接复制整个 `release/` 目录运行
- 转码播放需系统已安装 ffmpeg，或通过 `ATANA_FFMPEG` 指定 `ffmpeg.exe` 路径

### 飞牛OS / 群晖 NAS

脚本方式（SSH）：

```bash
# 飞牛OS 示例目录：/vol1/1000/docker/atana
# 群晖 DSM 示例目录：/volume1/docker/atana
bash scripts/deploy-nas.sh
```

脚本会自动从 `.env.example` 生成 `.env`、创建 `data/media` 与 `scrapers` 目录，并执行 `docker compose up -d --build`（无 `docker compose` 时回退到 `docker-compose`）。

图形界面方式：

- 飞牛OS：在“Docker → Compose”中新建项目，选择本仓库目录作为项目路径，使用仓库内的 `docker-compose.yml`
- 群晖 DSM：在“Container Manager → 项目”中新增项目，路径选择本仓库目录，来源选择“使用现有 docker-compose.yml”，按需在环境变量中覆盖 `.env` 配置

将已有媒体放入 `data/media/`，或在页面中添加本地/SMB 等存储位置并配置媒体库后执行扫描即可。NAS 需要可访问 Docker Hub 的网络环境，建议使用 x86_64 设备。

## API 概览

- 基础路径：`/api`
- 认证方式：登录获取 JWT，请求头携带 `Authorization: Bearer <token>`；媒体流与字幕文件额外支持 `?token=<token>`
- 公开接口：`GET /api/health`、`GET /api/auth/setup-status`、`POST /api/auth/setup`、`POST /api/auth/login`、`POST /api/auth/register`
- 错误响应：`{ "error": "错误信息" }`
- 分页响应：`{ "items": [], "total": 0, "page": 1, "page_size": 24 }`

| 分组 | 主要接口 |
| --- | --- |
| 认证 | `GET /api/auth/setup-status`、`POST /api/auth/setup`、`POST /api/auth/login`、`POST /api/auth/register`、`GET /api/auth/me` |
| 概览 | `GET /api/stats`、`GET /api/meta/types` |
| 影片 | `GET /api/movies`、`GET/PUT/DELETE /api/movies/:id`、`POST /api/movies/:id/scrape`、`POST /api/movies/:id/translate`、`GET /api/movies/:id/stream`（影片仅通过媒体库扫描自动入库） |
| 字幕 | `GET /api/movies/:id/subtitles`、`POST /api/movies/:id/subtitles/search`、`POST /api/movies/:id/subtitles/download`、`DELETE /api/subtitles/:id`、`GET /api/subtitles/:id/file` |
| 合集 | `GET /api/collections`、`GET /api/collections/:id`、`POST /api/collections/sync`（影片仅通过刮削合集元数据自动归类） |
| 演员 / 分类 | `/api/actors`、`/api/categories`（含 `POST /api/categories/translate`） |
| 媒体库 | `GET/POST /api/libraries`、`PUT/DELETE /api/libraries/:id`、`POST /api/libraries/:id/scan`、`GET /api/libraries/:id/scan/status`、`GET /api/libraries/:id/files` |
| 存储 | `GET/POST /api/storages`、`PUT/DELETE /api/storages/:id`、`POST /api/storages/:id/test`、`GET /api/storages/:id/files` |
| 刮削源 | `GET/POST /api/scrape-sources`、`PUT/DELETE /api/scrape-sources/:id`、`POST /api/scrape-sources/:id/test` |
| 字幕源 | `GET/POST /api/subtitle-sources`、`PUT/DELETE /api/subtitle-sources/:id`、`POST /api/subtitle-sources/:id/test` |
| 翻译服务 | `GET/POST /api/translate-providers`、`PUT/DELETE /api/translate-providers/:id`、`POST /api/translate-providers/:id/test`、`POST /api/translate` |
| 用户 | `GET/POST /api/users`、`PUT/DELETE /api/users/:id`（含媒体库权限分配） |

## 安全提示

- 初始化管理员时请使用强密码，并在首次部署后更换 `ATANA_JWT_SECRET`
- 务必修改 `ATANA_JWT_SECRET` 以及 `.env` 中的 MySQL 密码，不要将 `.env` 提交到版本库
- 刮削、字幕、翻译服务的 API Key 等敏感配置保存在数据库中，请妥善保护 `data/` 目录与数据库
- 如需暴露到公网，请在前面增加 HTTPS 反向代理并限制管理接口访问
- 刮削、字幕、翻译功能依赖对应外部服务的可达性与有效凭据

## 参考与致谢

- 存储实现思路参考 [MoviePilot](https://github.com/jxxghp/MoviePilot)
- 自定义刮削兼容 [Stash CommunityScrapers](https://github.com/stashapp/CommunityScrapers)
- 字幕下载思路参考 [Emby.Subtitle.ThunderCat](https://github.com/drunkleee/Emby.Subtitle.ThunderCat)
- 前端视觉风格参考 fnLib 媒体库界面
