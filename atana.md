# 系统名称：Atana

# 技术栈
- ## 后端
    Go+Hertz+MySQL+Redis+MQ
- ## 前端
    Vue3+TypeScript+Pinia+Axios+Pritter+scss
    提取公共组件和样式


# 功能：
- ## 存储位置
    参考MoviePilot(https://github.com/jxxghp/MoviePilot)的存储实现
    - 本地存储
    - 阿里云盘
    - 115网盘
    - 光鸭云盘
    - OpenList
    - Alist
    - SMB
- ## 元数据刮削
    - TheMovieDB
    - TheTvDB
    - 自定义刮削源，兼容Stash CommunityScrapers (github: https://github.com/stashapp/CommunityScrapers/)
- ## 字幕下载
    参考ThunderCat中字幕下载的实现(github: https://github.com/drunkleee/Emby.Subtitle.ThunderCat/)
    - Thunder
    - Subtitle Cat
    - 自定义字幕源
- ## 视频播放
    - 原视频播放
    - 转码播放
    - 字幕显示
- ## 数据
    - 媒体库
    - 影片
        - 片名
        - 原始片名
        - 影片代码（如JAV番号）
        - 封面
        - 背景图
        - LOGO
        - 简介
        - 评分
        - 上映日期
        - 国家
        - 类型
        - 分级
        - 演员
        - 刮削源
        - 刮削源ID
        - 刮削源网址
    - 演员
        - 头像
        - 中文名
        - 原名
        - 饰演角色
        - 职务（导演/演员/编剧等）
    - 分类
        - 原始分类名
        - 显示分类名
        - 是否显示
- ## 多用户
    - 用户媒体库权限
- ## 翻译
    支持翻译片名、简介、分类名
    - Google翻译
    - 微软翻译
    - 百度翻译
    - 有道翻译
    - AI翻译，兼容OpenAI协议

# 部署：
- ## Docker
- ## Windows
- ## 飞牛OS
- ## 群晖NAS