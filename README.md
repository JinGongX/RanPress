<p align="center">
&#x20; <img src="docs/images/appicon.png" width="100" height="100" alt="RanPress Logo" />
</p>

<h1 align="center">RanPress</h1>

<p align="center">   <strong>Markdown to WeChat Official Account Formatter</strong> </p>

<p align="center">   <a href="[https://github.com/JinGongX/RanPress/blob/main/LICENSE](https://github.com/JinGongX/RanPress/blob/main/LICENSE)">    
<img alt="License" src="https://img.shields.io/badge/license-MIT-blue.svg"/>   </a>   
<a href="[https://github.com/JinGongX/RanPress/releases](https://github.com/JinGongX/RanPress/releases)">     
<img alt="Version" src="https://img.shields.io/github/v/release/JinGongX/RanPress?style=flat-square&color=orange" />   </a>   <a href="https://github.com/JinGongX/RanPress/releases">    
 <img alt="Downloads" src="https://img.shields.io/github/downloads/JinGongX/RanPress/total?style=flat-square&color=brightgreen" />   </a>   <a href="[https://visitorbadge.io/status?path=https%3A%2F%2Fgithub.com%2FJinGongX%2FRanPress](https://visitorbadge.io/status?path=https%3A%2F%2Fgithub.com%2FJinGongX%2FRanPress)">   
   <img alt="Visitors" src="https://api.visitorbadge.io/api/visitors?path=https%3A%2F%2Fgithub.com%2FJinGongX%2FRanPress&countColor=%23263759&style=flat-square" />   </a> </p>

<p align="center">   <a href="https://github.com/JinGongX/RanPress/releases">    
 <img alt="Download" src="https://img.shields.io/badge/Download-Latest%20Release-blue?style=flat-square&logo=github" />   </a>   </p>

<p align="center">
&#x20; <a href="#简体中文">简体中文</a>
&#x20; ｜&#x20;
&#x20; <a href="#english">English</a>
</p>

---

## 简体中文

### 🎯 项目介绍

**RanPress** 是一款基于 Wails 3 + Go + Vue 3 开发的 Markdown 微信公众号排版工具。

专注于 Markdown 写作与微信公众号排版，让你无需反复调整格式，即可将 Markdown 内容快速转换为精美的公众号文章。

**主要功能：**

- 📝 **Markdown 编辑**：支持常用语法、实时预览和本地图片管理。
- 🎨 **公众号排版**：多种文章主题，一键转换为微信公众号兼容 HTML。
- 💻 **代码块美化**：支持 macOS、GitHub、VS Code 等代码块风格。
- 🖼 **图片管理**：支持本地图片上传、插入与预览。
- 👀 **多模式预览**：支持移动端和宽屏阅读效果预览。
- ⚡ **便捷体验**：一键复制排版内容，支持应用内检查更新。

### 📸 界面展示

<p align="center">
&#x20; <img src="docs/images/preview.png" width="90%" alt="RanPress Preview" />
</p>
<p align="center">
  <img src="docs/images/image_dark_zh.png" width="90%" />
</p>
<p align="center">
  <img src="docs/images/setting_zh.png" width="340" />
  <img src="docs/images/image_update.png" width="340" />
</p>

### 🛠 技术栈

| 技术           | 说明     |
| ------------ | ------ |
| Wails 3      | 桌面应用框架 |
| Go           | 后端开发   |
| Vue 3        | 前端框架   |
| TypeScript   | 类型支持   |
| Tailwind CSS | UI 样式  |
| Vite         | 前端构建工具 |

### 📦 下载体验

前往 GitHub Releases 下载最新版本：

<p align="center">
&#x20; <a href="https://github.com/JinGongX/RanPress/releases">
&#x20;   <img src="https://img.shields.io/badge/Download-RanPress-blue?style=for-the-badge&logo=github" alt="Download RanPress" />
&#x20; </a>
</p>

根据你的操作系统选择对应安装包。

[查看所有 Releases](https://github.com/JinGongX/RanPress/releases)

### 🚀 本地开发

#### 环境要求

- Go
- Node.js
- Wails 3

#### 1. 克隆项目

```bash
wails3 init -n RanPress -t https://github.com/JinGongX/RanPress

cd RanPress
```

#### 2. 安装前端依赖

```bash
cd frontend
npm install
```

#### 3. 启动开发环境

```bash
wails3 dev
```

#### 4. 构建应用

```bash
wails3 build
```

### 🗺 Roadmap

- [x] Markdown 编辑与实时预览
- [x] 微信公众号 HTML 排版
- [x] 多种文章主题
- [x] 代码块样式美化
- [x] 本地图片管理
- [x] 移动端与宽屏预览
- [x] 应用内检查更新
- [ ] 更多排版主题
- [ ] 更多编辑体验优化

### 🤝 参与贡献

欢迎提交 Issue 和 Pull Request，一起完善 RanPress。

如果你有问题或功能建议，欢迎通过 [Issues](https://github.com/JinGongX/RanPress/issues) 反馈。

### 📜 许可证

本项目采用 [MIT License](LICENSE) 开源协议。

---

## English

### 🎯 Introduction

**RanPress** is a Markdown formatter for WeChat Official Accounts, built with Wails 3, Go, and Vue 3.

It streamlines the writing and publishing workflow by transforming Markdown content into beautifully formatted WeChat articles.

**Key Features:**

- 📝 **Markdown Editor**: Common Markdown syntax, live preview, and local image management.
- 🎨 **WeChat Formatting**: Multiple themes and one-click HTML conversion.
- 💻 **Code Block Styling**: macOS, GitHub, VS Code, and more.
- 🖼 **Image Management**: Upload, insert, and preview local images.
- 👀 **Responsive Preview**: Preview content in mobile and wide-screen layouts.
- ⚡ **Easy Workflow**: One-click copy and built-in application updates.

### 📸 Screenshots

<p align="center">
&#x20; <img src="docs/images/preview.png" width="90%" alt="RanPress Preview" />
</p>
<p align="center">
  <img src="docs/images/image_dark_en.png" width="90%" />
</p>
<p align="center">
  <img src="docs/images/setting_en.png" width="340" />
  <img src="docs/images/image_update.png" width="340" />
</p>


### 🛠 Tech Stack

| Technology   | Description                   |
| ------------ | ----------------------------- |
| Wails 3      | Desktop application framework |
| Go           | Backend                       |
| Vue 3        | Frontend framework            |
| TypeScript   | Type safety                   |
| Tailwind CSS | UI styling                    |
| Vite         | Frontend tooling              |

### 📦 Download

Download the latest version from GitHub Releases:

<p align="center">
&#x20; <a href="https://github.com/JinGongX/RanPress/releases">
&#x20;   <img src="https://img.shields.io/badge/Download-RanPress-blue?style=for-the-badge&logo=github" alt="Download RanPress" />
&#x20; </a>
</p>

Choose the appropriate package for your operating system.

[View All Releases](https://github.com/JinGongX/RanPress/releases)

### 🚀 Development

#### Prerequisites

- Go
- Node.js
- Wails 3

#### 1. Create a project

```bash
wails3 init -n RanPress -t https://github.com/JinGongX/RanPress

cd RanPress
```

#### 2. Install dependencies

```bash
cd frontend
npm install
```

#### 3. Start development

```bash
wails3 dev
```

#### 4. Build the application

```bash
wails3 build
```

### 🗺 Roadmap

- [x] Markdown editor and live preview
- [x] WeChat HTML formatting
- [x] Multiple formatting themes
- [x] Code block styling
- [x] Local image management
- [x] Mobile and wide-screen preview
- [x] Built-in application updater
- [ ] More formatting themes
- [ ] Further editing improvements

### 🤝 Contributing

Contributions, issues, and feature requests are welcome!

Feel free to open an [Issue](https://github.com/JinGongX/RanPress/issues) or submit a Pull Request.

### 📜 License

This project is licensed under the [MIT License](LICENSE).
