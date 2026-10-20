<script setup lang="ts">
import { onMounted, ref, computed } from 'vue'
import { useRoute, RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { getProduct, listCategories } from '../api/catalog'
import type { Product, Category } from '../types/catalog'
import { useCartStore } from '../stores/cart'
import { useInquiryStore } from '../stores/inquiry'
import { useToastStore } from '../stores/toast'
import { useAuthGate } from '../composables/useAuthGate'
import { useSeo } from '../composables/useSeo'
import { formatPrice } from '../utils/currency'

const { t } = useI18n()
const route = useRoute()
const { setSeo } = useSeo()
const cart = useCartStore()
const inquiry = useInquiryStore()
const toast = useToastStore()
const { requireLogin } = useAuthGate()

const product = ref<Product | null>(null)
const categories = ref<Category[]>([])
const loading = ref(true)
const error = ref('')

// 媒体：主图 / 视频切换
const activeImg = ref('')
const showVideo = ref(false)
const videoFailed = ref(false)

// 放大镜
const mainImgRef = ref<HTMLElement | null>(null)
const ZOOM = 2.5
const lensStyle = ref({ display: 'none', left: '0px', top: '0px' })
const resultStyle = ref({
  display: 'none',
  backgroundImage: '',
  backgroundSize: '',
  backgroundPosition: '',
})

const categoryName = computed(() => {
  if (!product.value) return ''
  return categories.value.find((c) => c.id === product.value!.categoryId)?.name || ''
})

function galleryImages(): string[] {
  if (!product.value) return []
  const extra = (product.value.gallery || []).filter((x) => x !== product.value!.image)
  return [product.value.image, ...extra]
}

// 规格选择
const selected = ref<Record<string, number>>({})
const displayPrice = computed(() => {
  if (!product.value) return 0
  let p = product.value.price
  for (const g of product.value.specs || []) {
    const idx = selected.value[g.name]
    if (idx != null && g.options[idx]?.price) p += g.options[idx].price!
  }
  return p
})
const specLabel = computed(() => {
  if (!product.value) return ''
  return (product.value.specs || [])
    .map((g) => {
      const idx = selected.value[g.name]
      return idx != null ? `${g.name}:${g.options[idx].label}` : ''
    })
    .filter(Boolean)
    .join(' / ')
})
function selectSpec(group: string, idx: number) {
  selected.value = { ...selected.value, [group]: idx }
}

const qty = ref(1)
function clampQty() {
  if (!product.value) return
  if (qty.value < 1) qty.value = 1
  if (product.value.stock > 0 && qty.value > product.value.stock) qty.value = product.value.stock
}

// 放大镜：鼠标在主图上移动时，透镜跟随 + 右侧结果面板放大显示
function onMove(e: MouseEvent) {
  const el = mainImgRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const x = e.clientX - rect.left
  const y = e.clientY - rect.top
  const w = rect.width
  const h = rect.height
  if (x < 0 || y < 0 || x > w || y > h) {
    hideZoom()
    return
  }
  const lensW = w / ZOOM
  const lensH = h / ZOOM
  let lx = Math.max(0, Math.min(x - lensW / 2, w - lensW))
  let ly = Math.max(0, Math.min(y - lensH / 2, h - lensH))
  lensStyle.value = { display: 'block', left: lx + 'px', top: ly + 'px' }
  resultStyle.value = {
    display: 'block',
    backgroundImage: `url(${activeImg.value})`,
    backgroundSize: `${w * ZOOM}px ${h * ZOOM}px`,
    backgroundPosition: `-${lx * ZOOM}px -${ly * ZOOM}px`,
  }
}
function hideZoom() {
  lensStyle.value = { ...lensStyle.value, display: 'none' }
  resultStyle.value = { ...resultStyle.value, display: 'none' }
}

async function addToCart() {
  if (!product.value || product.value.stock <= 0) return
  if (!requireLogin(t('auth.loginToAdd'), route.fullPath)) return
  try {
    await cart.add(product.value, qty.value, specLabel.value || undefined)
    toast.show(t('product.addedToCart'))
  } catch {
    toast.show(t('common.error'))
  }
}
function addToQuote() {
  if (!product.value) return
  if (inquiry.has(product.value.id)) {
    toast.show(t('product.addedToQuote'))
    return
  }
  inquiry.add(product.value)
  toast.show(t('product.addedToQuote'))
}

onMounted(async () => {
  try {
    categories.value = (await listCategories()).categories
  } catch {
    /* ignore */
  }
  loading.value = true
  error.value = ''
  try {
    product.value = await getProduct(Number(route.params.id))
    activeImg.value = product.value.image
    const init: Record<string, number> = {}
    ;(product.value.specs || []).forEach((g) => {
      init[g.name] = 0
    })
    selected.value = init
    setSeo({
      title: product.value.name,
      description: product.value.description,
      ogImage: product.value.image,
    })
  } catch (e) {
    error.value = (e as Error).message
  } finally {
    loading.value = false
  }
})
</script>

<template>
  <div class="container detail" v-if="product">
    <RouterLink to="/category/all" class="back">← {{ t('product.back') }}</RouterLink>
    <div class="grid">
      <!-- 媒体区 -->
      <div class="media">
        <div class="media-tabs" v-if="product.video">
          <button :class="{ on: !showVideo }" @click="showVideo = false">🖼 {{ t('product.gallery') }}</button>
          <button :class="{ on: showVideo }" @click="showVideo = true">▶ {{ t('product.video') }}</button>
        </div>

        <div v-if="!showVideo" class="stage">
          <div class="main-img" ref="mainImgRef" @mousemove="onMove" @mouseleave="hideZoom">
            <img :src="activeImg" :alt="product.name" />
            <span class="lens" :style="lensStyle"></span>
            <span class="zoom-hint">{{ t('product.zoomHint') }}</span>
          </div>
          <div class="zoom-result" :style="resultStyle"></div>
          <div class="thumbs">
            <img
              v-for="img in galleryImages()"
              :key="img"
              :src="img"
              :class="{ on: img === activeImg }"
              @click="activeImg = img"
              :alt="product.name"
            />
          </div>
        </div>

        <div v-else class="video-wrap">
          <video
            v-if="!videoFailed"
            :src="product.video"
            controls
            :poster="product.image"
            @error="videoFailed = true"
          ></video>
          <div v-else class="video-fallback">
            演示视频占位：请将真实视频文件放到 <code>web/public{{ product.video }}</code>
          </div>
        </div>
      </div>

      <!-- 信息区 -->
      <div class="info">
        <span class="cat">{{ categoryName }}</span>
        <h1>{{ product.name }}</h1>
        <div class="price">
          {{ formatPrice(displayPrice, product.currency) }}
          <span v-if="displayPrice !== product.price" class="base">{{ formatPrice(product.price, product.currency) }}</span>
        </div>
        <p class="stock" :class="{ out: product.stock <= 0 }">
          {{
            product.stock > 0
              ? t('product.inStock') + ` (${product.stock})`
              : t('product.outOfStock')
          }}
        </p>
        <p class="desc">{{ product.description }}</p>

        <!-- 规格选择 -->
        <div class="specs" v-if="product.specs && product.specs.length">
          <div class="spec-row" v-for="g in product.specs" :key="g.name">
            <span class="spec-name">{{ g.name }}</span>
            <div class="spec-opts">
              <button
                v-for="(o, i) in g.options"
                :key="o.label"
                :class="{ on: selected[g.name] === i }"
                @click="selectSpec(g.name, i)"
              >
                {{ o.label }}<em v-if="o.price"> +{{ formatPrice(o.price, product.currency) }}</em>
              </button>
            </div>
          </div>
          <p class="spec-selected" v-if="specLabel">✓ {{ t('product.selectedSpec') }}：{{ specLabel }}</p>
        </div>

        <!-- 数量 + 操作 -->
        <div class="buy-row" v-if="product.stock > 0">
          <div class="qty">
            <button type="button" @click="qty > 1 && (qty--, clampQty())" :disabled="qty <= 1">−</button>
            <input type="number" v-model.number="qty" @change="clampQty" :max="product.stock" min="1" />
            <button type="button" @click="product.stock > qty && (qty++, clampQty())" :disabled="product.stock <= qty">+</button>
          </div>
          <span class="qty-label">{{ t('product.quantity') }}</span>
        </div>
        <p v-else class="out-tip">{{ t('product.outOfStock') }}</p>
        <div class="actions">
          <button class="inq" @click="addToCart" :disabled="product.stock <= 0">{{ t('product.addCart') }}</button>
          <button class="quote" @click="addToQuote">{{ t('product.requestQuote') }}</button>
        </div>
        <p class="note">{{ t('product.relatedInfo') }}</p>
      </div>
    </div>

    <!-- 商品参数 -->
    <section class="block" v-if="product.params && product.params.length">
      <h2>{{ t('product.params') }}</h2>
      <table class="param-table">
        <tr v-for="p in product.params" :key="p.key">
          <th>{{ p.key }}</th>
          <td>{{ p.value }}</td>
        </tr>
      </table>
    </section>

    <!-- 商品详情文本（纯文本多段） -->
    <section class="block" v-if="product.detailText">
      <h2>{{ t('product.detailText') }}</h2>
      <div class="detail-text">{{ product.detailText }}</div>
    </section>

    <!-- 商品详情长图 -->
    <section class="block" v-if="product.detailImages && product.detailImages.length">
      <h2>{{ t('product.detailTitle') }}</h2>
      <div class="detail-imgs">
        <img v-for="(d, i) in product.detailImages" :key="i" :src="d" :alt="product.name" />
      </div>
    </section>
  </div>
  <div class="container" v-else>
    <p v-if="loading">{{ t('common.loading') }}</p>
    <p v-else-if="error" class="err">{{ error }}</p>
  </div>
</template>

<style scoped>
.detail {
  padding-top: 24px;
  padding-bottom: 40px;
}
.back {
  display: inline-block;
  margin-bottom: 16px;
  color: #6b7280;
  text-decoration: none;
  font-size: 14px;
}
.grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 32px;
  align-items: start;
}
/* 媒体区 */
.media {
  position: relative;
}
.media-tabs {
  display: flex;
  gap: 8px;
  margin-bottom: 12px;
}
.media-tabs button {
  border: 1px solid #e5e7eb;
  background: #fff;
  border-radius: 8px;
  padding: 6px 14px;
  font-size: 13px;
  cursor: pointer;
  color: #374151;
}
.media-tabs button.on {
  border-color: #111827;
  background: #111827;
  color: #fff;
}
.stage {
  position: relative;
}
.main-img {
  position: relative;
  background: #f3f4f6;
  border-radius: 14px;
  overflow: hidden;
  aspect-ratio: 1 / 1;
  cursor: crosshair;
}
.main-img img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}
.lens {
  position: absolute;
  border: 1px solid rgba(0, 0, 0, 0.35);
  background: rgba(255, 255, 255, 0.25);
  pointer-events: none;
  width: 40%;
  height: 40%;
}
.zoom-hint {
  position: absolute;
  right: 8px;
  bottom: 8px;
  background: rgba(17, 24, 39, 0.6);
  color: #fff;
  font-size: 12px;
  padding: 3px 8px;
  border-radius: 6px;
  pointer-events: none;
}
.zoom-result {
  position: absolute;
  left: calc(100% + 16px);
  top: 0;
  width: 100%;
  height: 100%;
  border: 1px solid #e5e7eb;
  border-radius: 14px;
  background-repeat: no-repeat;
  background-color: #fff;
  z-index: 20;
  pointer-events: none;
}
.thumbs {
  display: flex;
  gap: 10px;
  margin-top: 12px;
  flex-wrap: wrap;
}
.thumbs img {
  width: 68px;
  height: 68px;
  object-fit: cover;
  border-radius: 10px;
  border: 2px solid transparent;
  cursor: pointer;
  background: #f3f4f6;
}
.thumbs img.on {
  border-color: #111827;
}
.video-wrap {
  border-radius: 14px;
  overflow: hidden;
  background: #000;
  aspect-ratio: 1 / 1;
  display: flex;
  align-items: center;
  justify-content: center;
}
.video-wrap video {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.video-fallback {
  color: #cbd5e1;
  font-size: 13px;
  padding: 20px;
  text-align: center;
  line-height: 1.7;
}
.video-fallback code {
  color: #fde68a;
  background: rgba(255, 255, 255, 0.08);
  padding: 1px 6px;
  border-radius: 4px;
}
/* 信息区 */
.cat {
  color: #6b7280;
  font-size: 13px;
}
.info h1 {
  font-size: 26px;
  margin: 6px 0 12px;
  color: #111827;
}
.price {
  color: #e11d48;
  font-weight: 800;
  font-size: 26px;
  margin-bottom: 10px;
}
.price .base {
  font-size: 15px;
  font-weight: 500;
  color: #9ca3af;
  text-decoration: line-through;
  margin-left: 8px;
}
.stock {
  color: #16a34a;
  font-size: 14px;
  margin-bottom: 16px;
}
.stock.out {
  color: #ef4444;
}
.desc {
  color: #374151;
  line-height: 1.7;
  font-size: 14px;
  margin-bottom: 20px;
}
/* 规格选择 */
.specs {
  border-top: 1px solid #f1f1f3;
  padding-top: 16px;
  margin-bottom: 18px;
}
.spec-row {
  display: flex;
  gap: 12px;
  margin-bottom: 14px;
  align-items: flex-start;
}
.spec-name {
  width: 64px;
  flex: none;
  color: #6b7280;
  font-size: 14px;
  padding-top: 8px;
}
.spec-opts {
  display: flex;
  flex-wrap: wrap;
  gap: 10px;
}
.spec-opts button {
  border: 1px solid #d1d5db;
  background: #fff;
  border-radius: 8px;
  padding: 8px 14px;
  font-size: 14px;
  cursor: pointer;
  color: #111827;
}
.spec-opts button em {
  font-style: normal;
  color: #ef4444;
  margin-left: 4px;
  font-size: 12px;
}
.spec-opts button.on {
  border-color: #111827;
  background: #111827;
  color: #fff;
}
.spec-opts button.on em {
  color: #fca5a5;
}
.spec-selected {
  font-size: 13px;
  color: #16a34a;
  margin: 4px 0 0;
}
/* 数量 + 操作 */
.buy-row {
  display: flex;
  align-items: center;
  gap: 14px;
  margin-bottom: 18px;
}
.qty {
  display: flex;
  align-items: center;
  border: 1px solid #d1d5db;
  border-radius: 10px;
  overflow: hidden;
}
.qty button {
  width: 36px;
  height: 38px;
  border: none;
  background: #fff;
  font-size: 18px;
  cursor: pointer;
  color: #111827;
}
.qty button:disabled {
  color: #cbd5e1;
  cursor: not-allowed;
}
.qty input {
  width: 52px;
  height: 38px;
  border: none;
  border-left: 1px solid #e5e7eb;
  border-right: 1px solid #e5e7eb;
  text-align: center;
  font-size: 15px;
  outline: none;
  -moz-appearance: textfield;
}
.qty input::-webkit-outer-spin-button,
.qty input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}
.qty-label {
  font-size: 14px;
  color: #6b7280;
}
.out-tip {
  color: #ef4444;
  font-size: 14px;
  margin-bottom: 18px;
}
.actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}
.inq {
  border: 1px solid #111827;
  background: #111827;
  color: #fff;
  border-radius: 10px;
  padding: 12px 22px;
  font-size: 15px;
  cursor: pointer;
}
.quote {
  border: 1px solid #3b82f6;
  background: #fff;
  color: #3b82f6;
  border-radius: 10px;
  padding: 12px 22px;
  font-size: 15px;
  cursor: pointer;
}
.note {
  margin-top: 16px;
  font-size: 13px;
  color: #6b7280;
  background: #f9fafb;
  border: 1px solid #eef0f3;
  padding: 10px 12px;
  border-radius: 8px;
}
/* 参数 / 详情区块 */
.block {
  margin-top: 40px;
  border-top: 1px solid #eee;
  padding-top: 24px;
}
.block h2 {
  font-size: 18px;
  color: #111827;
  margin-bottom: 16px;
}
.param-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 14px;
}
.param-table th,
.param-table td {
  border: 1px solid #eee;
  padding: 10px 14px;
  text-align: left;
}
.param-table th {
  width: 160px;
  background: #f9fafb;
  color: #6b7280;
  font-weight: 500;
}
.param-table td {
  color: #374151;
}
.detail-imgs {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.detail-imgs img {
  width: 100%;
  border-radius: 10px;
  background: #f3f4f6;
}
.detail-text {
  white-space: pre-line;
  line-height: 1.8;
  font-size: 15px;
  color: #374151;
}
.err {
  color: #ef4444;
}
@media (max-width: 800px) {
  .grid {
    grid-template-columns: 1fr;
  }
  .zoom-result {
    display: none !important;
  }
  .lens {
    display: none !important;
  }
}
@media (hover: none) {
  .zoom-result,
  .lens {
    display: none !important;
  }
}
</style>
