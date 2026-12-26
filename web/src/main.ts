import { createApp } from 'vue'
import 'dayjs/locale/zh-cn'
import dayjs from 'dayjs'
import App from './App.vue'
import './style.css'
dayjs.locale('zh-cn')
createApp(App).mount('#app')
