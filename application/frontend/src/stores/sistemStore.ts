import { defineStore } from 'pinia';
// project imports
import axios from '@/utils/axios';
import type { DataUser, DataUserAssignment, DataUserMenu, menu, PeriodType, dialog} from "@/api/sistemInterface"
import type { forEach } from 'lodash';

const obDialog = ref<dialog[]>([])

const obNavMenu = ref<menu[]>([])
const obNavMenux = ref<menu[]>([])

const obMasteruser = ref<DataUser[]>([])
const obMasteruserassignment = ref<DataUserAssignment[]>([])
const obMasterusermenu = ref<DataUserMenu[]>([])

const obPeriod = ref<PeriodType[]>([])

export const useSistemstore = defineStore('sistemSetting',{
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
        dataUser: obMasteruser,
        dataUserAssignment: obMasteruserassignment,
        dataUserMenu: obMasterusermenu,
        dataPeg: obMasteruser,
        selectPeriod: obPeriod,
        dataPeriod: obPeriod,
        dataNavMenu: obNavMenu,
        dataNavMenux: obNavMenux,
        submodulId: ref<number | null>(null),
    }),

    actions:{
        async getSSO(aksi: string, period: string, data: {}) {
            this.loadState = true
            this.errState = ''

            try {
                const response = await fetch('/api/ssowzone', {
                method: 'POST', // Mengubah metode menjadi POST
                headers: this.apiHeader,
                body: JSON.stringify(
                    { aksi, path: 'ssowzone', data },
                ), // Data yang dikirim dalam format JSON
                })

                if (!response.ok)
                throw new Error(`Failed to fetch data: ${response.statusText}`)

                const abc = await response.json()

                if (abc.data.responseStatus === 0) {
                    this.errState = abc.data.responseMsg
                }else{
                    this.dataUser = abc.data.responseData
                    this.isLogin = 'true'

                    localStorage.setItem('loc_dataUser', JSON.stringify(this.dataUser))
                    localStorage.setItem('loc_islogin', 'true')

                    return true
                }

            }
            catch (err: any) {
                this.errState = err.message
            }
            finally {
                this.loadState = false
            }
        },
        async setToken(nip: string) {
      
            const json = { nip: nip }

            const response = await fetch('/api/gettoken', {
                method: 'POST',
                headers: this.apiHeader,
                body: JSON.stringify(
                { aksi: 'POST', params: 'navmenu', data: json },
                ), // Data yang dikirim dalam format JSON
            })

            if (!response.ok)
                throw new Error(`Failed to fetch data: ${response.statusText}`)

            const res = await response.json()

        },
        async fetchAppBe(aksi: string, params: string, data: {}) {
            this.loadState = true
            this.errState = ''

            try {
                const response = await fetch('/api/appBE', {
                method: 'POST', // Mengubah metode menjadi POST
                headers: this.apiHeader,
                body: JSON.stringify(
                    { aksi: `${aksi}`, params: `${params}`, data: data },
                ), // Data yang dikirim dalam format JSON
                })

                if (!response.ok)
                throw new Error(`Failed to fetch data: ${response.statusText}`)

                const res = await response.json()

                if (res.data.responseStatus === 0) {
                    this.errState = res.data.responseMsg
                }else{
                    
                    if(this.tipemenu == 'usermenu'){
                        this.dataUserAssignment = res.data.data.user_assignment;
                        this.dataUserMenu = res.data.data.user_menu;
                        this.dataNavMenux = res.data.data.all_menu;

                        this.dataNavMenux.forEach((data) => {
                            const dt = this.dataUserMenu.find((nil) => nil.module_id == data.module_id);
                            if (dt != null) {
                                if(data.children){
                                    data.children.forEach(val => {
                                        const dt = this.dataUserMenu.find((nil) => nil.submodule_id == val.submodule_id);
                                        if (dt != null) {
                                            val.disabled = false
                                        }else{
                                            val.disabled = true
                                        }
                                    });
                                }

                                this.dataNavMenu.push(data)
                            }
                        });

                        localStorage.setItem('loc_dataNav', JSON.stringify(this.dataNavMenu))
                    }

                }

            }
            catch (err: any) {
                this.errState = err.message
            }
            finally {
                this.loadState = false
            }
            
        },
        async getDataLoc() {
            this.dataUser = await JSON.parse(localStorage.getItem('loc_dataUser') || '{}')
            this.dataNavMenu = await JSON.parse(localStorage.getItem('loc_dataNav') || '{}')
            this.isLogin = localStorage.getItem('loc_islogin')
        },

        getPeriod(jumPeriod: number) {
            const currentDate = new Date();

            const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 
                                'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

            for (let i = 0; i < jumPeriod; i++) {
                const date = new Date(currentDate.getFullYear(), currentDate.getMonth() - i, 1);
                const year = date.getFullYear();
                const month = date.getMonth(); // 0-based index
                const code = `${year}${(month + 1).toString().padStart(2, '0')}`;
                const name = `${monthNames[month]} ${year}`;
                
                this.dataPeriod.push({ code, name });
            }

        },

        findSubmoduleById(path: string) {
            for (const data of this.dataNavMenu) {
                if (!data.children) continue;

                const dt = data.children.find(
                (nil) => nil.to === path && !nil.disabled && nil.submodule_id
                );

                if(dt && dt.disabled === false && dt.submodule_id){
                    this.submodulId = dt.submodule_id;
                    this.errState = '';
                return;
                }
            }

            this.submodulId = 0;
            this.errState = 'URL tidak ditemukan!';
        },
        setDialog(data: dialog){
            this.dtDialog = []
            this.dtDialog.push(data)
            this.isDialog = true
        },

        async fetchMocMenu() {
            this.loadState = true
            this.errState = ''
            try {
                const data = await axios.get('/api/data/navMenu/sidebarItem');
                this.dataNavMenu = data.data;
                localStorage.setItem('loc_dataNav', JSON.stringify(this.dataNavMenu))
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