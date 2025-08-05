<script setup lang="ts">
//import logodark from '/images/logos/logo-dark.svg';
import logo from '@images/logo-wika-head-blue.png';
</script>
<template>
    <div class="logo">
        <NuxtLink to="/">
            <img :src="logo" alt="home" />
        </NuxtLink>
    </div>
</template>
