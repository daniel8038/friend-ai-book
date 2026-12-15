/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{ts,tsx}'],
  theme: {
    extend: {
      /* 品牌色板：深墨底 + 温度光谱（FriendBook 核心视觉语言） */
      colors: {
        ink: {
          950: '#F3EFE8', // 页面底色（暖纸）
          900: '#E7E1D6', // 区块底色
          800: '#FFFFFF', // 卡片
          700: '#E4DDD2', // 边框/悬浮
          600: '#D3CBBE', // 强边框
        },
        fog: {
          900: '#1C1917', // 主文字
          700: '#44403C', // 次文字
          500: '#78716C', // 弱文字
          300: '#A8A29E', // 占位符
        },
        /* 温度光谱：夯→热→温→凉→拉 */
        temp: {
          hot: '#FF5C39',
          warm: '#FFA940',
          mild: '#F6C453',
          cool: '#63B3ED',
          cold: '#8A94A3',
        },
        brand: {
          400: '#C46A3A',
          500: '#B4532A',
          600: '#8F3E1D',
        },
      },
      fontFamily: {
        sans: [
          '"Noto Sans SC"',
          '-apple-system',
          'BlinkMacSystemFont',
          'PingFang SC',
          'Hiragino Sans GB',
          'Microsoft YaHei',
          'sans-serif',
        ],
        serif: ['"Noto Serif SC"', 'Songti SC', 'serif'],
      },
      boxShadow: {
        card: '0 1px 2px rgba(60,40,20,.04), 0 10px 28px rgba(60,40,20,.05)',
        glow: '0 8px 20px rgba(143,62,29,.18)',
      },
      animation: {
        'pulse-soft': 'pulseSoft 2.4s ease-in-out infinite',
        shimmer: 'shimmer 1.8s linear infinite',
      },
      keyframes: {
        pulseSoft: {
          '0%, 100%': { opacity: '1' },
          '50%': { opacity: '.45' },
        },
        shimmer: {
          '0%': { backgroundPosition: '-400px 0' },
          '100%': { backgroundPosition: '400px 0' },
        },
      },
    },
  },
  plugins: [],
}
