<!DOCTYPE html>
<html lang="zh-TW">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>User Management - EventMaster</title>
    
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
        
        .slide-enter-active, .slide-leave-active { transition: transform 0.3s ease; }
        .slide-enter-from, .slide-leave-to { transform: translateX(100%); }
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
                <a href="#" class="flex items-center gap-3 px-4 py-3 bg-blue-50 text-blue-600 rounded-lg transition-colors">
                    <i data-lucide="users" class="w-5 h-5"></i>
                    <span class="font-medium">使用者管理</span>
                </a>
                <a href="#" class="flex items-center gap-3 px-4 py-3 text-slate-500 hover:bg-slate-50 hover:text-blue-600 rounded-lg transition-colors">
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
                    <h2 class="text-2xl font-bold text-slate-800">使用者管理</h2>
                    <p class="text-slate-500 text-sm mt-1">管理系統成員、分配角色與權限設定。</p>
                </div>
                <div class="flex items-center gap-4">
                    <button class="relative p-2 text-slate-400 hover:text-slate-600 transition-colors">
                        <i data-lucide="bell" class="w-5 h-5"></i>
                        <span class="absolute top-1.5 right-1.5 w-2 h-2 bg-red-500 rounded-full border border-white"></span>
                    </button>
                    <button @click="openModal()" class="flex items-center gap-2 px-4 py-2 bg-blue-600 hover:bg-blue-700 text-white rounded-lg font-medium transition-colors shadow-sm active:transform active:scale-95">
                        <i data-lucide="user-plus" class="w-4 h-4"></i>
                        新增使用者
                    </button>
                </div>
            </header>

            <!-- Content Area -->
            <div class="flex-1 overflow-auto p-8 bg-slate-50">
                
                <!-- Filters & Stats -->
                <div class="flex flex-col md:flex-row justify-between items-start md:items-center gap-4 mb-6">
                    <div class="flex gap-2">
                        <div class="relative group">
                            <i data-lucide="search" class="absolute left-3 top-1/2 -translate-y-1/2 text-slate-400 w-4 h-4 group-focus-within:text-blue-500 transition-colors"></i>
                            <input 
                                v-model="searchQuery" 
                                type="text" 
                                placeholder="搜尋姓名、Email..." 
                                class="pl-9 pr-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none w-64 shadow-sm transition-all"
                            >
                        </div>
                        <select v-model="roleFilter" class="px-4 py-2 bg-white border border-gray-200 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-slate-600 shadow-sm cursor-pointer hover:bg-gray-50">
                            <option value="">所有角色</option>
                            <option value="Admin">管理員 (Admin)</option>
                            <option value="Manager">活動經理 (Manager)</option>
                            <option value="Member">一般成員 (Member)</option>
                        </select>
                    </div>
                    
                    <div class="flex items-center gap-4 text-sm text-slate-500">
                        <span>顯示 <strong class="text-slate-800">{{ filteredUsers.length }}</strong> 位使用者</span>
                        <div class="h-4 w-px bg-gray-300"></div>
                        <span class="flex items-center gap-1"><div class="w-2 h-2 rounded-full bg-emerald-500"></div> {{ activeCount }} 啟用中</span>
                    </div>
                </div>

                <!-- User Table -->
                <div class="bg-white rounded-xl shadow-sm border border-gray-200 overflow-hidden">
                    <table class="w-full text-left border-collapse">
                        <thead>
                            <tr class="bg-gray-50 border-b border-gray-200 text-xs font-semibold text-slate-500 uppercase tracking-wider">
                                <th class="px-6 py-4 cursor-pointer hover:bg-gray-100 transition-colors" @click="sortBy('name')">
                                    使用者資訊 <i data-lucide="arrow-up-down" class="inline w-3 h-3 ml-1"></i>
                                </th>
                                <th class="px-6 py-4">角色權限</th>
                                <th class="px-6 py-4">所屬部門/組別</th>
                                <th class="px-6 py-4">狀態</th>
                                <th class="px-6 py-4">最後登入</th>
                                <th class="px-6 py-4 text-right">操作</th>
                            </tr>
                        </thead>
                        <tbody class="divide-y divide-gray-100">
                            <tr v-for="user in filteredUsers" :key="user.id" class="hover:bg-blue-50/30 transition-colors group">
                                <td class="px-6 py-4">
                                    <div class="flex items-center gap-3">
                                        <img :src="user.avatar" :alt="user.name" class="w-10 h-10 rounded-full bg-slate-100 object-cover border border-gray-200">
                                        <div>
                                            <div class="font-bold text-slate-800">{{ user.name }}</div>
                                            <div class="text-xs text-slate-500">{{ user.email }}</div>
                                        </div>
                                    </div>
                                </td>
                                <td class="px-6 py-4">
                                    <span :class="roleBadgeClass(user.role)" class="px-2.5 py-1 rounded-full text-xs font-medium border">
                                        {{ user.role }}
                                    </span>
                                </td>
                                <td class="px-6 py-4">
                                    <div class="text-sm text-slate-600">{{ user.department }}</div>
                                </td>
                                <td class="px-6 py-4">
                                    <button 
                                        @click="toggleStatus(user)"
                                        :class="user.status === 'Active' ? 'bg-emerald-100 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-500 border-slate-200'"
                                        class="px-2.5 py-1 rounded-full text-xs font-medium border flex items-center gap-1.5 transition-all hover:opacity-80 w-fit"
                                    >
                                        <div :class="user.status === 'Active' ? 'bg-emerald-500' : 'bg-slate-400'" class="w-1.5 h-1.5 rounded-full"></div>
                                        {{ user.status === 'Active' ? '啟用中' : '已停用' }}
                                    </button>
                                </td>
                                <td class="px-6 py-4 text-sm text-slate-500">
                                    {{ user.lastLogin }}
                                </td>
                                <td class="px-6 py-4 text-right">
                                    <div class="flex items-center justify-end gap-2 opacity-0 group-hover:opacity-100 transition-opacity">
                                        <button @click="openModal(user)" class="p-2 text-slate-400 hover:text-blue-600 hover:bg-blue-50 rounded-lg transition-colors" title="編輯">
                                            <i data-lucide="edit-2" class="w-4 h-4"></i>
                                        </button>
                                        <button @click="deleteUser(user.id)" class="p-2 text-slate-400 hover:text-rose-600 hover:bg-rose-50 rounded-lg transition-colors" title="刪除">
                                            <i data-lucide="trash-2" class="w-4 h-4"></i>
                                        </button>
                                    </div>
                                </td>
                            </tr>
                            <tr v-if="filteredUsers.length === 0">
                                <td colspan="6" class="px-6 py-12 text-center text-slate-400">
                                    <div class="flex flex-col items-center justify-center">
                                        <i data-lucide="search-x" class="w-12 h-12 mb-3 text-slate-300"></i>
                                        <p>沒有找到符合條件的使用者。</p>
                                    </div>
                                </td>
                            </tr>
                        </tbody>
                    </table>
                    
                    <!-- Pagination (Mock) -->
                    <div class="px-6 py-4 border-t border-gray-200 bg-gray-50 flex items-center justify-between">
                        <span class="text-xs text-slate-500">顯示 1 到 {{ filteredUsers.length }} 筆資料</span>
                        <div class="flex gap-1">
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs disabled:opacity-50" disabled>上一頁</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-blue-50 text-blue-600 border-blue-200 text-xs font-medium">1</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs">2</button>
                            <button class="px-3 py-1 border border-gray-300 rounded bg-white text-slate-500 hover:bg-gray-50 text-xs">下一頁</button>
                        </div>
                    </div>
                </div>
            </div>

            <!-- Add/Edit Modal -->
            <transition name="fade">
                <div v-if="isModalOpen" class="fixed inset-0 bg-slate-900/50 backdrop-blur-sm z-50 flex items-center justify-center p-4">
                    <div class="bg-white rounded-xl shadow-2xl w-full max-w-md overflow-hidden transform transition-all" @click.stop>
                        <div class="px-6 py-4 border-b border-gray-100 flex justify-between items-center bg-gray-50">
                            <h3 class="font-bold text-lg text-slate-800">{{ isEditing ? '編輯使用者' : '新增使用者' }}</h3>
                            <button @click="closeModal" class="text-slate-400 hover:text-slate-600 transition-colors">
                                <i data-lucide="x" class="w-5 h-5"></i>
                            </button>
                        </div>
                        
                        <form @submit.prevent="saveUser" class="p-6 space-y-4">
                            <div>
                                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">姓名</label>
                                <input v-model="form.name" type="text" required class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all">
                            </div>

                            <div>
                                <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">Email</label>
                                <input v-model="form.email" type="email" required class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 focus:border-blue-500 outline-none text-sm transition-all">
                            </div>

                            <div class="grid grid-cols-2 gap-4">
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">角色</label>
                                    <select v-model="form.role" class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm cursor-pointer">
                                        <option value="Admin">Admin</option>
                                        <option value="Manager">Manager</option>
                                        <option value="Member">Member</option>
                                    </select>
                                </div>
                                <div>
                                    <label class="block text-xs font-semibold text-slate-500 uppercase tracking-wider mb-1.5">部門/組別</label>
                                    <select v-model="form.department" class="w-full px-4 py-2 bg-white border border-gray-300 rounded-lg focus:ring-2 focus:ring-blue-500 outline-none text-sm cursor-pointer">
                                        <option value="管理部">管理部</option>
                                        <option value="活動組">活動組</option>
                                        <option value="財務組">財務組</option>
                                        <option value="美宣組">美宣組</option>
                                        <option value="未分配">未分配</option>
                                    </select>
                                </div>
                            </div>

                             <div class="flex items-center gap-2 mt-2">
                                <input type="checkbox" id="status" v-model="form.status" true-value="Active" false-value="Inactive" class="w-4 h-4 text-blue-600 rounded border-gray-300 focus:ring-blue-500">
                                <label for="status" class="text-sm text-slate-600 select-none">啟用此帳號 (Active)</label>
                            </div>

                            <div class="pt-4 flex gap-3">
                                <button type="button" @click="closeModal" class="flex-1 py-2.5 bg-white border border-gray-300 text-slate-600 rounded-lg font-medium hover:bg-gray-50 transition-colors">取消</button>
                                <button type="submit" class="flex-1 py-2.5 bg-blue-600 text-white rounded-lg font-medium hover:bg-blue-700 shadow-sm transition-colors">
                                    {{ isEditing ? '儲存變更' : '建立帳號' }}
                                </button>
                            </div>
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
                const users = ref([
                    { id: 1, name: '王小明 (Wang)', email: 'wang@eventmaster.com', role: 'Admin', department: '管理部', status: 'Active', lastLogin: '2025-09-01 09:30', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Wang' },
                    { id: 2, name: '李小華 (Lee)', email: 'lee@eventmaster.com', role: 'Manager', department: '活動組', status: 'Active', lastLogin: '2025-09-01 10:15', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Lee' },
                    { id: 3, name: '陳阿偉 (Chen)', email: 'chen@eventmaster.com', role: 'Member', department: '財務組', status: 'Inactive', lastLogin: '2025-08-28 14:20', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Chen' },
                    { id: 4, name: '張美美 (Chang)', email: 'chang@eventmaster.com', role: 'Member', department: '美宣組', status: 'Active', lastLogin: '2025-08-30 11:45', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Chang' },
                    { id: 5, name: '林大山 (Lin)', email: 'lin@eventmaster.com', role: 'Member', department: '活動組', status: 'Active', lastLogin: '2025-09-01 08:50', avatar: 'https://api.dicebear.com/7.x/avataaars/svg?seed=Lin' },
                ]);

                // State
                const searchQuery = ref('');
                const roleFilter = ref('');
                const isModalOpen = ref(false);
                const isEditing = ref(false);
                const editingId = ref(null);

                const form = ref({
                    name: '',
                    email: '',
                    role: 'Member',
                    department: '未分配',
                    status: 'Active'
                });

                // Computed
                const filteredUsers = computed(() => {
                    return users.value.filter(user => {
                        const matchesSearch = user.name.toLowerCase().includes(searchQuery.value.toLowerCase()) || 
                                              user.email.toLowerCase().includes(searchQuery.value.toLowerCase());
                        const matchesRole = roleFilter.value ? user.role === roleFilter.value : true;
                        return matchesSearch && matchesRole;
                    });
                });

                const activeCount = computed(() => users.value.filter(u => u.status === 'Active').length);

                // Methods
                const roleBadgeClass = (role) => {
                    switch(role) {
                        case 'Admin': return 'bg-slate-800 text-white border-slate-700';
                        case 'Manager': return 'bg-indigo-100 text-indigo-700 border-indigo-200';
                        default: return 'bg-gray-100 text-gray-600 border-gray-200';
                    }
                };

                const toggleStatus = (user) => {
                    user.status = user.status === 'Active' ? 'Inactive' : 'Active';
                };

                const openModal = (user = null) => {
                    if (user) {
                        isEditing.value = true;
                        editingId.value = user.id;
                        form.value = { ...user };
                    } else {
                        isEditing.value = false;
                        editingId.value = null;
                        form.value = { name: '', email: '', role: 'Member', department: '未分配', status: 'Active' };
                    }
                    isModalOpen.value = true;
                };

                const closeModal = () => {
                    isModalOpen.value = false;
                };

                const saveUser = () => {
                    if (isEditing.value) {
                        const index = users.value.findIndex(u => u.id === editingId.value);
                        if (index !== -1) {
                            users.value[index] = { 
                                ...users.value[index], 
                                ...form.value 
                            };
                        }
                    } else {
                        const newUser = {
                            id: Date.now(),
                            ...form.value,
                            lastLogin: '-',
                            avatar: `https://api.dicebear.com/7.x/avataaars/svg?seed=${form.value.name}`
                        };
                        users.value.unshift(newUser);
                    }
                    closeModal();
                };

                const deleteUser = (id) => {
                    if (confirm('確定要刪除這位使用者嗎？此操作無法復原。')) {
                        users.value = users.value.filter(u => u.id !== id);
                    }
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
                    users,
                    searchQuery,
                    roleFilter,
                    filteredUsers,
                    activeCount,
                    isModalOpen,
                    isEditing,
                    form,
                    roleBadgeClass,
                    toggleStatus,
                    openModal,
                    closeModal,
                    saveUser,
                    deleteUser
                };
            },
            updated() {
                lucide.createIcons();
            }
        }).mount('#app');
    </script>
</body>
</html>