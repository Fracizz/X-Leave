import type { ThemeConfig } from 'antdv-next'
const UI_FONT_FAMILY = 'Arial, "PingFang SC", "Microsoft YaHei", "Noto Sans CJK SC", sans-serif'

// 小清新采用低饱和橄榄绿，导航、按钮和开关共用主题主色。
export const FRESH_PRIMARY_COLOR = '#74765B'
export const CLASSIC_PRIMARY_COLOR = '#1677FF'
// 小清新默认按钮描边：白底压在 #ECF2E7 / #EFF5E9 上时仍能看见边界。
export const FRESH_DEFAULT_BUTTON_BORDER = '#B5BFB3'

// 圆角按界面语义分层；业务样式通过 CSS Token 复用，避免各页继续散落裸数字。
export const standardRadiusTokens = {
  micro: 4,
  control: 6,
  subdata: 8,
  overlay: 8,
  surface: 12,
  feature: 16,
  login: 18,
  loginCompact: 16,
  loginControl: 8,
  pill: 999,
  circle: '50%',
} as const

// 组件尺寸只改变高度与留白；数据浮层继续使用独立的 8px 语义。
const controlRadiusTokens = {
  borderRadius: standardRadiusTokens.control,
  borderRadiusSM: standardRadiusTokens.control,
  borderRadiusLG: standardRadiusTokens.control,
}

// 保留高频操作的尺寸基线；光感、业务工作面圆角在 surface.less 中统一派生。
export const standardDesignTokens = {
  fontFamily: UI_FONT_FAMILY,
  fontSize: 14,
  fontSizeSM: 12,
  fontSizeLG: 16,
  fontSizeHeading1: 28,
  fontSizeHeading2: 24,
  fontSizeHeading3: 20,
  fontSizeHeading4: 16,
  fontSizeHeading5: 14,
  lineHeight: 22 / 14,
  borderRadius: standardRadiusTokens.control,
  borderRadiusLG: standardRadiusTokens.subdata,
  // 小号控件仍属于常规控件层；4px 仅保留给 inline code 等细分内容。
  borderRadiusSM: standardRadiusTokens.control,
  // 表单控件统一关闭外扩聚焦光圈，保留状态边框及独立键盘焦点提示。
  controlOutlineWidth: 0,
  controlHeight: 32,
  controlHeightSM: 28,
  controlHeightLG: 40,
} satisfies ThemeConfig['token']

export const standardDesignComponents = {
  Button: {
    ...controlRadiusTokens,
    primaryShadow: 'none',
    defaultShadow: 'none',
    dangerShadow: 'none',
    fontWeight: 500,
  },
  Input: { ...controlRadiusTokens },
  InputNumber: { ...controlRadiusTokens },
  Select: { ...controlRadiusTokens },
  DatePicker: { ...controlRadiusTokens },
  Radio: { ...controlRadiusTokens },
  // 分段底座与页面查询区共用弱背景，随配色和明暗模式一起切换。
  Segmented: {
    ...controlRadiusTokens,
    trackBg: 'var(--pro-layout-subtle, var(--pro-ant-color-fill-quaternary))',
  },
  Modal: { borderRadiusLG: standardRadiusTokens.surface },
  Card: {
    borderRadiusLG: standardRadiusTokens.surface,
    bodyPadding: 16,
    bodyPaddingSM: 12,
    headerPadding: 16,
    headerPaddingSM: 12,
    headerFontSize: 16,
    headerFontSizeSM: 14,
    headerHeight: 48,
    headerHeightSM: 40,
  },
  // 密度通过留白区分，紧凑表格也保留 14px 正文，避免技术字段难以辨认。
  Table: {
    cellFontSize: 14,
    cellFontSizeMD: 14,
    cellFontSizeSM: 14,
    cellPaddingBlock: 8,
    cellPaddingBlockMD: 6,
    cellPaddingBlockSM: 4,
    cellPaddingInline: 12,
    cellPaddingInlineMD: 12,
    cellPaddingInlineSM: 8,
    headerBorderRadius: standardRadiusTokens.subdata,
  },
  Form: { itemMarginBottom: 20, verticalLabelPadding: '0 0 8px' },
  Tabs: { titleFontSize: 14, horizontalItemGutter: 24 },
} satisfies ThemeConfig['components']
