<template>
  <div class="py-5">
    <div class="w-full space-y-4 px-3 sm:px-4 lg:px-6">
      <!-- Top Fresh Balance Banner + Section Switcher -->
      <section class="app-banner flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between sm:px-5">
        <div class="flex items-center gap-3">
          <span class="flex size-10 shrink-0 items-center justify-center rounded-lg border border-amber-200/80 bg-amber-50 text-amber-600 dark:border-amber-500/25 dark:bg-amber-500/15 dark:text-amber-300">
            <UIcon name="i-lucide-coins" class="size-5" />
          </span>
          <div>
            <p class="text-xs text-neutral-500 dark:text-neutral-400">{{ $t('user.shop.balance') }}</p>
            <p class="text-xl font-semibold tabular-nums text-neutral-950 dark:text-white">{{ formatBonus(user?.stat.bonus) }}</p>
          </div>
        </div>

        <nav v-if="shopSections.length > 1" class="inline-flex w-fit items-center gap-1 rounded-lg border border-neutral-200/80 bg-white/80 p-1 dark:border-neutral-800 dark:bg-neutral-950/60">
          <button
            v-for="section in shopSections"
            :key="section.value"
            type="button"
            class="inline-flex items-center gap-1.5 rounded-md px-3 py-1.5 text-xs font-medium transition-colors"
            :class="activeSection === section.value
              ? 'app-selected'
              : 'text-neutral-600 hover:bg-neutral-100/80 hover:text-neutral-950 dark:text-neutral-300 dark:hover:bg-neutral-800/70 dark:hover:text-white'"
            :aria-current="activeSection === section.value ? 'page' : undefined"
            @click="setActiveSection(section.value)"
          >
            <UIcon :name="section.icon" class="size-3.5 shrink-0" />
            <span>{{ section.label }}</span>
          </button>
        </nav>
      </section>

      <main class="min-w-0">
        <section v-show="activeSection === 'products'" class="min-w-0">
          <div v-if="productsPending" class="grid gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <div v-for="item in 4" :key="item" class="app-card h-44 animate-pulse p-4">
              <div class="flex items-center justify-between">
                <div class="size-10 rounded-lg bg-neutral-100 dark:bg-neutral-800" />
                <div class="h-5 w-16 rounded-full bg-neutral-100 dark:bg-neutral-800" />
              </div>
              <div class="mt-4 h-4 w-2/3 rounded bg-neutral-100 dark:bg-neutral-800" />
              <div class="mt-2 h-3 w-full rounded bg-neutral-100 dark:bg-neutral-800" />
            </div>
          </div>
          <div v-else-if="productsError" class="app-card flex flex-col items-center justify-center px-4 py-12 text-center">
            <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
            <p class="mt-3 text-sm font-medium text-red-700 dark:text-red-200">{{ productsError }}</p>
            <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadProducts() }">
              {{ $t('common.retry') }}
            </UButton>
          </div>
          <div v-else-if="products.length === 0" class="app-card flex flex-col items-center justify-center px-4 py-12 text-center">
            <UIcon name="i-lucide-package-open" class="size-9 text-neutral-400" />
            <p class="mt-3 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('user.shop.emptyProducts') }}</p>
          </div>
          <div v-else class="grid gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <article v-for="product in products" :key="product.key" class="app-card app-card-interactive flex flex-col justify-between gap-4 p-4 sm:p-5">
              <div class="space-y-3">
                <div class="flex items-start justify-between gap-3">
                  <span class="flex size-10 shrink-0 items-center justify-center rounded-lg border" :class="productMeta(product.type).tone">
                    <UIcon :name="productMeta(product.type).icon" class="size-5" />
                  </span>
                  <span class="inline-flex items-center rounded-full border border-neutral-200/80 bg-neutral-50/80 px-2.5 py-0.5 text-xs font-medium text-neutral-600 dark:border-neutral-800 dark:bg-neutral-950/60 dark:text-neutral-300">
                    {{ productOptionLabel(product) }}
                  </span>
                </div>
                <div class="min-w-0">
                  <h3 class="truncate text-sm font-semibold text-neutral-950 dark:text-white" :title="productTitle(product)">{{ productTitle(product) }}</h3>
                  <p class="mt-1 line-clamp-2 text-xs leading-5 text-neutral-500 dark:text-neutral-400">{{ productDescription(product) }}</p>
                </div>
              </div>

              <div class="space-y-2 border-t border-neutral-100 pt-3.5 dark:border-neutral-800/80">
                <div class="flex items-center justify-between gap-3">
                  <p class="flex items-center gap-1.5 text-base font-semibold tabular-nums text-amber-600 dark:text-amber-300">
                    <UIcon name="i-lucide-coins" class="size-4" />
                    <span>{{ formatBonus(product.price) }}</span>
                  </p>

                  <UPopover
                    v-if="isProductRedeemable(product)"
                    :content="{ side: 'top', align: 'end', sideOffset: 8 }"
                    :ui="{ content: 'w-72 p-3' }"
                  >
                    <UButton
                      color="primary"
                      variant="soft"
                      size="sm"
                      icon="i-lucide-shopping-bag"
                      :loading="purchasingKey === product.key"
                      :disabled="purchasingKey !== ''"
                    >
                      {{ $t('user.shop.redeem') }}
                    </UButton>

                    <template #content="{ close }">
                      <div class="space-y-3">
                        <div>
                          <p class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('user.shop.confirmTitle') }}</p>
                          <p class="mt-1 text-xs leading-5 text-neutral-500 dark:text-neutral-400">
                            {{ $t('user.shop.confirmDescription', { product: productTitle(product), price: formatBonus(product.price) }) }}
                          </p>
                        </div>
                        <div class="flex justify-end gap-2">
                          <UButton color="neutral" variant="ghost" size="xs" :disabled="purchasingKey === product.key" @click="close()">{{ $t('common.cancel') }}</UButton>
                          <UButton color="primary" size="xs" icon="i-lucide-shopping-bag" :loading="purchasingKey === product.key" :disabled="!isProductRedeemable(product)" @click="purchase(product, close)">
                            {{ $t('user.shop.redeem') }}
                          </UButton>
                        </div>
                      </div>
                    </template>
                  </UPopover>

                  <AppPermissionButton
                    v-else
                    :permission="Permission.EconomyShopOrderCreate"
                    color="neutral"
                    variant="soft"
                    size="sm"
                    icon="i-lucide-shopping-bag"
                    disabled
                    :tooltip="redeemTooltip(product)"
                    :aria-label="$t('user.shop.redeem')"
                  >
                    {{ $t('user.shop.redeem') }}
                  </AppPermissionButton>
                </div>

                <p v-if="canCreateOrders && !isProductRedeemable(product)" class="text-[11px] text-neutral-400 dark:text-neutral-500">
                  {{ redeemTooltip(product) }}
                </p>
              </div>
            </article>
          </div>
        </section>

        <section v-if="canReadOrders" v-show="activeSection === 'orders'" class="app-card min-w-0 overflow-hidden">
          <div class="border-b border-neutral-200/80 px-4 py-3 dark:border-neutral-800/80">
            <h2 class="text-sm font-semibold text-neutral-950 dark:text-white">{{ $t('user.shop.ordersTitle') }}</h2>
          </div>
          <div v-if="ordersPending" class="space-y-2 p-3">
            <div v-for="item in 3" :key="item" class="h-14 animate-pulse rounded-md bg-neutral-100 dark:bg-neutral-800" />
          </div>
          <div v-else-if="ordersError" class="flex flex-col items-center justify-center px-4 py-12 text-center">
            <UIcon name="i-lucide-circle-alert" class="size-9 text-red-500" />
            <p class="mt-3 text-sm font-medium text-red-700 dark:text-red-200">{{ ordersError }}</p>
            <UButton class="mt-4" color="neutral" variant="outline" size="sm" icon="i-lucide-refresh-cw" @click="() => { void loadOrders() }">
              {{ $t('common.retry') }}
            </UButton>
          </div>
          <div v-else-if="orders.length === 0" class="flex flex-col items-center justify-center px-4 py-10 text-center">
            <UIcon name="i-lucide-receipt-text" class="size-8 text-neutral-300 dark:text-neutral-600" />
            <p class="mt-2 text-sm text-neutral-500 dark:text-neutral-400">{{ $t('user.shop.emptyOrders') }}</p>
          </div>
          <div v-else>
            <div class="hidden grid-cols-[minmax(0,1fr)_140px_120px_180px] gap-4 border-b border-neutral-200/80 bg-neutral-50/70 px-4 py-2.5 text-xs font-medium text-neutral-500 md:grid dark:border-neutral-800 dark:bg-neutral-950/50 dark:text-neutral-400">
              <span>{{ $t('user.shop.table.product') }}</span>
              <span>{{ $t('user.shop.table.price') }}</span>
              <span>{{ $t('user.shop.table.status') }}</span>
              <span class="text-right">{{ $t('user.shop.table.time') }}</span>
            </div>
            <div v-for="order in orders" :key="order.id" class="grid gap-2.5 border-b border-neutral-100 px-4 py-3.5 text-sm last:border-b-0 md:grid-cols-[minmax(0,1fr)_140px_120px_180px] md:items-center md:gap-4 dark:border-neutral-800/80">
              <div class="flex min-w-0 items-center gap-3">
                <span class="flex size-9 shrink-0 items-center justify-center rounded-lg border" :class="productMeta(order.product.type).tone">
                  <UIcon :name="productMeta(order.product.type).icon" class="size-4.5" />
                </span>
                <div class="min-w-0 flex-1">
                  <p class="truncate font-medium text-neutral-950 dark:text-white">{{ productTitle(order.product) }}</p>
                  <NuxtLink v-if="order.targetType === 'iam_invite'" :to="localePath('/iam/users/me/settings?section=invites')" class="mt-0.5 inline-flex items-center gap-1 text-xs text-primary transition-opacity hover:opacity-80">
                    <UIcon name="i-lucide-ticket" class="size-3.5" />
                    {{ $t('user.shop.viewInvites') }}
                  </NuxtLink>
                </div>
              </div>

              <!-- Mobile compact meta bar -->
              <div class="flex flex-wrap items-center justify-between gap-2 pl-12 md:contents">
                <span class="flex items-center gap-1 font-semibold tabular-nums text-amber-600 dark:text-amber-300">
                  <UIcon name="i-lucide-coins" class="size-3.5" />
                  -{{ formatBonus(order.price) }}
                </span>
                <UBadge :color="orderStatusColor(order.status)" variant="soft" class="w-fit">
                  {{ orderStatusLabel(order.status) }}
                </UBadge>
                <span class="text-xs tabular-nums text-neutral-500 md:text-right dark:text-neutral-400">
                  {{ formatDateTime(order.completedAt || order.createdAt, locale) }}
                </span>
              </div>
            </div>
          </div>
          <AppPager
            v-if="!ordersPending && !ordersError && orderTotal > 0"
            class="border-t border-neutral-200/80 px-4 py-3 dark:border-neutral-800"
            :page="orderPage"
            :total="orderTotal"
            :page-size="orderSize"
            :page-size-options="[20, 50, 100]"
            :disabled="ordersPending"
            @page-change="changeOrderPage"
            @page-size-change="changeOrderSize"
          />
        </section>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ApiError } from '~/composables/useApi'
import type { ShopOrder, ShopProduct } from '~/composables/useEconomy'
import { formatDateTime } from '~/utils/format'

type ShopSection = 'products' | 'orders'

const ShopOrderStatus = {
  Pending: 0,
  Completed: 1
} as const

const PRODUCT_META_MAP: Record<string, { icon: string; tone: string }> = {
  vip: {
    icon: 'i-lucide-crown',
    tone: 'border-amber-200/80 bg-amber-50 text-amber-600 dark:border-amber-500/25 dark:bg-amber-500/14 dark:text-amber-300'
  },
  invite: {
    icon: 'i-lucide-ticket-plus',
    tone: 'border-rose-200/80 bg-rose-50 text-rose-600 dark:border-rose-500/25 dark:bg-rose-500/14 dark:text-rose-300'
  },
  upload: {
    icon: 'i-lucide-arrow-up-to-line',
    tone: 'border-emerald-200/80 bg-emerald-50 text-emerald-600 dark:border-emerald-500/25 dark:bg-emerald-500/14 dark:text-emerald-300'
  },
  download: {
    icon: 'i-lucide-arrow-down-to-line',
    tone: 'border-sky-200/80 bg-sky-50 text-sky-600 dark:border-sky-500/25 dark:bg-sky-500/14 dark:text-sky-300'
  }
}

const DEFAULT_PRODUCT_META = {
  icon: 'i-lucide-ticket-percent',
  tone: 'border-primary/20 bg-primary/10 text-primary'
}

definePageMeta({ middleware: 'auth' })

const { t, locale } = useI18n()
const localePath = useLocalePath()
const route = useRoute()
const router = useRouter()
const toast = useToast()
const economyApi = useEconomy()
const { user, fetchUser, hasPermission } = useAuth()

const products = ref<ShopProduct[]>([])
const productsPending = ref(true)
const productsError = ref('')
const purchasingKey = ref('')
const orders = ref<ShopOrder[]>([])
const ordersPending = ref(false)
const ordersError = ref('')
const ordersLoaded = ref(false)
const orderPage = ref(1)
const orderSize = ref(20)
const orderTotal = ref(0)

const canReadOrders = computed(() => hasPermission(Permission.EconomyShopOrderRead))
const canCreateOrders = computed(() => hasPermission(Permission.EconomyShopOrderCreate))
const numberFormatter = computed(() => new Intl.NumberFormat(locale.value, { maximumFractionDigits: 2 }))
const activeSection = ref<ShopSection>(normalizeSection(route.query.section))
const shopSections = computed(() => {
  const sections: Array<{ value: ShopSection; label: string; icon: string }> = [
    {
      value: 'products',
      label: t('user.shop.productsTitle'),
      icon: 'i-lucide-store'
    }
  ]

  if (canReadOrders.value) {
    sections.push({
      value: 'orders',
      label: t('user.shop.ordersTitle'),
      icon: 'i-lucide-receipt-text'
    })
  }

  return sections
})

useSeoMeta({ title: () => t('user.shop.title'), robots: 'noindex, nofollow' })

onMounted(async () => {
  await Promise.all([
    loadProducts(),
    activeSection.value === 'orders' && canReadOrders.value ? loadOrders() : Promise.resolve()
  ])
})

watch(
  () => route.query.section,
  section => setActiveSectionValue(normalizeSection(section))
)

watch(canReadOrders, (canRead) => {
  if (!canRead && activeSection.value === 'orders') {
    setActiveSection('products')
  }
})

async function loadProducts() {
  productsPending.value = true
  productsError.value = ''
  try {
    const data = await economyApi.listShopProducts()
    products.value = data.list || []
  } catch (error) {
    products.value = []
    productsError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    productsPending.value = false
  }
}

async function loadOrders() {
  ordersPending.value = true
  ordersError.value = ''
  try {
    const data = await economyApi.listShopOrders(orderPage.value, orderSize.value)
    orders.value = data.list || []
    orderTotal.value = data.total || 0
    ordersLoaded.value = true
  } catch (error) {
    orders.value = []
    orderTotal.value = 0
    ordersError.value = error instanceof ApiError ? error.message : t('common.requestFailed')
  } finally {
    ordersPending.value = false
  }
}

async function purchase(product: ShopProduct, close: () => void) {
  if (purchasingKey.value || !isProductRedeemable(product)) return
  purchasingKey.value = product.key
  try {
    await economyApi.createShopOrder(product.key)
    close()
    ordersLoaded.value = false
    orderPage.value = 1
    await Promise.all([
      fetchUser(),
      canReadOrders.value && activeSection.value === 'orders' ? loadOrders() : Promise.resolve()
    ])
    toast.add({ title: t('user.shop.success'), color: 'success', icon: 'i-lucide-circle-check' })
  } catch (error) {
    toast.add({ title: error instanceof ApiError ? error.message : t('common.requestFailed'), color: 'error', icon: 'i-lucide-circle-alert' })
  } finally {
    purchasingKey.value = ''
  }
}

function canAfford(product: ShopProduct) {
  return Number(user.value?.stat.bonus || 0) >= Number(product.price || 0)
}

function canRedeemProduct(product: ShopProduct) {
  if (product.type !== 'download') return true
  const amountBytes = Number(product.options?.amountGiB || 0) * 1024 * 1024 * 1024
  return Number(user.value?.stat.downloaded || 0) >= amountBytes
}

function isProductRedeemable(product: ShopProduct) {
  return canCreateOrders.value && canAfford(product) && canRedeemProduct(product)
}

function redeemTooltip(product: ShopProduct) {
  if (!canRedeemProduct(product)) return t('user.shop.downloadInsufficient')
  return canAfford(product) ? t('user.shop.redeem') : t('user.shop.insufficient')
}

function formatBonus(value?: number | null) {
  return numberFormatter.value.format(Number(value || 0))
}

function productTitle(product: ShopProduct) {
  const key = `user.shop.products.${product.type}.title`
  const translated = t(key)
  return translated === key ? product.key : translated
}

function productDescription(product: ShopProduct) {
  const key = `user.shop.products.${product.type}.description`
  const translated = t(key)
  return translated === key ? product.type : translated
}

function productOptionLabel(product: ShopProduct) {
  if (product.type === 'invite') return t('user.shop.products.invite.amount', { count: Number(product.options?.amount || 1) })
  if (product.type === 'vip') return t('user.shop.products.vip.duration', { count: Number(product.options?.durationDays || 0) })
  if (product.type === 'upload') return t('user.shop.products.upload.amount', { count: Number(product.options?.amountGiB || 0) })
  if (product.type === 'download') return t('user.shop.products.download.amount', { count: Number(product.options?.amountGiB || 0) })
  return product.type
}

function productMeta(type: string) {
  return PRODUCT_META_MAP[type] || DEFAULT_PRODUCT_META
}

function orderStatusLabel(status: number) {
  return status === ShopOrderStatus.Pending ? t('user.shop.status.pending') : t('user.shop.status.completed')
}

function orderStatusColor(status: number) {
  return status === ShopOrderStatus.Pending ? 'warning' as const : 'success' as const
}

function normalizeSection(section: unknown): ShopSection {
  return section === 'orders' && canReadOrders.value ? 'orders' : 'products'
}

function setActiveSection(section: ShopSection) {
  if (activeSection.value === section) return

  const query = { ...route.query }
  if (section === 'products') {
    delete query.section
  } else {
    query.section = section
  }
  router.replace({ query })
}

function setActiveSectionValue(section: ShopSection) {
  activeSection.value = section
  if (section === 'orders' && canReadOrders.value && !ordersLoaded.value && !ordersPending.value) {
    void loadOrders()
  }
}

function changeOrderPage(page: number) {
  orderPage.value = page
  void loadOrders()
}

function changeOrderSize(size: number) {
  orderSize.value = size
  orderPage.value = 1
  void loadOrders()
}
</script>
