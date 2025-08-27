<script setup lang="ts">
import { ref, onMounted } from 'vue'
import LpHeader from '@/components/landingpage/layout/Header.vue'
import Revolution from '@/components/landingpage/section/Revolution.vue'
import OurProducts from '@/components/landingpage/section/ourProducts.vue'
import Features from '@/components/landingpage/section/otherFeatures.vue'
import UserReview from '@/components/landingpage/section/userReview.vue'
import Purchase from '@/components/landingpage/section/Purchase.vue'
import LpFooter from '@/components/landingpage/layout/Footer.vue'

import 'aos/dist/aos.css'
import AOS from 'aos'

// smoke-test: introduce an unused ref to trigger ESLint suggestions
const unusedRef = ref(null)

// debug logs removed for cleaner output

onMounted(() => {
  AOS.init()
})

/*for Blanks LayoutS*/
definePageMeta({
  layout: 'blank',
})
</script>

<template>
  <div class="lp-wraper">
    <!--Header-->
    <ClientOnly>
      <LpHeader />
    </ClientOnly>
    <!----------->
    <!--Content-->
    <Revolution />
    <OurProducts />
    <Features />
    <UserReview />
    <Purchase />
    <!----------->
    <!--Footer-->
    <LpFooter />
    <!----------->
  </div>
</template>
