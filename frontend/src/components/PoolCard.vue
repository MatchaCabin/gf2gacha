<script setup lang="ts">
import {model} from "../../wailsjs/go/models";
import {use} from 'echarts/core';
import {PieChart} from 'echarts/charts';
import {LegendComponent, TitleComponent, TooltipComponent} from 'echarts/components';
import {CanvasRenderer} from 'echarts/renderers';
import VChart from 'vue-echarts';
import {ref} from "vue";
import {Share} from "@element-plus/icons-vue";
import html2canvas from "html2canvas-pro";
import {ElMessage} from "element-plus";
import {useLayoutStore} from "../stores/layout.ts";
import Pool = model.Pool;

use([PieChart, TitleComponent, TooltipComponent, LegendComponent, CanvasRenderer]);

const props = defineProps<{ pool: Pool }>()
const title = (): string => {
  switch (props.pool.poolType) {
    case 1:
      return '常驻池'
    case 3:
      return '角色池'
    case 4:
      return '武器池'
    case 5:
      return '新手池'
    case 6:
      return '自选角色池'
    case 7:
      return '自选武器池'
    case 8:
      return '神秘箱'
    case 9:
      return '皮肤池'
    default:
      return `未知PoolType: ${props.pool.poolType}`
  }
}
// const tagType = ['primary', 'success', 'warning', 'danger']

// 只有限定池和自选池区分Up和常驻，其他卡池不显示平均出Up抽数和歪率
const hasUp = [3, 4, 6, 7].includes(props.pool.poolType)

// 五星抽数对应的标签颜色阈值，依次为绿、蓝、黄的上限，超过则为红
// 以综合概率1.89%的角色池为基准，概率不同的卡池按平均出金抽数之比缩放
const getTagThreshold = () => {
  switch (props.pool.poolType) {
    case 4:
    case 7:
      // 综合概率2.18%，70抽保底
      return [35, 50, 55]
    case 8:
      // 综合概率0.28%，无保底
      return [270, 405, 440]
    case 9:
      // 综合概率1.18%，100抽保底，需保证红色落在保底以内
      return [65, 90, 95]
    default:
      return [40, 60, 65]
  }
}
const tagThreshold = getTagThreshold()
const tagType = (count: number) => {
  if (count <= tagThreshold[0]) return 'success'
  if (count <= tagThreshold[1]) return 'primary'
  if (count <= tagThreshold[2]) return 'warning'
  return 'danger'
}

// 出五星所用的总抽数，不能用总抽数减已垫抽数，因为有的卡池各期之间不继承保底
const rank5GachaCount = (props.pool.recordList ?? []).reduce((sum, record) => sum + record.count, 0)

const option = {
  tooltip: {
    trigger: 'item',
  },
  legend: {
    orient: 'horizontal',
    left: 'center',
  },
  series: [
    {
      type: 'pie',
      radius: '80%',
      data: [
        {value: props.pool.rank5Count, name: '五星', itemStyle: {color: '#fdcb51'}},
        {value: props.pool.rank4Count, name: '四星', itemStyle: {color: '#ddb0e2'}},
        {value: props.pool.rank3Count, name: '三星', itemStyle: {color: '#409EFF'}}],
      itemStyle: {
        borderRadius: 4, // 让每个扇形区域有圆角
        borderColor: '#fff',
        borderWidth: 2,
      },
      label: {
        show: false,
      },
      emphasis: {
        itemStyle: {
          shadowBlur: 20,
          shadowOffsetX: 0,
          shadowColor: 'rgba(0, 0, 0, 0.5)',
        },
      },
    },
  ],
}

const isDesc = ref(true)
const getOrderedRecordList = () => {
  if (isDesc.value && props.pool.recordList) {
    return props.pool.recordList.slice().reverse()
  } else {
    return props.pool.recordList
  }
}

const screenshotContainer = ref<HTMLElement | null>(null);
const screenshot = async () => {
  if (!screenshotContainer.value) {
    return;
  }

  const canvas = await html2canvas(screenshotContainer.value, {
    backgroundColor: '#fff',
    scrollX: 0,
    scrollY: 0,
    windowWidth: screenshotContainer.value.scrollWidth,
    windowHeight: screenshotContainer.value.scrollHeight,
    scale: 2,
    removeContainer: true,
  });

  // 转换为Blob
  const blob = await new Promise<Blob>((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (blob) {
        resolve(blob)
      } else {
        reject(new Error('Canvas 转换失败'))
      }
    }, 'image/png')
  })

  // 复制到剪贴板
  await navigator.clipboard.write([
    new ClipboardItem({'image/png': blob})
  ]).then(() => {
    ElMessage({message: '截图已复制到剪贴板', type: 'success', plain: true, showClose: true, duration: 2000})
  })
}

const layoutStore = useLayoutStore()

</script>

<template>
  <div ref="screenshotContainer" class="relative  shrink-0 grow-0 flex flex-col items-center gap-2 my-2 shadow-lg rounded-xl" v-if="pool.gachaCount"
       :class="{'w-xl p-4':layoutStore.layoutType===0,'w-72 p-2':layoutStore.layoutType===1}">
    <div class="absolute right-2 top-2">
      <el-button text :icon="Share" size="large" circle @click="screenshot"/>
    </div>
    <div class="font-bold text-xl">{{ title() }}</div>
    <div class="h-64 w-64">
      <v-chart class="h-64" :option="option"></v-chart>
    </div>
    <div class="flex flex-col w-full">
      <div class="w-full text-sm">一共 <span class="text-red-600">{{ pool.gachaCount }}</span> 抽<template v-if="pool.poolType!==9">，已垫 <span class="text-red-600">{{ pool.storedCount }}</span> 抽</template></div>
      <div class="w-full text-sm text-amber-600">五星: {{ pool.rank5Count }} [{{ pool.gachaCount > 0 ? Math.round(pool.rank5Count * 10000 / pool.gachaCount) / 100 + '%' : '0%' }}]</div>
      <div class="w-full text-sm text-purple-600">四星: {{ pool.rank4Count }} [{{ pool.gachaCount > 0 ? Math.round(pool.rank4Count * 10000 / pool.gachaCount) / 100 + '%' : '0%' }}]</div>
      <div class="w-full text-sm text-blue-600">三星: {{ pool.rank3Count }} [{{ pool.gachaCount > 0 ? Math.round(pool.rank3Count * 10000 / pool.gachaCount) / 100 + '%' : '0%' }}]</div>
      <div class="w-full text-sm text-green-600">平均出金抽数：{{ pool.rank5Count > 0 ? (rank5GachaCount / pool.rank5Count).toFixed(1) : '无' }}</div>
      <div class="w-full text-sm text-pink-400" v-if="hasUp">平均出Up抽数：{{ pool.rank5Count - pool.loseCount > 0 ? (rank5GachaCount / (pool.rank5Count - pool.loseCount)).toFixed(1) : '无' }}</div>
      <div class="w-full text-sm text-red-600" v-if="hasUp">歪率: {{ pool.rank5Count > 0 ? Math.round(pool.loseCount * 10000 / (pool.rank5Count - pool.guaranteesCount)) / 100 + '%' : '0%' }}</div>
    </div>
    <div class="w-full text-sm text-gray-400 flex flex-row justify-between" v-if="pool.recordList">
      <div>五星抽卡记录：</div>
      <div class="cursor-pointer mr-2 text-blue-400" @click="isDesc=!isDesc">{{ isDesc ? '倒序' : '正序' }}</div>
    </div>
    <div class="w-full flex flex-wrap gap-2">
      <el-tag class="relative text-sm w-32" v-for="record in getOrderedRecordList()" effect="dark" :type="tagType(record.count)">
        <span>{{ record.name }}</span>
        <span class="font-bold">「{{ record.count }}」</span>
        <span v-if="record.lose" class="text-purple-600 font-bold absolute right-1">歪</span>
      </el-tag>
    </div>
  </div>
</template>