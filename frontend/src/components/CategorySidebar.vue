<template>
  <aside class="sidebar">
    <h2 class="sidebar__title">Категории</h2>

    <!-- "All products" link -->
    <button
      class="sidebar__item sidebar__item--root"
      :class="{ 'sidebar__item--active': !activeCategory }"
      @click="selectCategory('')"
    >
      Все товары
    </button>

    <div v-if="loadingCategories" class="sidebar__skeleton">
      <div v-for="i in 5" :key="i" class="skeleton skeleton--line" />
    </div>

    <div v-else>
      <div
        v-for="cat in categories"
        :key="cat.id"
        class="sidebar__group"
      >
        <!-- Parent category -->
        <button
          class="sidebar__item sidebar__item--root"
          :class="{ 'sidebar__item--active': activeCategory === cat.id, 'sidebar__item--expanded': expanded[cat.id] }"
          @click="toggleGroup(cat)"
        >
          <span class="sidebar__item-text">{{ cat.name }}</span>
          <span v-if="cat.children?.length" class="sidebar__chevron">
            {{ expanded[cat.id] ? '▾' : '▸' }}
          </span>
        </button>

        <!-- Children (accordion) -->
        <Transition name="accordion">
          <div v-if="expanded[cat.id] && cat.children?.length" class="sidebar__children">
            <button
              v-for="child in cat.children"
              :key="child.id"
              class="sidebar__item sidebar__item--child"
              :class="{ 'sidebar__item--active': activeCategory === child.id }"
              @click="selectCategory(child.id)"
            >
              {{ child.name }}
            </button>
          </div>
        </Transition>
      </div>
    </div>

    <!-- Stock filter -->
    <hr class="sidebar__divider" />

    <label class="sidebar__checkbox">
      <input
        type="checkbox"
        :checked="productStore.filters.inStock"
        @change="productStore.setFilter('inStock', $event.target.checked)"
      />
      Только в наличии
    </label>

    <!-- Price range -->
    <div class="sidebar__price-range">
      <p class="sidebar__section-label">Цена, ₽</p>
      <div class="sidebar__price-inputs">
        <input
          type="number"
          class="sidebar__price-input"
          placeholder="от"
          :value="productStore.filters.minPrice || ''"
          @change="productStore.setFilter('minPrice', +$event.target.value || null)"
          min="0"
        />
        <span class="sidebar__price-dash">—</span>
        <input
          type="number"
          class="sidebar__price-input"
          placeholder="до"
          :value="productStore.filters.maxPrice || ''"
          @change="productStore.setFilter('maxPrice', +$event.target.value || null)"
          min="0"
        />
      </div>
    </div>

    <button class="sidebar__reset-btn" @click="productStore.resetFilters()">
      Сбросить фильтры
    </button>
  </aside>
</template>

<script setup>
import { ref, watch } from 'vue'
import { useProductStore } from '@/stores/useProductStore.js'

const productStore = useProductStore()

const categories = ref(productStore.categories)
const loadingCategories = ref(productStore.loadingCategories)
const activeCategory = ref(productStore.filters.category)
const expanded = ref({})

// Keep in sync with store
watch(() => productStore.categories, (val) => { categories.value = val })
watch(() => productStore.loadingCategories, (val) => { loadingCategories.value = val })
watch(() => productStore.filters.category, (val) => { activeCategory.value = val })

function selectCategory(id) {
  activeCategory.value = id
  productStore.setFilter('category', id)
}

function toggleGroup(cat) {
  if (!cat.children?.length) {
    selectCategory(cat.id)
    return
  }
  expanded.value[cat.id] = !expanded.value[cat.id]
  // Also select the parent category
  selectCategory(cat.id)
}
</script>

<style scoped>
.sidebar {
  width: 220px;
  flex-shrink: 0;
}

.sidebar__title {
  font-size: 1rem;
  font-weight: 700;
  color: var(--color-text);
  margin: 0 0 12px;
  text-transform: uppercase;
  letter-spacing: 0.05em;
}

.sidebar__group { margin-bottom: 2px; }

.sidebar__item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  padding: 9px 10px;
  background: none;
  border: none;
  border-radius: 6px;
  font-size: 0.9rem;
  color: var(--color-text-muted);
  cursor: pointer;
  text-align: left;
  transition: background 0.15s, color 0.15s;
  gap: 6px;
}

.sidebar__item:hover { background: var(--color-bg-light); color: var(--color-text); }

.sidebar__item--active {
  background: var(--color-accent-light);
  color: var(--color-accent);
  font-weight: 600;
}

.sidebar__item--child {
  padding-left: 22px;
  font-size: 0.85rem;
}

.sidebar__item-text { flex: 1; }
.sidebar__chevron { font-size: 0.75rem; color: inherit; }

.sidebar__children { overflow: hidden; }

/* Accordion transition */
.accordion-enter-active,
.accordion-leave-active { transition: max-height 0.25s ease; max-height: 400px; overflow: hidden; }
.accordion-enter-from,
.accordion-leave-to    { max-height: 0; }

.sidebar__divider { margin: 16px 0; border: none; border-top: 1px solid var(--color-border); }

.sidebar__checkbox {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.9rem;
  cursor: pointer;
  color: var(--color-text-muted);
}

.sidebar__checkbox input { accent-color: var(--color-accent); width: 16px; height: 16px; }

.sidebar__section-label {
  font-size: 0.8rem;
  font-weight: 600;
  color: var(--color-text-muted);
  text-transform: uppercase;
  letter-spacing: 0.05em;
  margin: 14px 0 8px;
}

.sidebar__price-inputs {
  display: flex;
  align-items: center;
  gap: 6px;
}

.sidebar__price-input {
  width: 70px;
  padding: 6px 8px;
  border: 1.5px solid var(--color-border);
  border-radius: 6px;
  font-size: 0.85rem;
  background: var(--color-bg-light);
}

.sidebar__price-input:focus {
  outline: none;
  border-color: var(--color-accent);
}

.sidebar__price-dash { color: var(--color-text-muted); font-size: 0.8rem; }

.sidebar__reset-btn {
  margin-top: 16px;
  width: 100%;
  padding: 8px 12px;
  background: none;
  border: 1.5px solid var(--color-border);
  border-radius: 6px;
  font-size: 0.85rem;
  color: var(--color-text-muted);
  cursor: pointer;
  transition: border-color 0.2s, color 0.2s;
}

.sidebar__reset-btn:hover {
  border-color: var(--color-accent);
  color: var(--color-accent);
}

/* Skeleton */
.sidebar__skeleton { display: flex; flex-direction: column; gap: 8px; }
.skeleton--line { height: 30px; border-radius: 6px; }
</style>
