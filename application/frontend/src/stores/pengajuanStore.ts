import { defineStore } from 'pinia';
// project imports
import axios from '@/utils/axios';
import type { PeriodType, dialog} from "@/api/sistemInterface"
import type { ListPengajuan} from "@/api/pengajuan"
import type { forEach, List } from 'lodash';

const obDialog = ref<dialog[]>([])
const obPeriod = ref<PeriodType[]>([])

const obListPengajuan = ref<ListPengajuan[]>([])

export const usePengajuanstore = defineStore('pengajuan',{
    state: () => ({
        apiHeader: { 'Content-Type': 'application/json' },
        errState: ref<string | null>(null),
        loadState: ref(true),
        isDialog: ref(false),
        isAdmin: ref(true),
        isLogin: ref<string | null>(null),
        tipemenu: ref<string | null>(null),
        dtDialog: obDialog,
        valDialog: ref<string>(''),
        selectPeriod: obPeriod,
        dataPeriod: obPeriod,
        listPengajuan: obListPengajuan,
        submodulId: ref<number | null>(null),
    }),

    actions:{
        async fetchMockApi(url: string) {
            this.loadState = true
            this.errState = ''
            try {
                const data = await axios.get(url);
                this.listPengajuan = data.data;
                console.log('hasil '+url)
                console.log(data.data)
                this.loadState = false
            }
            catch (err: any) {
                this.errState = err.message
            }
            finally {
                this.loadState = false
            }
        },
    }
})