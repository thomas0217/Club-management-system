<!DOCTYPE html>
<html lang="zh-TW">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Event Details - EventMaster</title>
    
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
        
        /* Custom Scrollbar */
        ::-webkit-scrollbar { width: 6px; height: 6px; }
        ::-webkit-scrollbar-track { background: transparent; }
        ::-webkit-scrollbar-thumb { background: #cbd5e1; border-radius: 3px; }
        ::-webkit-scrollbar-thumb:hover { background: #94a3b8; }
    </style>
</head>
<body class="bg-gray-50 text-slate-800 h-screen overflow-hidden">

    <div id="app" class="flex h-full">
        
        <!-- 1. Global Sidebar Navigation (一致的風格) -->
        <aside class="w-64 bg-white border-r border-gray-200 flex flex-col z-20 shadow-sm hidden md:flex shrink-0">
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
                <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="receipt" class="w-5 h-5"></i>
                    <span class="font-medium">報帳管理</span>
                </a>
                <!-- Active Item -->
                <a href="#" class="flex items-center gap-3 px-4 py-3 bg-blue-50 text-blue-600 rounded-lg transition-colors">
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

        <!-- Main Content Wrapper -->
        <main class="flex-1 flex flex-col h-full overflow-hidden relative min-w-0">
            
            <!-- Global Header -->
            <header class="bg-white border-b border-gray-200 px-8 py-4 flex items-center justify-between shadow-sm z-10 shrink-0 h-16">
                <div class="flex items-center gap-2 text-sm text-slate-500">
                    <span class="hover:text-slate-800 cursor-pointer">活動列表</span>
                    <i data-lucide="chevron-right" class="w-4 h-4"></i>
                    <span class="font-bold text-slate-800">2025 新生宿營</span>
                </div>
                <div class="flex items-center gap-4">
                     <div class="flex -space-x-2 mr-2">
                        <template v-for="m in members.slice(0, 4)" :key="m.id">
                            <div class="w-8 h-8 rounded-full bg-slate-200 border-2 border-white flex items-center justify-center text-xs font-bold text-slate-600 select-none">
                                {{ m.avatar }}
                            </div>
                        </template>
                        <div class="w-8 h-8 rounded-full bg-gray-100 border-2 border-white flex items-center justify-center text-xs text-slate-500 font-medium">
                          +2
                        </div>
                     </div>
                    <button class="flex items-center gap-2 px-3 py-1.5 border border-blue-600 text-blue-600 rounded-lg text-sm font-medium hover:bg-blue-50 transition-colors">
                        <i data-lucide="share-2" class="w-4 h-4"></i>
                        分享
                    </button>
                    <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
                        <i data-lucide="bell" class="w-5 h-5"></i>
                        <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
                    </button>
                </div>
            </header>

            <!-- Event Workspace (Split View) -->
            <div class="flex-1 flex overflow-hidden">
                
                <!-- 2. Left Panel: Event Settings & Context -->
                <div class="w-80 bg-white border-r border-gray-200 flex flex-col overflow-y-auto shrink-0 z-0">
                    <div class="p-6 space-y-6">
                        <div>
                            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
                                <i data-lucide="info" class="w-4 h-4 text-blue-500"></i> 活動基本資訊
                            </h3>
                            <div class="space-y-4">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">活動名稱</label>
                                    <input 
                                        type="text" 
                                        v-model="eventInfo.name"
                                        class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm font-medium transition-all"
                                    />
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">活動描述</label>
                                    <textarea 
                                        rows="3"
                                        v-model="eventInfo.description"
                                        class="w-full px-3 py-2 bg-slate-50 border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm transition-all"
                                    ></textarea>
                                </div>
                                <div class="grid grid-cols-2 gap-3">
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">開始日期</label>
                                        <div class="relative">
                                            <i data-lucide="calendar" class="w-3.5 h-3.5 absolute left-3 top-3 text-slate-400"></i>
                                            <input type="text" v-model="eventInfo.startDate" class="w-full pl-8 pr-2 py-2 bg-slate-50 border border-gray-200 rounded-lg text-sm" />
                                        </div>
                                    </div>
                                    <div>
                                        <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-2">結束日期</label>
                                        <div class="relative">
                                            <i data-lucide="calendar" class="w-3.5 h-3.5 absolute left-3 top-3 text-slate-400"></i>
                                            <input type="text" v-model="eventInfo.endDate" class="w-full pl-8 pr-2 py-2 bg-slate-50 border border-gray-200 rounded-lg text-sm" />
                                        </div>
                                    </div>
                                </div>
                            </div>
                        </div>

                        <div class="pt-6 border-t border-gray-100">
                            <h3 class="text-sm font-bold text-slate-800 mb-4 flex items-center gap-2">
                                <i data-lucide="pie-chart" class="w-4 h-4 text-emerald-500"></i> 預算概況
                            </h3>
                            <div class="p-4 bg-slate-50 rounded-xl border border-gray-100">
                                <div class="flex justify-between items-end mb-2">
                                    <span class="text-xs text-slate-500 font-medium">總預算分配</span>
                                    <span class="text-lg font-bold text-slate-800">${{ totalBudget.toLocaleString() }}</span>
                                </div>
                                <div class="w-full bg-gray-200 rounded-full h-2 mb-2 overflow-hidden flex">
                                    <div class="bg-indigo-400 h-2" style="width: 20%"></div>
                                    <div class="bg-emerald-400 h-2" style="width: 45%"></div>
                                    <div class="bg-amber-400 h-2" style="width: 10%"></div>
                                    <div class="bg-rose-400 h-2" style="width: 25%"></div>
                                </div>
                                <div class="flex justify-between text-[10px] text-slate-400">
                                    <span>已分配: 100%</span>
                                    <span>剩餘: $0</span>
                                </div>
                            </div>
                        </div>
                    </div>
                    <div class="mt-auto p-4 border-t border-gray-200 bg-gray-50/50">
                        <button class="w-full py-2 bg-slate-800 hover:bg-slate-900 text-white rounded-lg font-medium transition-colors shadow-sm text-sm">
                            儲存變更
                        </button>
                    </div>
                </div>

                <!-- 3. Right Panel: Workspace (Teams & Members) -->
                <div class="flex-1 flex flex-col bg-slate-50/50 min-w-0">
                    
                    <!-- Tab Navigation -->
                    <div class="bg-white border-b border-gray-200 px-8 pt-4 pb-0 flex items-center justify-between">
                         <div class="flex space-x-6">
                            <button 
                                @click="activeTab = 'teams'"
                                :class="activeTab === 'teams' ? 'border-blue-600 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-gray-300'"
                                class="pb-4 px-1 border-b-2 font-medium text-sm flex items-center gap-2 transition-all"
                            >
                                <i data-lucide="layout-grid" class="w-4 h-4"></i>
                                組別架構 (Teams)
                            </button>
                            <button 
                                @click="activeTab = 'members'"
                                :class="activeTab === 'members' ? 'border-blue-600 text-blue-600' : 'border-transparent text-slate-500 hover:text-slate-700 hover:border-gray-300'"
                                class="pb-4 px-1 border-b-2 font-medium text-sm flex items-center gap-2 transition-all"
                            >
                                <i data-lucide="users-2" class="w-4 h-4"></i>
                                人員分配 (Members)
                            </button>
                        </div>
                        <div class="pb-2">
                             <div class="relative" v-if="activeTab === 'members'">
                                <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4"></i>
                                <input 
                                    type="text" 
                                    placeholder="搜尋成員..." 
                                    class="pl-9 pr-4 py-1.5 bg-gray-100 border border-transparent focus:bg-white focus:border-blue-300 rounded-md text-sm outline-none transition-all w-64"
                                >
                            </div>
                        </div>
                    </div>

                    <!-- Content Area -->
                    <div class="flex-1 overflow-y-auto p-8">
                        
                        <!-- TAB: Teams -->
                        <transition name="fade" mode="out-in">
                            <div v-if="activeTab === 'teams'" class="max-w-6xl mx-auto">
                                <div class="flex justify-between items-end mb-6">
                                    <div>
                                        <h2 class="text-lg font-bold text-slate-800">組別列表</h2>
                                        <p class="text-sm text-slate-500">定義活動的功能性分組與預算上限。</p>
                                    </div>
                                    <button class="flex items-center gap-2 px-4 py-2 bg-white border border-gray-300 text-slate-700 rounded-lg hover:bg-gray-50 transition-colors shadow-sm text-sm font-medium">
                                        <i data-lucide="plus" class="w-4 h-4"></i> 新增組別
                                    </button>
                                </div>

                                <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-5">
                                    <div v-for="team in teams" :key="team.id" class="bg-white rounded-xl p-5 border border-gray-200 shadow-sm hover:shadow-md transition-all group relative cursor-pointer">
                                        <!-- Actions -->
                                        <div class="absolute top-4 right-4 opacity-0 group-hover:opacity-100 transition-opacity flex gap-1">
                                            <button class="p-1.5 text-slate-400 hover:text-blue-600 rounded hover:bg-blue-50"><i data-lucide="edit-3" class="w-4 h-4"></i></button>
                                        </div>

                                        <div class="flex items-center gap-3 mb-4">
                                            <div :class="`w-2 h-10 rounded-full ${team.color.bg.replace('bg-', 'bg-')}`"></div>
                                            <div>
                                                <h3 class="font-bold text-base text-slate-800">{{ team.name }}</h3>
                                                <span class="text-xs text-slate-400 font-mono">ID: {{ team.id }}</span>
                                            </div>
                                        </div>

                                        <div class="bg-slate-50 rounded-lg p-3 mb-4 border border-slate-100">
                                            <div class="flex justify-between items-center mb-1">
                                                <span class="text-xs text-slate-500 font-medium">預算</span>
                                                <span class="text-sm font-bold text-slate-800">${{ team.budget.toLocaleString() }}</span>
                                            </div>
                                            <div class="w-full bg-gray-200 rounded-full h-1.5">
                                                <div :class="`h-1.5 rounded-full ${team.color.bg.replace('bg-', 'bg-')}`" style="width: 60%"></div>
                                            </div>
                                        </div>

                                        <div class="flex items-center justify-between pt-2">
                                            <div class="flex -space-x-2">
                                                <!-- Mock Avatars for Team Card -->
                                                <div class="w-6 h-6 rounded-full bg-slate-200 border-2 border-white flex items-center justify-center text-[10px] text-slate-600">A</div>
                                                <div class="w-6 h-6 rounded-full bg-slate-200 border-2 border-white flex items-center justify-center text-[10px] text-slate-600">B</div>
                                            </div>
                                            <span class="text-xs font-medium text-slate-500 flex items-center gap-1">
                                                <i data-lucide="users" class="w-3 h-3"></i> {{ getMemberCount(team.id) }} 成員
                                            </span>
                                        </div>
                                    </div>
                                    
                                    <!-- Add New Card -->
                                    <button class="border-2 border-dashed border-gray-200 rounded-xl p-5 flex flex-col items-center justify-center text-slate-400 hover:border-blue-400 hover:text-blue-500 hover:bg-blue-50/30 transition-all min-h-[160px]">
                                        <div class="w-10 h-10 rounded-full bg-gray-50 flex items-center justify-center mb-2 group-hover:bg-white">
                                            <i data-lucide="plus" class="w-5 h-5"></i>
                                        </div>
                                        <span class="text-sm font-medium">建立新組別</span>
                                    </button>
                                </div>
                            </div>
                        
                        <!-- TAB: Members -->
                            <div v-else class="max-w-6xl mx-auto">
                                <div class="flex justify-between items-end mb-6">
                                    <div>
                                        <h2 class="text-lg font-bold text-slate-800">人員分配矩陣</h2>
                                        <p class="text-sm text-slate-500">管理成員的多重身分 (Tags)，點擊 <i data-lucide="plus" class="inline w-3 h-3"></i> 可添加新職位。</p>
                                    </div>
                                    <button class="flex items-center gap-2 px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors shadow-sm text-sm font-medium">
                                        <i data-lucide="user-plus" class="w-4 h-4"></i> 邀請成員
                                    </button>
                                </div>

                                <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                                    <table class="w-full text-left border-collapse">
                                        <thead>
                                            <tr class="bg-gray-50 border-b border-gray-200">
                                                <th class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider w-1/4">成員</th>
                                                <th class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider">
                                                    所屬組別 / 職位 (Tags)
                                                </th>
                                                <th class="px-6 py-4 text-xs font-semibold text-slate-500 uppercase tracking-wider w-16 text-center">設定</th>
                                            </tr>
                                        </thead>
                                        <tbody class="divide-y divide-gray-100">
                                            <tr v-for="member in members" :key="member.id" class="hover:bg-blue-50/20 transition-colors group">
                                                <td class="px-6 py-4">
                                                    <div class="flex items-center gap-3">
                                                        <div class="w-9 h-9 rounded-full bg-slate-800 text-white flex items-center justify-center font-bold text-sm">
                                                            {{ member.avatar }}
                                                        </div>
                                                        <div>
                                                            <div class="font-bold text-sm text-slate-800">{{ member.name }}</div>
                                                            <div class="text-xs text-slate-500">{{ member.email }}</div>
                                                        </div>
                                                    </div>
                                                </td>
                                                <td class="px-6 py-4">
                                                    <div class="flex flex-wrap items-center gap-2">
                                                        <template v-for="roleId in member.roleIds" :key="roleId">
                                                            <div :class="`inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-medium border transition-all hover:pr-1 cursor-default ${getTeamStyle(roleId)}`">
                                                                {{ getTeamName(roleId) }}
                                                                <button @click="removeRole(member.id, roleId)" class="w-4 h-4 rounded-full hover:bg-black/10 flex items-center justify-center transition-colors">
                                                                    <i data-lucide="x" class="w-3 h-3"></i>
                                                                </button>
                                                            </div>
                                                        </template>
                                                        
                                                        <!-- Add Role Button -->
                                                        <div class="relative inline-block">
                                                            <button 
                                                                @click="toggleRoleDropdown(member.id)"
                                                                class="w-7 h-7 rounded-full border border-dashed border-gray-300 flex items-center justify-center text-slate-400 hover:text-blue-600 hover:border-blue-400 hover:bg-blue-50 transition-all"
                                                                title="新增身分"
                                                            >
                                                                <i data-lucide="plus" class="w-3.5 h-3.5"></i>
                                                            </button>
                                                            
                                                            <!-- Dropdown (Simple v-if for demo) -->
                                                            <div v-if="activeDropdown === member.id" class="absolute left-0 top-full mt-2 w-48 bg-white rounded-lg shadow-xl border border-gray-100 z-50 p-1 animate-in fade-in zoom-in-95 duration-200">
                                                                <div class="text-xs font-semibold text-slate-400 px-2 py-1 uppercase">加入組別</div>
                                                                <button 
                                                                    v-for="team in availableTeams(member.roleIds)" 
                                                                    :key="team.id"
                                                                    @click="addRole(member.id, team.id)"
                                                                    class="w-full text-left px-2 py-1.5 text-sm text-slate-700 hover:bg-blue-50 hover:text-blue-700 rounded flex items-center gap-2"
                                                                >
                                                                    <div :class="`w-2 h-2 rounded-full ${team.color.bg.replace('bg-', 'bg-')}`"></div>
                                                                    {{ team.name }}
                                                                </button>
                                                                 <div v-if="availableTeams(member.roleIds).length === 0" class="px-2 py-2 text-xs text-slate-400 italic text-center">
                                                                    已加入所有組別
                                                                </div>
                                                            </div>
                                                            <!-- Click outside overlay to close -->
                                                            <div v-if="activeDropdown === member.id" @click="activeDropdown = null" class="fixed inset-0 z-40"></div>
                                                        </div>
                                                    </div>
                                                </td>
                                                <td class="px-6 py-4 text-center">
                                                    <button class="text-slate-400 hover:text-slate-600 p-1 rounded hover:bg-gray-100">
                                                        <i data-lucide="more-horizontal" class="w-4 h-4"></i>
                                                    </button>
                                                </td>
                                            </tr>
                                        </tbody>
                                    </table>
                                </div>
                            </div>
                        </transition>

                    </div>
                </div>
            </div>

        </main>
    </div>

    <script>
        const { createApp, ref, computed, onMounted, nextTick, watch } = Vue;

        createApp({
            setup() {
                // Event Data
                const eventInfo = ref({
                    name: '2025 新生宿營 (Freshman Camp)',
                    description: '三天兩夜的新生訓練活動，預計參加人數 100 人。重點在於團隊建立與校園導覽。',
                    startDate: '2025-09-01',
                    endDate: '2025-09-03'
                });

                // Tab State
                const activeTab = ref('teams'); // 'teams' | 'members'
                const activeDropdown = ref(null);

                // Teams Data
                const teams = ref([
                    { id: 't1', name: '總召組 (Leader)', budget: 5000, color: { bg: 'bg-indigo-500', text: 'text-indigo-700', border: 'border-indigo-200', bgLight: 'bg-indigo-100' } },
                    { id: 't2', name: '活動企劃組', budget: 12000, color: { bg: 'bg-emerald-500', text: 'text-emerald-700', border: 'border-emerald-200', bgLight: 'bg-emerald-100' } },
                    { id: 't3', name: '財務組 (Finance)', budget: 2000, color: { bg: 'bg-amber-500', text: 'text-amber-700', border: 'border-amber-200', bgLight: 'bg-amber-100' } },
                    { id: 't4', name: '美宣組 (Art)', budget: 8000, color: { bg: 'bg-rose-500', text: 'text-rose-700', border: 'border-rose-200', bgLight: 'bg-rose-100' } },
                ]);

                // Members Data (Many-to-Many via roleIds)
                const members = ref([
                    { id: 'm1', name: '王小明 (Wang)', email: 'wang@example.com', roleIds: ['t1', 't3'], avatar: 'W' },
                    { id: 'm2', name: '李小華 (Lee)', email: 'lee@example.com', roleIds: ['t2'], avatar: 'L' },
                    { id: 'm3', name: '陳阿偉 (Chen)', email: 'chen@example.com', roleIds: ['t2', 't4'], avatar: 'C' },
                    { id: 'm4', name: '張美美 (Chang)', email: 'chang@example.com', roleIds: ['t4'], avatar: 'Z' },
                    { id: 'm5', name: '林大山 (Lin)', email: 'lin@example.com', roleIds: ['t2'], avatar: 'L' },
                ]);

                // Computed
                const totalBudget = computed(() => teams.value.reduce((sum, t) => sum + t.budget, 0));

                // Helper Methods
                const getTeamName = (id) => {
                    const t = teams.value.find(team => team.id === id);
                    return t ? t.name : 'Unknown';
                };

                const getTeamStyle = (id) => {
                    const t = teams.value.find(team => team.id === id);
                    return t ? `${t.color.bgLight} ${t.color.text} ${t.color.border}` : 'bg-gray-100 text-gray-600 border-gray-200';
                };

                const getMemberCount = (teamId) => {
                    return members.value.filter(m => m.roleIds.includes(teamId)).length;
                };

                const availableTeams = (currentRoleIds) => {
                    return teams.value.filter(t => !currentRoleIds.includes(t.id));
                };

                // Actions
                const removeRole = (memberId, teamId) => {
                    const member = members.value.find(m => m.id === memberId);
                    if (member) {
                        member.roleIds = member.roleIds.filter(id => id !== teamId);
                    }
                };

                const addRole = (memberId, teamId) => {
                    const member = members.value.find(m => m.id === memberId);
                    if (member && !member.roleIds.includes(teamId)) {
                        member.roleIds.push(teamId);
                    }
                    activeDropdown.value = null; // Close dropdown
                };

                const toggleRoleDropdown = (memberId) => {
                    if (activeDropdown.value === memberId) {
                        activeDropdown.value = null;
                    } else {
                        activeDropdown.value = memberId;
                    }
                };

                // Icons Logic
                const updateIcons = () => nextTick(() => lucide.createIcons());

                onMounted(() => {
                    updateIcons();
                });

                watch(activeTab, () => updateIcons());

                return {
                    eventInfo,
                    teams,
                    members,
                    activeTab,
                    totalBudget,
                    activeDropdown,
                    getTeamName,
                    getTeamStyle,
                    getMemberCount,
                    availableTeams,
                    removeRole,
                    addRole,
                    toggleRoleDropdown
                };
            }
        }).mount('#app');
    </script>
</body>
</html>