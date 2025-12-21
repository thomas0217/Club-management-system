<!DOCTYPE html>
<html lang="zh-TW">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Reimbursement Management - EventMaster</title>
    
    <!-- Tailwind CSS -->
    <script src="https://cdn.tailwindcss.com"></script>
    
    <!-- Vue 3 -->
    <script src="https://unpkg.com/vue@3/dist/vue.global.js"></script>
    
    <!-- Lucide Icons -->
    <script src="https://unpkg.com/lucide@latest"></script>

    <!-- Google Fonts -->
    <link href="https://fonts.googleapis.com/css2?family=Noto+Sans+TC:wght@400;500;700&display=swap" rel="stylesheet">

    <style>
        body { font-family: 'Noto Sans TC', sans-serif; }
        .fade-enter-active, .fade-leave-active { transition: opacity 0.3s ease; }
        .fade-enter-from, .fade-leave-to { opacity: 0; }
        
        /* Custom Scrollbar for table body if needed */
        ::-webkit-scrollbar { width: 6px; height: 6px; }
        ::-webkit-scrollbar-track { background: transparent; }
        ::-webkit-scrollbar-thumb { background: #cbd5e1; border-radius: 3px; }
        ::-webkit-scrollbar-thumb:hover { background: #94a3b8; }
    </style>
</head>
<body class="bg-gray-50 text-slate-800 h-screen overflow-hidden">

    <div id="app" class="flex h-full">
        
        <!-- Sidebar Navigation -->
        <aside class="w-64 bg-white border-r border-gray-200 flex flex-col z-10 shadow-sm hidden md:flex">
            <div class="p-6 border-b border-gray-100">
                <h1 class="text-xl font-bold text-slate-800 flex items-center gap-2">
                    <div class="w-8 h-8 bg-blue-600 rounded-lg flex items-center justify-center text-white">E</div>
                    EventMaster
                </h1>
            </div>

            <nav class="flex-1 p-4 space-y-1 overflow-y-auto">
                <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="layout-dashboard" class="w-5 h-5"></i>
                    <span class="font-medium">儀表板</span>
                </a>
                <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="users" class="w-5 h-5"></i>
                    <span class="font-medium">使用者管理</span>
                </a>
                <!-- Active Item -->
                <a href="#" class="flex items-center gap-3 px-4 py-3 bg-blue-50 text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="receipt" class="w-5 h-5"></i>
                    <span class="font-medium">報帳管理</span>
                </a>
                <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="calendar" class="w-5 h-5"></i>
                    <span class="font-medium">活動列表</span>
                </a>
                <div class="pt-4 mt-4 border-t border-gray-100">
                    <p class="px-4 text-xs font-semibold text-slate-400 uppercase tracking-wider mb-2">設定</p>
                    <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
                        <i data-lucide="settings" class="w-5 h-5"></i>
                        <span class="font-medium">系統設定</span>
                    </a>
                </div>
            </nav>

            <div class="p-4 border-t border-gray-200">
                <div class="flex items-center gap-3 px-2">
                    <img src="https://api.dicebear.com/7.x/avataaars/svg?seed=Admin" alt="Admin" class="w-10 h-10 rounded-full bg-slate-100">
                    <div class="overflow-hidden">
                        <p class="text-sm font-bold text-slate-800 truncate">Admin User</p>
                        <p class="text-xs text-slate-500 truncate">admin@eventmaster.com</p>
                    </div>
                </div>
            </div>
        </aside>

        <!-- Main Content -->
        <main class="flex-1 flex flex-col h-full overflow-hidden relative">
            
            <!-- Top Header -->
            <header class="bg-white border-b border-gray-200 px-8 py-5 flex items-center justify-between shadow-sm z-10">
                <div>
                    <h2 class="text-2xl font-bold text-slate-800">報帳管理</h2>
                    <p class="text-slate-500 text-sm mt-1">審核活動支出申請，追蹤預算執行狀況。</p>
                </div>
                <div class="flex items-center gap-4">
                    <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
                        <i data-lucide="bell" class="w-5 h-5"></i>
                        <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
                    </button>
                    <button @click="openCreateModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm active:transform active:scale-95">
                        <i data-lucide="plus-circle" class="w-4 h-4"></i>
                        申請報帳
                    </button>
                </div>
            </header>

            <!-- Content Area -->
            <div class="flex-1 overflow-auto p-8 bg-slate-50">
                
                <!-- Stats Cards -->
                <div class="grid grid-cols-1 md:grid-cols-3 gap-6 mb-8">
                    <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
                        <div class="w-12 h-12 rounded-full bg-amber-100 text-amber-600 flex items-center justify-center">
                            <i data-lucide="clock" class="w-6 h-6"></i>
                        </div>
                        <div>
                            <p class="text-sm font-medium text-slate-500">待審核申請</p>
                            <h3 class="text-2xl font-bold text-slate-800">{{ pendingCount }} <span class="text-sm font-normal text-slate-400">筆</span></h3>
                        </div>
                    </div>
                    <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
                        <div class="w-12 h-12 rounded-full bg-blue-100 text-blue-600 flex items-center justify-center">
                            <i data-lucide="dollar-sign" class="w-6 h-6"></i>
                        </div>
                        <div>
                            <p class="text-sm font-medium text-slate-500">待審核總金額</p>
                            <h3 class="text-2xl font-bold text-slate-800">${{ pendingAmount.toLocaleString() }}</h3>
                        </div>
                    </div>
                    <div class="bg-white p-5 rounded-xl border border-gray-200 shadow-sm flex items-center gap-4">
                        <div class="w-12 h-12 rounded-full bg-emerald-100 text-emerald-600 flex items-center justify-center">
                            <i data-lucide="check-circle-2" class="w-6 h-6"></i>
                        </div>
                        <div>
                            <p class="text-sm font-medium text-slate-500">本月已核准支出</p>
                            <h3 class="text-2xl font-bold text-slate-800">$128,500</h3>
                        </div>
                    </div>
                </div>

                <!-- Filters -->
                <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
                    <div class="flex flex-wrap gap-2">
                        <div class="relative group">
                            <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4 group-focus-within:text-blue-500 transition-colors"></i>
                            <input 
                                v-model="searchQuery" 
                                type="text" 
                                placeholder="搜尋申請項目、申請人..." 
                                class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
                            >
                        </div>
                        <select v-model="statusFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
                            <option value="">所有狀態</option>
                            <option value="Pending">待審核 (Pending)</option>
                            <option value="Approved">已核准 (Approved)</option>
                            <option value="Rejected">已退回 (Rejected)</option>
                        </select>
                        <select v-model="categoryFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
                            <option value="">所有類別</option>
                            <option value="餐飲費">餐飲費</option>
                            <option value="交通費">交通費</option>
                            <option value="場地費">場地費</option>
                            <option value="器材租借">器材租借</option>
                            <option value="雜支">雜支</option>
                        </select>
                    </div>
                </div>

                <!-- Table -->
                <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                    <table class="w-full text-left border-collapse">
                        <thead>
                            <tr class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider">
                                <th class="px-6 py-4">申請編號</th>
                                <th class="px-6 py-4">申請人 / 部門</th>
                                <th class="px-6 py-4">項目說明</th>
                                <th class="px-6 py-4 cursor-pointer hover:bg-gray-100 transition-colors" @click="sortByAmount">
                                    金額 <i data-lucide="arrow-up-down" class="inline w-3 h-3 ml-1"></i>
                                </th>
                                <th class="px-6 py-4">申請日期</th>
                                <th class="px-6 py-4">狀態</th>
                                <th class="px-6 py-4 text-right">操作</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-100">
                            <tr v-for="item in filteredItems" :key="item.id" class="hover:bg-blue-50/30 transition-colors group cursor-pointer" @click="viewDetails(item)">
                                <td class="px-6 py-4 font-mono text-sm text-slate-500">
                                    #{{ item.id }}
                                </td>
                                <td class="px-6 py-4">
                                    <div class="flex items-center gap-3">
                                        <img :src="item.avatar" :alt="item.applicant" class="w-8 h-8 rounded-full bg-slate-100 object-cover border border-gray-200">
                                        <div>
                                            <div class="font-bold text-slate-800 text-sm">{{ item.applicant }}</div>
                                            <div class="text-xs text-slate-500">{{ item.department }}</div>
                                        </div>
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <div class="font-medium text-slate-800">{{ item.title }}</div>
                                    <div class="text-xs text-slate-500 bg-gray-100 inline-block px-1.5 py-0.5 rounded mt-1">{{ item.category }}</div>
                                </td>
                                <td class="px-6 py-4 font-bold text-slate-700">
                                    ${{ item.amount.toLocaleString() }}
                                </td>
                                <td class="px-6 py-4 text-sm text-slate-500">
                                    {{ item.date }}
                                </td>
                                <td class="px-6 py-4">
                                    <span :class="statusBadgeClass(item.status)" class="px-2.5 py-1 rounded-full text-xs font-medium border flex items-center gap-1.5 w-fit">
                                        <div :class="statusDotClass(item.status)" class="w-1.5 h-1.5 rounded-full"></div>
                                        {{ statusText(item.status) }}
                                    </span>
                                </td>
                                <td class="px-6 py-4 text-right" @click.stop>
                                    <button @click="viewDetails(item)" class="text-blue-600 hover:text-blue-800 text-sm font-medium hover:underline">
                                        檢視詳情
                                    </button>
                                </td>
                            </tr>
                            <tr v-if="filteredItems.length === 0">
                                <td colspan="7" class="px-6 py-12 text-center text-slate-400">
                                    <div class="flex flex-col items-center justify-center">
                                        <i data-lucide="file-x" class="w-12 h-12 mb-3 text-slate-300"></i>
                                        <p>沒有找到符合條件的申請紀錄。</p>
                                    </div>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                    
                    <!-- Pagination -->
                    <div class="px-6 py-4 border-t border-gray-200 bg-gray-50 flex items-center justify-between">
                        <span class="text-xs text-slate-500">顯示 1 到 {{ filteredItems.length }} 筆資料</span>
                        <div class="flex gap-1">
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs disabled:opacity-50" disabled>上一頁</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-blue-50 text-blue-600 border-blue-200 text-xs font-medium">1</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs">2</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs">下一頁</button>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Detail / Review Modal -->
            <transition name="fade">
                <div v-if="isDetailModalOpen && currentItem" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
                    <div class="bg-white rounded-xl shadow-2xl w-full max-w-lg overflow-hidden flex flex-col max-h-[90vh]">
                        <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
                            <div>
                                <h3 class="font-bold text-lg text-slate-800">報帳單詳情 #{{ currentItem.id }}</h3>
                                <p class="text-xs text-slate-500">申請時間: {{ currentItem.date }}</p>
                            </div>
                            <button @click="closeDetailModal" class="text-slate-400 hover:text-slate-600 transition-colors">
                                <i data-lucide="x" class="w-5 h-5"></i>
                            </button>
                        </div>
                        
                        <div class="p-6 overflow-y-auto">
                            <!-- Applicant Info -->
                            <div class="flex items-center gap-3 mb-6 p-3 bg-slate-50 rounded-lg border border-slate-100">
                                <img :src="currentItem.avatar" class="w-10 h-10 rounded-full border border-gray-200">
                                <div>
                                    <p class="font-bold text-sm text-slate-800">{{ currentItem.applicant }}</p>
                                    <p class="text-xs text-slate-500">{{ currentItem.department }}</p>
                                </div>
                                <div class="ml-auto">
                                     <span :class="statusBadgeClass(currentItem.status)" class="px-2.5 py-1 rounded-full text-xs font-medium border">
                                        {{ statusText(currentItem.status) }}
                                    </span>
                                </div>
                            </div>

                            <div class="space-y-4">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">項目標題</label>
                                    <p class="text-slate-800 font-medium">{{ currentItem.title }}</p>
                                </div>
                                <div class="grid grid-cols-2 gap-4">
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">類別</label>
                                        <p class="text-slate-800">{{ currentItem.category }}</p>
                                    </div>
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">申請金額</label>
                                        <p class="text-xl font-bold text-blue-600">${{ currentItem.amount.toLocaleString() }}</p>
                                    </div>
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">詳細說明</label>
                                    <p class="text-sm text-slate-600 leading-relaxed bg-gray-50 p-3 rounded border border-gray-100">
                                        {{ currentItem.description }}
                                    </p>
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">附件證明 (收據/發票)</label>
                                    <div class="flex gap-2">
                                        <div class="w-20 h-20 bg-gray-100 rounded border border-gray-200 flex items-center justify-center text-slate-400 cursor-pointer hover:bg-gray-200 transition-colors">
                                            <i data-lucide="image" class="w-6 h-6"></i>
                                        </div>
                                        <div class="w-20 h-20 bg-gray-100 rounded border border-gray-200 flex items-center justify-center text-slate-400 cursor-pointer hover:bg-gray-200 transition-colors">
                                            <i data-lucide="file-text" class="w-6 h-6"></i>
                                        </div>
                                    </div>
                                </div>
                                
                                <div v-if="currentItem.status !== 'Pending'" class="border-t border-gray-100 pt-4 mt-2">
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1">審核備註</label>
                                    <p class="text-sm text-slate-600 italic">"{{ currentItem.note || '無備註' }}"</p>
                                </div>
                            </div>
                        </div>

                        <!-- Action Footer (Only show if Pending) -->
                        <div v-if="currentItem.status === 'Pending'" class="p-4 border-t border-gray-100 bg-gray-50 flex gap-3">
                            <button @click="handleReview('Rejected')" class="flex-1 py-2.5 bg-white border border-rose-200 text-rose-600 hover:bg-rose-50 rounded-lg font-medium transition-colors">
                                退回申請
                            </button>
                            <button @click="handleReview('Approved')" class="flex-1 py-2.5 bg-emerald-600 text-white hover:bg-emerald-700 rounded-lg font-medium shadow-sm transition-colors">
                                核准申請
                            </button>
                        </div>
                         <div v-else class="p-4 border-t border-gray-100 bg-gray-50 text-center text-sm text-slate-400">
                            此單據已結案，無法進行操作。
                        </div>
                    </div>
                </div>
            </transition>

            <!-- Create Modal (Simplified) -->
             <transition name="fade">
                <div v-if="isCreateModalOpen" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
                    <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden" @click.stop>
                        <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
                            <h3 class="font-bold text-lg text-slate-800">新增報帳申請</h3>
                            <button @click="closeCreateModal" class="text-slate-400 hover:text-slate-600 transition-colors">
                                <i data-lucide="x" class="w-5 h-5"></i>
                            </button>
                        </div>
                         <form @submit.prevent="submitCreate" class="p-6 space-y-4">
                            <div>
                                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">項目標題</label>
                                <input v-model="createForm.title" type="text" placeholder="例如：迎新活動餐費" required class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                            </div>
                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">金額</label>
                                    <div class="relative">
                                         <span class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500">$</span>
                                        <input v-model="createForm.amount" type="number" required class="w-full pl-7 pr-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                                    </div>
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">類別</label>
                                    <select v-model="createForm.category" class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm">
                                        <option value="餐飲費">餐飲費</option>
                                        <option value="交通費">交通費</option>
                                        <option value="場地費">場地費</option>
                                        <option value="器材租借">器材租借</option>
                                        <option value="雜支">雜支</option>
                                    </select>
                                </div>
                            </div>
                            <div>
                                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">說明</label>
                                <textarea v-model="createForm.description" rows="3" class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm"></textarea>
                            </div>
                            <button type="submit" class="w-full py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors mt-2">
                                送出申請
                            </button>
                         </form>
                    </div>
                </div>
             </transition>

        </main>
    </div>

    <script>
        const { createApp, ref, computed, onMounted, nextTick } = Vue;

        createApp({
            setup() {
                // Mock Data
                const items = ref([
                    { id: 'R-2025001', applicant: '王小明 (Wang)', department: '活動組', title: '迎新晚會便當 (80人份)', amount: 8000, category: '餐飲費', date: '2025-09-02', status: 'Pending', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Wang', description: '包含工作人員與表演者的晚餐便當，單價 $100。' },
                    { id: 'R-2025002', applicant: '李小華 (Lee)', department: '器材組', title: '音響設備租借訂金', amount: 3500, category: '器材租借', date: '2025-09-01', status: 'Approved', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Lee', description: '向強音音響公司租借全套 PA 系統，這是 30% 訂金。', note: '已核對報價單，准予核銷。' },
                    { id: 'R-2025003', applicant: '陳阿偉 (Chen)', department: '美宣組', title: '海報列印費用', amount: 1200, category: '雜支', date: '2025-08-30', status: 'Rejected', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Chen', description: '校內全彩 A1 海報列印 10 張。', note: '請補上正式發票，收據統編錯誤。' },
                    { id: 'R-2025004', applicant: '張美美 (Chang)', department: '場控組', title: '無線電對講機電池', amount: 600, category: '器材租借', date: '2025-08-28', status: 'Approved', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Chang', description: '備用電池 4 顆。' },
                    { id: 'R-2025005', applicant: '林大山 (Lin)', department: '公關組', title: '講師交通補助', amount: 2000, category: '交通費', date: '2025-09-03', status: 'Pending', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Lin', description: '邀請校外講師的高鐵來回票根實報實銷。' },
                ]);

                // State
                const searchQuery = ref('');
                const statusFilter = ref('');
                const categoryFilter = ref('');
                const isDetailModalOpen = ref(false);
                const isCreateModalOpen = ref(false);
                const currentItem = ref(null);
                
                const createForm = ref({ title: '', amount: '', category: '餐飲費', description: '' });

                // Computed
                const filteredItems = computed(() => {
                    return items.value.filter(item => {
                        const matchesSearch = item.title.toLowerCase().includes(searchQuery.value.toLowerCase()) || 
                                              item.applicant.toLowerCase().includes(searchQuery.value.toLowerCase());
                        const matchesStatus = statusFilter.value ? item.status === statusFilter.value : true;
                        const matchesCategory = categoryFilter.value ? item.category === categoryFilter.value : true;
                        return matchesSearch && matchesStatus && matchesCategory;
                    });
                });

                const pendingCount = computed(() => items.value.filter(i => i.status === 'Pending').length);
                const pendingAmount = computed(() => items.value.filter(i => i.status === 'Pending').reduce((sum, item) => sum + item.amount, 0));

                // Methods
                const statusBadgeClass = (status) => {
                    switch(status) {
                        case 'Pending': return 'bg-amber-100 text-amber-700 border-amber-200';
                        case 'Approved': return 'bg-emerald-100 text-emerald-700 border-emerald-200';
                        case 'Rejected': return 'bg-rose-100 text-rose-700 border-rose-200';
                        default: return 'bg-gray-100 text-gray-600 border-gray-200';
                    }
                };
                
                const statusDotClass = (status) => {
                     switch(status) {
                        case 'Pending': return 'bg-amber-500';
                        case 'Approved': return 'bg-emerald-500';
                        case 'Rejected': return 'bg-rose-500';
                        default: return 'bg-gray-400';
                    }
                };

                const statusText = (status) => {
                    switch(status) {
                        case 'Pending': return '待審核';
                        case 'Approved': return '已核准';
                        case 'Rejected': return '已退回';
                        default: return status;
                    }
                };

                const viewDetails = (item) => {
                    currentItem.value = { ...item };
                    isDetailModalOpen.value = true;
                };

                const closeDetailModal = () => {
                    isDetailModalOpen.value = false;
                    currentItem.value = null;
                };
                
                const handleReview = (status) => {
                    const note = prompt(status === 'Approved' ? '輸入核准備註 (可選):' : '輸入退回原因 (必填):');
                    if (status === 'Rejected' && !note) return; // Reject requires note
                    
                    const index = items.value.findIndex(i => i.id === currentItem.value.id);
                    if (index !== -1) {
                        items.value[index].status = status;
                        items.value[index].note = note;
                        // update current view
                        currentItem.value.status = status;
                        currentItem.value.note = note;
                    }
                    // closeDetailModal(); // Optional: keep open to see change
                };

                const openCreateModal = () => isCreateModalOpen.value = true;
                const closeCreateModal = () => {
                    isCreateModalOpen.value = false;
                    createForm.value = { title: '', amount: '', category: '餐飲費', description: '' };
                };
                
                const submitCreate = () => {
                    const newItem = {
                        id: `R-2025${Math.floor(Math.random() * 900) + 100}`,
                        applicant: 'Admin User', // Mock current user
                        department: '管理部',
                        title: createForm.value.title,
                        amount: Number(createForm.value.amount),
                        category: createForm.value.category,
                        date: new Date().toISOString().split('T')[0],
                        status: 'Pending',
                        avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Admin',
                        description: createForm.value.description
                    };
                    items.value.unshift(newItem);
                    closeCreateModal();
                };

                const sortByAmount = () => {
                    items.value.sort((a, b) => b.amount - a.amount);
                };
                
                // Initialize Icons
                onMounted(() => {
                    lucide.createIcons();
                });

                // Re-init icons when DOM updates
                const updateIcons = () => {
                    nextTick(() => lucide.createIcons());
                };

                return {
                    items,
                    searchQuery,
                    statusFilter,
                    categoryFilter,
                    filteredItems,
                    pendingCount,
                    pendingAmount,
                    isDetailModalOpen,
                    isCreateModalOpen,
                    currentItem,
                    createForm,
                    statusBadgeClass,
                    statusDotClass,
                    statusText,
                    viewDetails,
                    closeDetailModal,
                    handleReview,
                    openCreateModal,
                    closeCreateModal,
                    submitCreate,
                    sortByAmount
                };
            },
            updated() {
                lucide.createIcons();
            }
        }).mount('#app');
    </script>
</body>
</html>