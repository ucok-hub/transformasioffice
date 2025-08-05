<script setup lang="ts">
  import { useSistemstore } from "@/stores/sistemStore";

  const storeSistem = useSistemstore();

  const route = useRoute();
  const router = useRouter();

  onMounted(async () => {

    if(route.path == "/ssowzone"){
      localStorage.clear();
      const data = {"token":route.query.token};
      const isValid = await storeSistem.getSSO('POST', 'ssowzone', data);
      
      if (isValid === true){
        await storeSistem.setToken(storeSistem.dataUser.nip)
        
        storeSistem.tipemenu = 'usermenu'
       /*
        const json = { kd_jabatan: storeSistem.dataUser.kd_jabatan, kd_unit_org: storeSistem.dataUser.kd_unit_org }
        await storeSistem.fetchAppBe('POST', 'user/getrole', json)
        */
        /*
        await masterStore.getProyek('GET', storeSistem.period.toString(), [])
        await masterStore.getDIV('GET', storeSistem.period.toString(), [])
        if(storeSistem.dataNav.length > 0){
          router.push('/dashboard-all');
        }
          */
        await storeSistem.fetchMocMenu()
        router.push('/pengajuan-all');
      }
      
    }else{
      await storeSistem.getDataLoc()
      
      if(storeSistem.dataUser){
        router.push('/pengajuan-all');
        /*
        storeSistem.findSubmoduleById(route.path)

        if(storeSistem.errState == 'URL tidak ditemukan!'){
          router.push('/error');
        }
          */
        //console.log("sudah login")
      }else{
        //console.log("blm login")
      }
    }
  })
</script>

<template>
  <NuxtLoadingIndicator />
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>
