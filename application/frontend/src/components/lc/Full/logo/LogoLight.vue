<script setup lang="ts">
import logolight from '/images/logos/logo-light.svg';
import logo from '@images/logo-wika-head-blue.png';

</script>
<template>
    <div class="logo">
        <NuxtLink to="/">
            <img :src="logo" alt="home" />
        </NuxtLink>
    </div>
</template>
