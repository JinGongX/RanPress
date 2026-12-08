package services

import (
	"runtime"
)

type SystemInfo struct{}

func NewSystemInfo() *SystemInfo {
	return &SystemInfo{}
}

func (s *SystemInfo) GetOS() string {
	return runtime.GOOS // 返回 "darwin" / "windows" / "linux"
}

// 根据系统初始化默认热键
func OSinithotkeys() string {
	var sqlhotkeys = `
			INSERT  OR IGNORE  INTO hotkeys (keycode, modifiers, description, target)
			VALUES  
				(77, 1, '打开主窗口快捷键 ', '1'); `
	//(80, 1, '剪贴板窗口快捷键', '1'),
	if runtime.GOOS == "darwin" {
		sqlhotkeys = `
			INSERT  OR IGNORE  INTO hotkeys (keycode, modifiers, description, target)
			VALUES 
				(46, 768, '打开主窗口快捷键 ', '1'); `
		//(34, 768, '剪贴板窗口快捷键', '1'),
	}
	return sqlhotkeys
}

// 根据系统初始化默认配置项
func OSinitAppConfig() string {
	var sqlConfig = `
			INSERT OR IGNORE  INTO appconfig (key, type, value, description)
			VALUES  ('language', 'system', 'zh', '应用语言，支持 zh/en');`
	//('theme', 'string', 'auto', '应用主题，支持 light/dark/auto'),
	return sqlConfig
}
